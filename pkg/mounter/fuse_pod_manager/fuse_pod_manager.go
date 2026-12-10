package fuse_pod_manager

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/features"
	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	corev1 "k8s.io/api/core/v1"
	apiserrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/runtime"
	k8sver "k8s.io/apimachinery/pkg/util/version"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
	watchtools "k8s.io/client-go/tools/watch"
	"k8s.io/klog/v2"
)

const (
	fusePodManagerTimeout  = time.Second * 30
	FuseServiceAccountName = "csi-fuse-ossfs"
)

const (
	FuseTypeLabelKey          = "csi.alibabacloud.com/fuse-type"
	FuseVolumeIdLabelKey      = "csi.alibabacloud.com/volume-id"
	FuseMountPathHashLabelKey = "csi.alibabacloud.com/mount-path-hash"
	FuseMountPathAnnoKey      = "csi.alibabacloud.com/mount-path"
	FuseMountTargetAnnoKey    = "csi.alibabacloud.com/mount-target" // oss://bucket/path format
	FuseAgenticBucketAnnoKey  = "csi.alibabacloud.com/agentic-bucket"
	FuseSafeToEvictAnnoKey    = "cluster-autoscaler.kubernetes.io/safe-to-evict"
	ACKDrainLabelKey          = "alibabacloud.com/drain-pod"
)

// fusePodNamePrefix returns the GenerateName prefix for a fuse pod.
// For customfuse driver, uses FuseType if available, otherwise falls back to driverName.
// For other drivers (e.g., oss), always uses driverName to preserve backward compatibility.
func fusePodNamePrefix(driverName, fuseType string) string {
	if driverName == mounterutils.CustomFuseType {
		if fuseType != "" {
			return "csi-fuse-" + fuseType + "-"
		}
	}
	return "csi-fuse-" + driverName + "-"
}

const (
	FuseAssumeRoleARNAnnotation = "csi.alibabacloud.com/assume-role-arn"
	FuseExternalIDAnnotation    = "csi.alibabacloud.com/assume-role-external-id"
)

type AuthConfig struct {
	// DelegatedAssumeRoleARN and DelegatedExternalID are for the RRSA endpoint's second
	// STS call. They are stored on the FUSE Pod and omitted from ossfs options.
	DelegatedAssumeRoleARN string
	DelegatedExternalID    string
	AuthType               string
	// for RRSA
	RrsaConfig *RrsaConfig
	// RRSA endpoint options (from PV volumeAttributes)
	RRSAEndpoint string // Endpoint used to exchange the RRSA token
	RRSACaSecret string // Secret containing CA cert
	RRSAAudience string // Projected token audience
	// for csi-secret-store
	SecretProviderClassName string
	// for AK/SK with or without token
	Secrets map[string]string
	// for Token from Secret
	SecretRef string
	// for STS(ECS worker role)/RRSA
	RoleName string
	// for Agent Identity
	AgentIdentityConfig *AgentIdentityConfig
}

type RrsaConfig struct {
	OidcProviderArn    string
	RoleArn            string
	ServiceAccountName string
	AssumeRoleArn      string
}

// AgentIdentityConfig configures agent-identity-based authentication for ossfs.
//
// Agent identity is only used in the sandbox (RunD/coco) scenario, where an external
// controller places the token/CA files at the expected paths on the sandbox filesystem.
// The fuse pod (runc) path is never used with agent identity.
type AgentIdentityConfig struct {
	CredProviderName string
	SandboxId        string
}

type PodTemplateConfig struct {
	DnsPolicy corev1.DNSPolicy
	// ServiceAccountName is the ServiceAccount the fuse pod runs as. Empty leaves it
	// to the namespace default.
	ServiceAccountName string
}

const (
	DebugLevelFatal = "fatal"
	DebugLevelError = "error"
	DebugLevelWarn  = "warn"
	DebugLevelInfo  = "info"
	DebugLevelDebug = "debug"
)

const (
	MetricsModeDisabled = "disabled"
	MetricsModeEnabled  = "enabled"
)

type FusePodContext struct {
	context.Context
	Namespace         string
	NodeName          string
	VolumeId          string
	FuseType          string
	FdPassing         bool
	Recovery          bool
	AuthConfig        *AuthConfig
	PodTemplateConfig *PodTemplateConfig
	// OSS mount target for session policy generation
	Bucket        string
	AgenticBucket string
	Path          string
	// EntrypointConfig is the name of a ConfigMap (in the fuse pod namespace)
	// to mount at /etc/fuse-config/ inside the fuse container.
	EntrypointConfig string
	// EntrypointKey is the ConfigMap key containing the script.
	// Defaults to "entrypoint.sh". Always mounted as /etc/fuse-config/entrypoint.sh.
	EntrypointKey string
	// CredentialRefreshHookKey is the EntrypointConfig key holding a script to
	// run after each credential rotation, mounted as
	// /etc/fuse-config/refresh-hook.sh. Empty means no hook is mounted, and
	// mount-proxy runs none.
	CredentialRefreshHookKey string
}

// MountOptionDefaults carries caller-supplied defaults for daemon mount options.
//
// On MicroVM, ossfs2 uses log_dir=syslog when the daemon options
// and environment defaults do not already supply log_dir.
//
// A nil *MountOptionDefaults, or a zero field, means "use the built-in default".
type MountOptionDefaults struct {
	// LogDir overrides the built-in log_dir default. ossfs2 only.
	LogDir string
}

type FuseMounterType interface {
	Name() string
	PodTemplateSpec(c *FusePodContext, target string) (*corev1.PodTemplateSpec, error)
	// AddDefaultMountOptions returns the final daemon mount options.
	// defaults supplies runtime-specific defaults; nil means built-in defaults.
	// Each implementation decides how to incorporate them.
	AddDefaultMountOptions(options []string, defaults *MountOptionDefaults) []string
}

type FuseContainerConfig struct {
	Resources   corev1.ResourceRequirements
	Image       string
	ImageTag    string
	Dbglevel    string
	MetricsMode string
	Annotations map[string]string
	Labels      map[string]string
	Extra       map[string]string
}

func ExtractFuseContainerConfig(csiCfg utils.Config, name string) (config FuseContainerConfig) {
	config.Resources.Requests = make(corev1.ResourceList)
	config.Resources.Limits = make(corev1.ResourceList)

	content := csiCfg.Get("fuse-"+name, "OSS_FUSE_"+strings.ToUpper(name), "")
	for line := range strings.SplitSeq(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		key, value, _ := strings.Cut(line, "=")
		invalid := false
		switch key {
		case "":
			invalid = true
		case "dbglevel", "log_level":
			switch value {
			case DebugLevelFatal, DebugLevelError, DebugLevelWarn, DebugLevelInfo, DebugLevelDebug:
				config.Dbglevel = value
			default:
				invalid = true
			}
		case "image":
			config.Image = value
		case "image-tag":
			config.ImageTag = value
		case "cpu-request", "cpu-limit", "memory-request", "memory-limit":
			quantity, err := resource.ParseQuantity(value)
			if err != nil {
				invalid = true
				break
			}
			resourceName, requireType, _ := strings.Cut(key, "-")
			switch requireType {
			case "request":
				config.Resources.Requests[corev1.ResourceName(resourceName)] = quantity
			case "limit":
				config.Resources.Limits[corev1.ResourceName(resourceName)] = quantity
			}
		case "annotations":
			annotations := make(map[string]string)
			err := json.Unmarshal([]byte(value), &annotations)
			if err != nil {
				invalid = true
				break
			}
			err = mounterutils.ValidateAnnotations(annotations)
			if err != nil {
				invalid = true
				break
			}
			config.Annotations = annotations
		case "labels":
			labels := make(map[string]string)
			err := json.Unmarshal([]byte(value), &labels)
			if err != nil {
				invalid = true
				break
			}
			err = mounterutils.ValidateLabels(labels)
			if err != nil {
				invalid = true
				break
			}
			config.Labels = labels
		case "metrics-mode":
			switch value {
			case MetricsModeDisabled, MetricsModeEnabled:
				config.MetricsMode = value
			default:
				invalid = true
			}
		default:
			// Initialize Extra map if nil. Currently supported keys in Extra:
			// - "set-dumpable": enables dumpable flag for process of ossfs 1.0 / ossfs 2.0
			// - "mime-support": enables MIME type support for ossfs 1.0
			if config.Extra == nil {
				config.Extra = make(map[string]string)
			}
			config.Extra[key] = value
		}
		if invalid {
			klog.Warningf("ignore invalid configuration line: %q", line)
		}
	}
	return
}

type FusePodManager struct {
	client                   kubernetes.Interface
	constrainResourceVersion bool
	FuseMounterType
}

// ShouldConstrainResourceVersion determines whether to constrain ResourceVersion to "0" for fuse pod delete.
// Priority: FeatureGate explicit override > K8s version detection
// - FeatureGate ConstrainFusePodDeleteRV explicitly set: use that value
// - K8s >= 1.31: false (Consistent Reads from Cache supported, no need to constrain)
// - K8s < 1.31: true (Constrain RV="0" to use watch cache and avoid etcd pressure)
// - K8s unknown: true (Conservative approach, constrain RV="0")
func ShouldConstrainResourceVersion(k8sVersion *k8sver.Version) bool {
	fg := features.FunctionalMutableFeatureGate
	if fg.ExplicitlySet(features.ConstrainFusePodDeleteRV) {
		constrained := fg.Enabled(features.ConstrainFusePodDeleteRV)
		if constrained {
			klog.Warningf("FeatureGate ConstrainFusePodDeleteRV=true, constraining ResourceVersion to '0' for fuse pod delete operations")
		} else {
			klog.Infof("FeatureGate ConstrainFusePodDeleteRV=false, using ResourceVersion='' for fuse pod delete operations")
		}
		return constrained
	}

	if k8sVersion == nil {
		klog.Warningf("K8s version unknown, constraining ResourceVersion to '0' for fuse pod delete operations (conservative approach)")
		return true
	}

	if k8sVersion.AtLeast(k8sver.MajorMinor(1, 31)) {
		klog.Infof("K8s version %s >= 1.31, not constraining ResourceVersion (Consistent Reads from Cache supported)", k8sVersion.String())
		return false
	}

	klog.Warningf("K8s version %s < 1.31, constraining ResourceVersion to '0' for fuse pod delete operations (avoid etcd pressure)", k8sVersion.String())
	return true
}

func NewFusePodManager(fuseType FuseMounterType, client kubernetes.Interface, constrainResourceVersion bool) *FusePodManager {
	return &FusePodManager{
		client:                   client,
		constrainResourceVersion: constrainResourceVersion,
		FuseMounterType:          fuseType,
	}
}

func (fpm *FusePodManager) labelsAndListOptionsFor(c *FusePodContext, target string) (map[string]string, metav1.ListOptions) {
	labels := map[string]string{
		FuseVolumeIdLabelKey: mounterutils.ComputeVolumeIdLabelVal(c.VolumeId),
	}
	// ControllerUnPublish cannot get fuseType info,
	// so FuseTypeLabelKey cannot used as a label for Delete
	if c.FuseType != "" {
		labels[FuseTypeLabelKey] = c.FuseType
	}
	if target != "" {
		labels[FuseMountPathHashLabelKey] = mounterutils.ComputeMountPathHash(target)
	}
	listOptions := metav1.ListOptions{
		FieldSelector: fields.OneTermEqualSelector("spec.nodeName", c.NodeName).String(),
		LabelSelector: metav1.FormatLabelSelector(&metav1.LabelSelector{MatchLabels: labels}),
	}
	return labels, listOptions
}

func (fpm *FusePodManager) Create(c *FusePodContext, target string) (*corev1.Pod, error) {
	ctx, cancel := context.WithTimeout(c, fusePodManagerTimeout)
	defer cancel()

	logger := klog.Background().WithValues(
		"volumeId", c.VolumeId,
		"nodeName", c.NodeName,
	)
	podClient := fpm.client.CoreV1().Pods(c.Namespace)
	labels, listOptions := fpm.labelsAndListOptionsFor(c, target)
	podList, err := podClient.List(ctx, listOptions)
	if err != nil {
		return nil, err
	}

	var startingPods []corev1.Pod
	for _, pod := range podList.Items {
		// compare target path to avoid hash conflict
		if !pod.DeletionTimestamp.IsZero() || pod.Annotations[FuseMountPathAnnoKey] != target {
			continue
		}
		switch pod.Status.Phase {
		case corev1.PodSucceeded, corev1.PodFailed:
			// do not immediately delete the pod that has exited,
			// as we may need to view its status or logs to troubleshoot.
			logger.V(1).Info("fuse pod exited, will be cleaned when unmount", "pod", pod.Name)
		case corev1.PodRunning:
			if isFusePodReady(&pod) {
				logger.V(2).Info("already mounted by pod", "pod", pod.Name, "target", target)
				return &pod, nil
			} else {
				startingPods = append(startingPods, pod)
			}
		default:
			startingPods = append(startingPods, pod)
		}
	}

	var fusePod *corev1.Pod
	if len(startingPods) == 0 {
		// create fuse pod for target
		template, err := fpm.PodTemplateSpec(c, target)
		if err != nil {
			return nil, err
		}
		rawPod := corev1.Pod{
			ObjectMeta: template.ObjectMeta,
			Spec:       template.Spec,
		}
		rawPod.GenerateName = fusePodNamePrefix(fpm.Name(), c.FuseType)
		if rawPod.Labels == nil {
			rawPod.Labels = labels
		} else {
			maps.Copy(rawPod.Labels, labels)
		}
		// make ack drain skip fuse pods
		rawPod.Labels[ACKDrainLabelKey] = "skip"

		if rawPod.Annotations == nil {
			rawPod.Annotations = make(map[string]string)
		}
		rawPod.Annotations[FuseMountPathAnnoKey] = target
		rawPod.Annotations[FuseSafeToEvictAnnoKey] = "true"
		// Add the mount-target annotation: oss://bucket/path
		if c.Bucket != "" {
			mountTarget := "oss://" + c.Bucket
			if c.Path != "" && c.Path != "/" {
				mountTarget += "/" + strings.TrimPrefix(c.Path, "/")
			}
			rawPod.Annotations[FuseMountTargetAnnoKey] = mountTarget
			if c.AgenticBucket != "" {
				rawPod.Annotations[FuseAgenticBucketAnnoKey] = c.AgenticBucket
			}
		}

		if c.AuthConfig != nil && c.AuthConfig.DelegatedAssumeRoleARN != "" {
			rawPod.Annotations[FuseAssumeRoleARNAnnotation] = c.AuthConfig.DelegatedAssumeRoleARN
			if c.AuthConfig.DelegatedExternalID != "" {
				rawPod.Annotations[FuseExternalIDAnnotation] = c.AuthConfig.DelegatedExternalID
			}
		}

		logger.V(2).Info("creating fuse pod", "target", target)
		createdPod, err := podClient.Create(ctx, &rawPod, metav1.CreateOptions{})
		if err != nil {
			return nil, err
		}
		logger.V(2).Info("created fuse pod", "pod", createdPod.Name, "target", target)
		fusePod = createdPod
	} else {
		if len(startingPods) > 1 {
			logger.V(1).Info("duplicated fuse pods", "num", len(startingPods), "target", target)
		}
		logger.V(2).Info("found existing fuse pod", "pod", startingPods[0].Name, "target", target)
		fusePod = &startingPods[0]
	}

	logger.V(2).Info("wait until pod is ready", "pod", fusePod.Name)
	fieldSelector := fields.OneTermEqualSelector("metadata.name", fusePod.Name).String()
	lw := cache.ToListWatcherWithWatchListSemantics(&cache.ListWatch{
		WatchFunc: func(options metav1.ListOptions) (watch.Interface, error) {
			options.FieldSelector = fieldSelector
			return podClient.Watch(ctx, options)
		},
	}, fpm.client)
	_, err = watchtools.Until(ctx, fusePod.ResourceVersion, lw, func(event watch.Event) (bool, error) {
		if event.Type == watch.Deleted {
			return false, fmt.Errorf("fuse pod %s was deleted", fusePod.Name)
		}
		pod, ok := event.Object.(*corev1.Pod)
		if !ok {
			return false, errors.New("failed to cast event Object to Pod")
		}
		fusePod = pod
		if pod.Status.Phase == corev1.PodSucceeded || pod.Status.Phase == corev1.PodFailed {
			return false, fmt.Errorf("fuse pod %s exited", pod.Name)
		}
		return pod.Status.Phase == corev1.PodRunning && isFusePodReady(pod), nil
	})
	if err != nil {
		return nil, err
	}
	logger.V(2).Info("fuse pod is ready", "pod", fusePod.Name)
	return fusePod, nil
}

func (fpm *FusePodManager) Delete(c *FusePodContext) error {
	ctx, cancel := context.WithTimeout(c, fusePodManagerTimeout)
	defer cancel()

	logger := klog.FromContext(ctx).WithValues("namespace", c.Namespace)

	_, listOptions := fpm.labelsAndListOptionsFor(c, "")

	podClient := fpm.client.CoreV1().Pods(c.Namespace)

	// Determine ResourceVersion strategy based on constrainResourceVersion flag
	// true:  Constrain RV="0" to read from watch cache (K8s < 1.31, avoids etcd pressure)
	// false: Use RV="" for consistent reads (K8s >= 1.31, Consistent Reads from Cache)
	resourceVersion := "0"
	if !fpm.constrainResourceVersion {
		resourceVersion = ""
	}

	// Create custom ListWatch with ResourceVersion override
	// Important: We must override ResourceVersion in the ListFunc because
	// the Reflector will set it to relistResourceVersion() which returns "0"
	// for initial list. We override it based on our strategy.
	lw := cache.ToListWatcherWithWatchListSemantics(&cache.ListWatch{
		ListFunc: func(options metav1.ListOptions) (runtime.Object, error) {
			options.ResourceVersion = resourceVersion
			options.FieldSelector = listOptions.FieldSelector
			options.LabelSelector = listOptions.LabelSelector
			return podClient.List(ctx, options)
		},
		WatchFunc: func(options metav1.ListOptions) (watch.Interface, error) {
			options.FieldSelector = listOptions.FieldSelector
			options.LabelSelector = listOptions.LabelSelector
			return podClient.Watch(ctx, options)
		},
	}, fpm.client)
	informer := cache.NewSharedIndexInformer(lw, &corev1.Pod{}, 0, nil)
	deleteNotify := make(chan struct{}, 1)
	deleteNotify <- struct{}{}
	_, err := informer.AddEventHandler(cache.ResourceEventHandlerFuncs{
		DeleteFunc: func(obj any) {
			select {
			case deleteNotify <- struct{}{}:
				logger.V(4).Info("pod deleted")
			default:
				logger.V(4).Info("pod deleted, already notified")
			}
		},
	})
	if err != nil {
		return fmt.Errorf("failed to add event handler to pod informer: %w", err)
	}
	go informer.Run(ctx.Done())
	synced := cache.WaitForCacheSync(ctx.Done(), informer.HasSynced)
	if !synced {
		return fmt.Errorf("failed to wait for caches to sync: %w", ctx.Err())
	}

	for _, obj := range informer.GetStore().List() {
		pod := obj.(*corev1.Pod)
		if pod.DeletionTimestamp == nil {
			logger.V(2).Info("deleting fuse pod", "pod", klog.KObj(pod))
			err := podClient.Delete(ctx, pod.Name, metav1.DeleteOptions{})
			if err != nil {
				if apiserrors.IsNotFound(err) {
					continue
				}
				return fmt.Errorf("failed to delete pod %s: %w", pod.Name, err)
			}
		} else {
			logger.V(2).Info("fuse pod already terminating", "pod", klog.KObj(pod))
		}
	}

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for pods deleted: %w", ctx.Err())
		case <-deleteNotify:
			n := len(informer.GetStore().ListKeys())
			if n == 0 {
				logger.V(2).Info("all pods deleted")
				return nil
			}
			logger.V(2).Info("wait for pods deleted", "count", n)
		}
	}
}

func isFusePodReady(pod *corev1.Pod) bool {
	for _, cond := range pod.Status.Conditions {
		if cond.Type == corev1.PodReady {
			return cond.Status == corev1.ConditionTrue
		}
	}
	return false
}
