package ossfs2

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cloud/metadata"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/features"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter"
	fpm "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/fuse_pod_manager"
	ossfpm "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/fuse_pod_manager/oss"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/interceptors"
	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/klog/v2"
	"k8s.io/utils/ptr"
)

func init() {
	ossfpm.RegisterFuseMounter(mounterutils.OssFs2Type, NewFuseOssfs)
	ossfpm.RegisterFuseMounterPath(mounterutils.OssFs2Type, "/usr/local/bin/ossfs2")
	ossfpm.RegisterFuseInterceptors(mounterutils.OssFs2Type, []mounter.MountInterceptor{interceptors.Ossfs2SecretInterceptor})
}

var defaultOssfs2Dbglevel = fpm.DebugLevelInfo

type fuseOssfs struct {
	config fpm.FuseContainerConfig
}

var ossfs2Dbglevels = map[string]string{
	fpm.DebugLevelDebug: "debug",
	fpm.DebugLevelInfo:  "info",
}

func NewFuseOssfs(csiCfg utils.Config, m metadata.MetadataProvider) ossfpm.OSSFuseMounterType {
	config := fpm.ExtractFuseContainerConfig(csiCfg, mounterutils.OssFs2Type)
	// set default image
	ossfpm.SetDefaultImage(mounterutils.OssFs2Type, m, &config)
	// set default memory request
	if _, ok := config.Resources.Requests[corev1.ResourceMemory]; !ok {
		config.Resources.Requests[corev1.ResourceMemory] = resource.MustParse("50Mi")
	}

	return &fuseOssfs{config: config}
}

func (f *fuseOssfs) Name() string {
	return mounterutils.OssFs2Type
}
func (f *fuseOssfs) PrecheckAuthConfig(o *ossfpm.Options, onNode bool) error {

	if o.AuthType != ossfpm.AuthTypeRRSA && o.AssumeRoleArn != "" {
		return fmt.Errorf("only support access OSS through STS AssumeRole when authType is RRSA")
	}

	switch o.AuthType {
	case ossfpm.AuthTypeRRSA:
		if err := ossfpm.CheckRRSAParams(o); err != nil {
			return err
		}
	case ossfpm.AuthTypeSTS:
		// rolename may retrieve from metadata service
		if onNode && o.RoleName == "" {
			return fmt.Errorf("missing roleName or ramRole in volume attributes")
		}
	case ossfpm.AuthTypeAgentIdentity:
		if err := ossfpm.ValidateAgentIdentity(o); err != nil {
			return err
		}
	case "":
		if features.FunctionalMutableFeatureGate.Enabled(features.RundCSIProtocol3) {
			return nil
		}
		// conflict by secret-volume and republish-token-rotate
		sv := o.SecretRef != ""
		rtr := o.SecurityToken != ""
		if sv && rtr {
			return fmt.Errorf("token and secretRef cannot be set at the same time")
		}
		if sv || rtr {
			if o.AkID != "" || o.AkSecret != "" {
				return fmt.Errorf("AK and secretRef cannot be set at the same time")
			}
			if o.SecretRef == mounterutils.GetCredentialsSecretName(mounterutils.OssFsType) {
				return fmt.Errorf("invalid SecretRef name")
			}
			return nil
		}
		// aksk may retrieve from ENV
		if onNode && (o.AkID == "" || o.AkSecret == "") {
			return fmt.Errorf("missing access key in node publish secret")
		}
	default:
		return fmt.Errorf("%s do not support authType: %s", f.Name(), o.AuthType)
	}
	return nil
}

func (f *fuseOssfs) MakeAuthConfig(o *ossfpm.Options, m metadata.MetadataProvider) (authCfg *fpm.AuthConfig, err error) {
	authCfg = &fpm.AuthConfig{AuthType: o.AuthType}
	switch o.AuthType {
	case ossfpm.AuthTypeRRSA:
		rrsaCfg, err := ossfpm.GetRRSAConfig(o, m)
		if err != nil {
			return nil, fmt.Errorf("Get RoleArn and OidcProviderArn for RRSA error: %v", err)
		}
		authCfg.RrsaConfig = rrsaCfg
		authCfg.RRSAEndpoint = o.RRSAEndpoint
		authCfg.RRSACaSecret = o.RRSACaSecret
		authCfg.RRSAAudience = o.RRSAAudience
	case ossfpm.AuthTypeSTS:
		authCfg.RoleName = o.RoleName
	case ossfpm.AuthTypeAgentIdentity:
		authCfg.AgentIdentityConfig = ossfpm.MakeAgentIdentityConfig(o)
	case "":
		// fixed credentials
		if o.AkID != "" && o.AkSecret != "" {
			authCfg.Secrets = map[string]string{
				mounterutils.GetPasswdFileName(f.Name()): fmt.Sprintf("--oss_access_key_id=%s\n--oss_access_key_secret=%s", o.AkID, o.AkSecret),
			}
			return authCfg, nil
		}

		// secret volume for STS.Token
		if o.SecretRef != "" {
			authCfg.SecretRef = o.SecretRef
			return authCfg, nil
		}

		// republish token retoate for STS.Token
		authCfg.Secrets = map[string]string{
			mounterutils.KeyAccessKeyId:     o.AccessKeyId,
			mounterutils.KeyAccessKeySecret: o.AccessKeySecret,
			mounterutils.KeySecurityToken:   o.SecurityToken,
			mounterutils.KeyExpiration:      o.Expiration, // not in use for ossfs2 now
		}
	default:
		return nil, fmt.Errorf("%s do not support authType: %s", f.Name(), o.AuthType)
	}
	return authCfg, nil
}

func (f *fuseOssfs) MakeMountOptions(o *ossfpm.Options, m metadata.MetadataProvider) (mountOptions []string, err error) {
	mountOptions = append(mountOptions,
		"oss_endpoint="+o.URL,
		"oss_bucket="+o.MountBucket(),
		"oss_bucket_prefix="+o.Path,
	)

	if o.ReadOnly {
		mountOptions = append(mountOptions, "ro=true")
	}

	if o.MetricsTop != "" {
		mountOptions = append(mountOptions, "use_metrics=true")
		mountOptions = append(mountOptions, fmt.Sprintf("metrics_top=%s", o.MetricsTop))
	}

	region := ossfpm.ResolveRegion(o, m)

	if ossfpm.UseV4(o) {
		if region == "" {
			return nil, fmt.Errorf("SigV4 is not supported without region")
		}
		mountOptions = append(mountOptions, fmt.Sprintf("oss_region=%s", region))
	}

	// AgenticBucket / BucketSpace support
	if o.AgenticBucket != "" {
		mountOptions = append(mountOptions,
			"auto_create_bucket=true",
			fmt.Sprintf("agentic_bucket=%s", o.AgenticBucket),
		)
	}

	authOptions, err := f.getAuthOptions(o, region)
	if err != nil {
		return nil, err
	}
	mountOptions = append(mountOptions, authOptions...)

	return
}

func (f *fuseOssfs) PodTemplateSpec(c *fpm.FusePodContext, target string) (*corev1.PodTemplateSpec, error) {
	spec, err := f.buildPodSpec(c, target)
	if err != nil {
		return nil, err
	}

	pod := new(corev1.PodTemplateSpec)
	pod.Spec = spec

	pod.Annotations = maps.Clone(f.config.Annotations)
	pod.Labels = maps.Clone(f.config.Labels)
	return pod, nil
}

func (f *fuseOssfs) getAuthOptions(o *ossfpm.Options, region string) (mountOptions []string, err error) {
	switch o.AuthType {
	case ossfpm.AuthTypeRRSA:
		rrsaEndpoint := o.RRSAEndpoint
		if rrsaEndpoint == "" {
			ep, err := utils.GetSTSEndpoint(region)
			if err != nil {
				return nil, fmt.Errorf("sts endpoint: %w", err)
			}
			rrsaEndpoint = ep
		}
		mountOptions = append(mountOptions, fmt.Sprintf("rrsa_endpoint=%s", rrsaEndpoint))
		if caFile := ossfpm.RRSACAFile(o); caFile != "" {
			mountOptions = append(mountOptions, "rrsa_ca_file="+caFile)
		}
		// An explicit RRSA endpoint returns the final credentials on every
		// refresh. Only direct STS exchange chains roles locally in ossfs.
		if o.RRSAEndpoint == "" && o.AssumeRoleArn != "" {
			mountOptions = append(mountOptions, fmt.Sprintf("assume_role_arn=%s", o.AssumeRoleArn))
			if o.ExternalId != "" {
				mountOptions = append(mountOptions, fmt.Sprintf("assume_role_external_id=%s", o.ExternalId))
			}
		}
	case ossfpm.AuthTypeSTS:
		if o.RoleName != "" {
			mountOptions = append(mountOptions, "ram_role="+o.RoleName)
		}
	case ossfpm.AuthTypeAgentIdentity:
		mountOptions = append(mountOptions, ossfpm.GetAgentIdentityOptions(o)...)
	case "":
		// fixed credentials
		if o.AkID != "" && o.AkSecret != "" {
			// it will make passwd_file option in mount-proxy server as it's under a tempdir
			return
		}

		// secret volume for STS.Token
		if o.SecretRef != "" {
			mountOptions = append(mountOptions,
				fmt.Sprintf("oss_sts_multi_conf_ak_file=%s", filepath.Join(mounterutils.GetConfigDir(o.FuseType), mounterutils.GetPasswdFileName(o.FuseType), mounterutils.KeyAccessKeyId)),
				fmt.Sprintf("oss_sts_multi_conf_sk_file=%s", filepath.Join(mounterutils.GetConfigDir(o.FuseType), mounterutils.GetPasswdFileName(o.FuseType), mounterutils.KeyAccessKeySecret)),
				fmt.Sprintf("oss_sts_multi_conf_token_file=%s", filepath.Join(mounterutils.GetConfigDir(o.FuseType), mounterutils.GetPasswdFileName(o.FuseType), mounterutils.KeySecurityToken)),
			)
		}

		// republish token retoate for STS.Token
		// it will make passwd_file option in mount-proxy server as it's under a tempdir
	}
	return
}

func (f *fuseOssfs) buildPodSpec(c *fpm.FusePodContext, target string) (spec corev1.PodSpec, _ error) {
	targetDir := filepath.Dir(target)
	targetDirVolume := corev1.Volume{
		Name: "target-dir",
		VolumeSource: corev1.VolumeSource{
			HostPath: &corev1.HostPathVolumeSource{
				Path: targetDir,
				Type: ptr.To(corev1.HostPathDirectoryOrCreate),
			},
		},
	}
	// In runc scenarios, CSI currently only supports shared mounting mode.
	// Therefore, narrowing down the mount path to the sha256(volumeId) directory
	// does not affect.
	// Note: Reuse the same metrics directory path as ossfs like targetDir.
	// Since ossfs and ossfs2 always run in separate pods (one per volume),
	// they won't interfere with each other even when using the same path pattern.
	metricsDir := utils.GetFuseMetricsMountDir("/var/run/ossfs", c.VolumeId)
	metricsDirVolume := corev1.Volume{
		Name: "metrics-dir",
		VolumeSource: corev1.VolumeSource{
			HostPath: &corev1.HostPathVolumeSource{
				Path: metricsDir,
				Type: ptr.To(corev1.HostPathDirectoryOrCreate),
			},
		},
	}

	// Mount /sys/fs/fuse/connections directory for recovery support.
	// When recovery is triggered, the server needs to write to the flush file
	// (e.g., echo 1 > /sys/fs/fuse/connections/<ctr>/flush) to abort stale FUSE
	// connections before remounting. This directory must be accessible from within
	// the fuse pod.
	fuseConnectionsDir := "/sys/fs/fuse/connections"
	fuseConnectionsDirVolume := corev1.Volume{
		Name: "fuse-connections-dir",
		VolumeSource: corev1.VolumeSource{
			HostPath: &corev1.HostPathVolumeSource{
				Path: fuseConnectionsDir,
				Type: ptr.To(corev1.HostPathDirectory),
			},
		},
	}

	spec.Volumes = []corev1.Volume{targetDirVolume, metricsDirVolume}
	if c.Recovery {
		spec.Volumes = append(spec.Volumes, fuseConnectionsDirVolume)
	}

	socketPath := mounterutils.GetMountProxySocketPath(c.VolumeId, mounterutils.OssFuseAttachDir)

	// If FdPassing is enabled, the fuse pod no longer needs privileged mode because
	// the kernel mount is performed by the CSI client (csi-plugin or csi-agent) and
	// the FUSE fd is passed to this pod via SCM_RIGHTS.
	//
	// Caveat: if EnableFUSEFdPassing is enabled on the node (csi-plugin) but NOT on
	// the controller (csi-provisioner), the controller will NOT set FdPassing=true
	// in the mount request. The pod will therefore be created with privileged=true,
	// even though the feature gate is enabled on the node. Both components must have
	// the feature gate enabled for non-privileged mode to take effect.
	privileged := !c.FdPassing

	// Similarly, if recovery is enabled on the node but NOT on the controller,
	// the controller will NOT set Recovery=true in the mount request. The fuse pod
	// will be created without /sys/fs/fuse/connections mount and without recovery
	// capabilities, even though the node supports it. Both components must have
	// recovery enabled for automatic healing to work.

	// Legacy mode: Bidirectional propagation so the fuse pod's FUSE mount is
	// visible on the host. Requires privileged.
	// Fd-passing mode: HostToContainer propagation so the host's FUSE mount
	// (done by csi-plugin) is visible inside the fuse pod for mount-point
	// validation and FUSE channel ID lookup. Does not require privileged.
	targetDirMount := corev1.VolumeMount{
		Name:      targetDirVolume.Name,
		MountPath: targetDir,
	}
	if c.FdPassing {
		hostToContainer := corev1.MountPropagationHostToContainer
		targetDirMount.MountPropagation = &hostToContainer
	} else {
		bidirectional := corev1.MountPropagationBidirectional
		targetDirMount.MountPropagation = &bidirectional
	}

	container := corev1.Container{
		Name:  f.Name(),
		Image: f.config.Image,
		VolumeMounts: []corev1.VolumeMount{
			targetDirMount,
			{
				Name:      metricsDirVolume.Name,
				MountPath: metricsDirVolume.HostPath.Path,
			},
		},
		SecurityContext: &corev1.SecurityContext{
			Privileged: &privileged,
		},
		ReadinessProbe: &corev1.Probe{
			ProbeHandler: corev1.ProbeHandler{
				Exec: &corev1.ExecAction{
					Command: []string{
						"test", "-S", socketPath,
					},
				},
			},
			PeriodSeconds:    2,
			FailureThreshold: 5,
		},
	}

	if c.Recovery {
		container.VolumeMounts = append(container.VolumeMounts, corev1.VolumeMount{
			Name:      fuseConnectionsDirVolume.Name,
			MountPath: fuseConnectionsDir,
		})
	}

	f.buildAuthSpec(c, target, &spec, &container)

	container.Args = []string{"--socket=" + socketPath, "-v=4"}

	if strings.ToLower(f.config.Extra["set-dumpable"]) == "true" {
		container.Env = append(container.Env, corev1.EnvVar{Name: "SET_DUMPABLE", Value: "true"})
	}

	spec.Containers = []corev1.Container{container}
	spec.NodeName = c.NodeName
	spec.HostNetwork = true
	spec.DNSPolicy = c.PodTemplateConfig.DnsPolicy
	if spec.DNSPolicy == "" && c.AuthConfig != nil && c.AuthConfig.RRSAEndpoint != "" {
		spec.DNSPolicy = corev1.DNSClusterFirstWithHostNet
	}
	spec.PriorityClassName = "system-node-critical"
	spec.Tolerations = []corev1.Toleration{{Operator: corev1.TolerationOpExists}}
	return
}

const (
	KeyLogLevel = "log_level"
	KeyLogDir   = "log_dir"

	// defaultLogDir sends ossfs2 logs to the container's stdout, where the
	// runtime collects them. Callers whose daemon is not a container override
	// this via MountOptionDefaults.LogDir.
	defaultLogDir = "/dev/stdout"
)

func (f *fuseOssfs) AddDefaultMountOptions(options []string, defaults *fpm.MountOptionDefaults) []string {
	// Include environment options before checking which defaults are missing.
	// The node-side options builder handles deduplication for non-fd-passing mounts.
	defaultOSSFSOptions := os.Getenv("DEFAULT_OSSFS2_OPTIONS")
	if defaultOSSFSOptions != "" {
		options = append(options, strings.Split(defaultOSSFSOptions, ",")...)
	}

	tm := mounterutils.IndexMountOptions(options)

	// set default log level
	if _, ok := tm[KeyLogLevel]; !ok {
		level, ok := ossfs2Dbglevels[f.config.Dbglevel]
		if ok {
			options = append(options, fmt.Sprintf("log_level=%s", level))
		} else {
			if f.config.Dbglevel != "" {
				klog.Warningf("invalid dbglevel for ossfs: %q, use default dbglevel %s", f.config.Dbglevel, defaultOssfs2Dbglevel)
			}
			options = append(options, fmt.Sprintf("log_level=%s", ossfs2Dbglevels[defaultOssfs2Dbglevel]))
		}
	}

	// set default log dir
	if _, ok := tm[KeyLogDir]; !ok {
		logDir := defaultLogDir
		if defaults != nil && defaults.LogDir != "" {
			logDir = defaults.LogDir
		}
		options = append(options, fmt.Sprintf("%s=%s", KeyLogDir, logDir))
	}

	// set use_metrics to enabled monitoring by default
	if _, ok := tm["use_metrics"]; !ok {
		if f.config.MetricsMode != fpm.MetricsModeDisabled {
			options = append(options, "use_metrics=true")
		}
	}

	return options
}

func (f *fuseOssfs) buildAuthSpec(c *fpm.FusePodContext, target string, spec *corev1.PodSpec, container *corev1.Container) {
	if spec == nil || container == nil {
		return
	}
	authCfg := c.AuthConfig
	if authCfg == nil {
		return
	}

	switch authCfg.AuthType {
	case ossfpm.AuthTypeSTS:
	case ossfpm.AuthTypeRRSA:
		if authCfg.RrsaConfig == nil {
			return
		}
		spec.ServiceAccountName = authCfg.RrsaConfig.ServiceAccountName
		rrsaMountDir := "/var/run/secrets/ack.alibabacloud.com/rrsa-tokens"
		rrsaVolume := corev1.Volume{
			Name: "rrsa-oidc-token",
			VolumeSource: corev1.VolumeSource{
				Projected: &corev1.ProjectedVolumeSource{
					DefaultMode: tea.Int32(0600),
					Sources: []corev1.VolumeProjection{
						{
							ServiceAccountToken: &corev1.ServiceAccountTokenProjection{
								Audience:          cmp.Or(authCfg.RRSAAudience, "sts.aliyuncs.com"),
								ExpirationSeconds: tea.Int64(3600),
								Path:              "token",
							},
						},
					},
				},
			},
		}
		spec.Volumes = append(spec.Volumes, rrsaVolume)
		rrsaVolumeMount := corev1.VolumeMount{
			Name:      rrsaVolume.Name,
			MountPath: rrsaMountDir,
		}
		container.VolumeMounts = append(container.VolumeMounts, rrsaVolumeMount)
		envs := []corev1.EnvVar{
			{
				Name:  "ALIBABA_CLOUD_ROLE_ARN",
				Value: authCfg.RrsaConfig.RoleArn,
			},
			{
				Name:  "ALIBABA_CLOUD_OIDC_PROVIDER_ARN",
				Value: authCfg.RrsaConfig.OidcProviderArn,
			},
			{
				Name:  "ALIBABA_CLOUD_OIDC_TOKEN_FILE",
				Value: rrsaMountDir + "/token",
			},
			{
				Name:  "ROLE_SESSION_NAME",
				Value: mounterutils.GetRoleSessionName(c.VolumeId, target, c.FuseType),
			},
		}
		// Support custom CA secret for RRSA endpoint
		// Note: Secret must be in the same namespace as the fuse pod (ack-csi-fuse)
		if authCfg.RRSACaSecret != "" {
			caVolume := corev1.Volume{
				Name: "rrsa-ca",
				VolumeSource: corev1.VolumeSource{
					Secret: &corev1.SecretVolumeSource{
						SecretName: authCfg.RRSACaSecret,
						Items: []corev1.KeyToPath{
							{
								Key:  "ca.crt",
								Path: "ca.crt",
								Mode: tea.Int32(0644),
							},
						},
					},
				},
			}
			spec.Volumes = append(spec.Volumes, caVolume)
			caVolumeMount := corev1.VolumeMount{
				Name:      caVolume.Name,
				MountPath: "/etc/ssl/certs/rrsa-ca",
				ReadOnly:  true,
			}
			container.VolumeMounts = append(container.VolumeMounts, caVolumeMount)
		}
		container.Env = append(container.Env, envs...)
	case ossfpm.AuthTypeAgentIdentity:
		// agent identity is sandbox-only; token/CA files are placed by an external controller
	case "":
		secretVolumeSource := ossfpm.GetPasswdSecretVolume(authCfg.SecretRef, c.FuseType)
		if secretVolumeSource != nil {
			passwdSecretVolume := corev1.Volume{
				Name: mounterutils.GetPasswdFileName(c.FuseType),
				VolumeSource: corev1.VolumeSource{
					Secret: secretVolumeSource,
				},
			}
			spec.Volumes = append(spec.Volumes, passwdSecretVolume)
			passwdVolumeMont := corev1.VolumeMount{
				Name:      passwdSecretVolume.Name,
				MountPath: mounterutils.GetConfigDir(c.FuseType),
			}
			container.VolumeMounts = append(container.VolumeMounts, passwdVolumeMont)
		}
	}

}
