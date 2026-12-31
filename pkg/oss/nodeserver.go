//go:build !windows

/*
Copyright 2019 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package oss

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cloud/metadata"
	cnfsv1beta1 "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cnfs/v1beta1"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/common"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/features"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter"
	fpm "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/fuse_pod_manager"
	ossfpm "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/fuse_pod_manager/oss"

	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	utilsos "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils/os"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"k8s.io/client-go/kubernetes"
	"k8s.io/klog/v2"
	mountutils "k8s.io/mount-utils"
)

type nodeServer struct {
	metadata        metadata.MetadataProvider
	locks           *utils.VolumeLocks
	nodeName        string
	clientset       kubernetes.Interface
	cnfsGetter      cnfsv1beta1.CNFSGetter
	rawMounter      mountutils.Interface
	fusePodManagers map[string]*ossfpm.OSSFusePodManager
	ossfsPaths      map[string]string
	common.GenericNodeServer
	skipGlobalMount bool
	mountProxySock  string
	// kernelSupportsRecovery records whether this node's kernel has the
	// fuse_flush_pq symbol (see utilsos.CheckKernelForRecovery). Probed once at
	// startup. When false, opts.Recovery is forced off even if the feature gate
	// is on, falling back to non-recovery mode gracefully.
	kernelSupportsRecovery bool
}

// detectKernelRecoverySupport checks /proc/kallsyms for the fuse_flush_pq
// symbol to determine whether this node's kernel supports FUSE recovery.
// Returns false on any error (symbol missing, file unreadable, etc.).
func detectKernelRecoverySupport() bool {
	if err := utilsos.CheckKernelForRecovery(); err != nil {
		klog.Warningf("Node kernel does NOT support FUSE recovery; ossfs2 mounts on this node will fall back to non-recovery mode: %v", err)
		return false
	}
	klog.Infof("%s; ossfs2 recovery requests will be honored on this node", LogKernelSupportsRecovery)
	return true
}

const (
	metricsHostPrefix      = "/host"
	metricsPathPrefix      = metricsHostPrefix + agentMetricsPathPrefix
	agentMetricsPathPrefix = "/var/run/ossfs/"

	// LogKernelSupportsRecovery is the log message emitted at startup when the
	// node kernel satisfies FUSE recovery prerequisites. E2E tests match on this
	// string to determine per-node recovery support — do not change it without
	// updating the E2E suite.
	LogKernelSupportsRecovery = "Node kernel supports FUSE recovery"
)

// for cases where fuseType does not affect like UnPublishVolume,
// use unifiedFsType instead
var unifiedFsType = mounterutils.OssFsType

// checkMountPointLegacy and checkMountPointFdPassing are the two mount-point
// probe strategies selected by opts.FdPassing in NodePublishVolume. They are
// package variables so tests can replace them with spies.
var checkMountPointLegacy = mounterutils.IsNotLiveMountPoint
var checkMountPointFdPassing = func(mounter mountutils.Interface, target string) (bool, error) {
	return mounterutils.SafeIsNotMountPoint(mounter, target, false)
}

func (ns *nodeServer) NodeGetCapabilities(ctx context.Context, req *csi.NodeGetCapabilitiesRequest) (*csi.NodeGetCapabilitiesResponse, error) {
	return &csi.NodeGetCapabilitiesResponse{Capabilities: []*csi.NodeServiceCapability{
		{
			Type: &csi.NodeServiceCapability_Rpc{
				Rpc: &csi.NodeServiceCapability_RPC{
					Type: csi.NodeServiceCapability_RPC_STAGE_UNSTAGE_VOLUME,
				},
			},
		},
	}}, nil
}

func validateNodePublishVolumeRequest(m mountutils.Interface, req *csi.NodePublishVolumeRequest) error {
	valid, err := utils.ValidateMountTarget(m, req.GetTargetPath())
	if !valid {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	return nil
}

// NodePublishVolume handles volume mount requests for OSS volumes.
//
// Runtime type support:
//   - Runtime types when using csi-agent: RunD & MicroVM
//   - Runtime types when using proxy mounter: RunC & RunD
//   - Runtime types when using cmd mounter: MicroVM
//
// Parameter semantics:
//   - opts.DirectAssigned: Configured via PV attributes to declare whether skipGlobalMount is needed.
//     true: COCO or RunD. Originally used to declare COCO, later extended to distinguish
//     runc&rund mixed deployment scenarios, where true means rund, false means runc.
//     Note: opts.DirectAssigned defaults to false, and only has meaning when true.
//     When false, it may represent various runtime types other than COCO depending on different runtime environments.
//   - ns.skipGlobalMount: Nodeserver configuration exclusive to csi-agent binary. true: RunD or MicroVM
//   - socketPath: Socket path used to communicate with proxy mounter. non-empty: RunC or RunD
//
// Token rotation support:
//
//	For non-COCO runtime types (RunC, RunD, MicroVM), token rotation is supported when:
//	- The mount point already exists
//	- SecurityToken is provided in secrets
//	The token rotation is handled by interceptors (OssfsSecretInterceptor) which will:
//	- Update token files in the credential directory
//	- Skip the mount operation (return ErrSkipMount) if mount point already exists
//	- Allow the existing ossfs client to automatically reload the new token
func (ns *nodeServer) NodePublishVolume(ctx context.Context, req *csi.NodePublishVolumeRequest) (*csi.NodePublishVolumeResponse, error) {
	klog.Infof("NodePublishVolume:: Starting Mount volume: %s", req.VolumeId)
	if !ns.locks.TryAcquire(req.VolumeId) {
		return nil, status.Errorf(codes.Aborted, "There is already an operation for %s", req.VolumeId)
	}
	defer ns.locks.Release(req.VolumeId)

	targetPath := req.GetTargetPath()
	if err := validateNodePublishVolumeRequest(ns.rawMounter, req); err != nil {
		return nil, err
	}

	// Rund 3.0 protocol: In rund 3.0 node server (non csi-agent), skip all parameter validation and exit directly
	if features.FunctionalMutableFeatureGate.Enabled(features.RundCSIProtocol3) {
		if ns.clientset != nil && utils.GetPodRunTime(ctx, req, ns.clientset) == utils.RundRunTimeTag {
			klog.Infof("NodePublishVolume: skip as %s enabled", features.RundCSIProtocol3)
			return &csi.NodePublishVolumeResponse{}, nil
		}
	}

	// Parse options and ensure fuseType is not empty
	opts, err := parseOptions(ctx, ns.cnfsGetter, req.GetVolumeContext(), req.GetSecrets(), []*csi.VolumeCapability{req.GetVolumeCapability()}, "", true, ns.kernelSupportsRecovery, ns.metadata)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	// resolve agenticBucket/bucketSpace options
	if err := resolveAgenticBucketOptions(opts, ns.metadata); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	// Resolve mount-proxy socket path. ns.mountProxySock is set by csi-plugin
	// (--mount-proxy-sock flag) or csi-agent (NewCSIAgent), overriding PublishContext.
	socketPath := mounterutils.ResolveMountProxySocket(req.PublishContext, ns.mountProxySock)

	// Determine runtime type based on directAssigned, socketPath, and skipGlobalMount
	// See DetermineRuntimeType for the support matrix.
	// Note: In ACK and ACS GPU scenarios, the socket path is provided by publishContext.
	runtimeType, err := DetermineRuntimeType(opts.DirectAssigned, socketPath, ns.skipGlobalMount)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "failed to determine runtime type: %v", err)
	}
	klog.V(4).InfoS("Determined runtime type", "runtimeType", runtimeType, "directAssigned", opts.DirectAssigned, "hasSocketPath", socketPath != "", "skipGlobalMount", ns.skipGlobalMount)

	// Fold per-pod readOnly into opts.ReadOnly. RunC ignores it (shared
	// attachPath; kubelet/CRI enforces per-pod ro at container bind).
	opts.ReadOnly = effectiveReadOnly(opts.ReadOnly, req.GetReadonly(), runtimeType)

	fusePodManager := ns.fusePodManagers[opts.FuseType]
	if fusePodManager == nil {
		return nil, status.Errorf(codes.Internal, "no fuse pod manager registered for fuseType %q", opts.FuseType)
	}

	// Check and make auth config
	authCfg, err := makeAuthConfig(opts, fusePodManager, ns.metadata, true)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	// Check if targetPath is already mounted (used to determine if token rotation is needed)
	// Note: For RunC, targetPath may not be mounted even if attachPath is mounted (bind mount not done yet)
	//
	// Two modes require different probes:
	// - fd-passing/recovery: the FUSE connection stays open while the daemon is dead (fuse pod
	//   holds /dev/fuse fd), so statfs would block in D-state. Use SafeIsNotMountPoint (mountinfo)
	//   which is a pure procfs read and cannot block.
	// - Legacy (no fd-passing): a crashed daemon leaves a mount whose root inode stat is still
	//   cached, making the mount look healthy. IsNotLiveMountPoint adds a statfs probe that
	//   reaches the daemon and detects this, auto-unmounting unserviced mounts so they can be
	//   repaired. This is safe because there is no open FUSE fd keeping the connection alive.
	// fd-passing is only effective for RunC; RunD/MicroVM use per-pod daemons
	// without fd-passing and must retain the legacy statfs liveness probe.
	fdPassingEffective := runtimeType == RuntimeTypeRunC && opts.FdPassing

	var notMntTarget bool
	if fdPassingEffective {
		notMntTarget, err = checkMountPointFdPassing(ns.rawMounter, targetPath)
	} else {
		notMntTarget, err = checkMountPointLegacy(ns.rawMounter, targetPath)
	}
	if err != nil {
		return nil, err
	}

	// Handle COCO scenario: do not support republish
	if runtimeType == RuntimeTypeCOCO {
		if !notMntTarget {
			klog.Infof("NodePublishVolume: %s already mounted", targetPath)
			return &csi.NodePublishVolumeResponse{}, nil
		}
		return ns.publishDirectVolume(ctx, req, opts)
	}

	// Overlay requires running inside a VM (Sandbox or RunD) where mount-proxy-server
	// manages the overlay lifecycle. skipGlobalMount indicates the VM environment.
	// Additionally, a dedicated hostPath volume at overlayBaseDir is required;
	// currently only the Sandbox deployment configures this. RunD without the hostPath
	// will fail at mount time with "filesystem not supported as upperdir".
	if opts.Overlay {
		if err = utils.ValidateOverlayRequirements(opts.ReadOnly, ns.skipGlobalMount); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
	}

	mountSource := fmt.Sprintf("%s:%s", opts.MountBucket(), opts.Path)
	needRotateToken := needRotateToken(opts.FuseType, authCfg.Secrets)

	// The mount request must be sent when the target is not mounted, when a token needs
	// rotating, or whenever overlay is in play: merged is a kernel mount that outlives the
	// underlying FUSE, so it never reports ENOTCONN the way a plain FUSE target does and
	// "already mounted" says nothing about health. Forwarding lets the overlay interceptor
	// probe the lower dir and re-mount it when the FUSE died (e.g. mount-proxy crash).
	forwardToMounter := notMntTarget || needRotateToken || opts.Overlay

	var ossfsMounter mounter.Mounter
	var mountOptions []string
	var mountFlags []string

	// New mounter in MicroVM scenario
	if runtimeType == RuntimeTypeMicroVM {
		if !forwardToMounter {
			// case 1: mounted, no token rotation, no overlay — nothing to do
			klog.Infof("NodePublishVolume: %s already mounted", targetPath)
			return &csi.NodePublishVolumeResponse{}, nil
		}
		if notMntTarget || opts.Overlay {
			// case 2-1: new mount, or an overlay republish that may re-mount the lower
			// dir and therefore needs the full option set
			if err = checkOssOptions(opts, fusePodManager); err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
			// MicroVM needs an explicit log destination for ossfs2. OssCmdMounter
			// execs it with systemd-run --scope and getArgs passes no -f, so
			// nothing collects the daemon's stdout and the log_dir=/dev/stdout
			// default just discards the logs. RunC/RunD go through mount-proxy,
			// which does pass -f into a container that captures stdout, so they
			// keep that default.
			//
			// ossfs 1.x needs no equivalent: it has no log_dir option at all and
			// daemonizing without -f sends it to syslog on its own. ossfs2 does
			// not -- without -f it writes to a fixed file path -- hence the
			// explicit override here.
			//
			// log_dir=syslog needs ossfs2 >= v2.0.9, and VERSIONS does not pin the
			// binary that runs here: MicroVM execs /usr/local/bin/ossfs2 from the
			// ECI sandbox guest image, whereas OSSFS2_IMAGE_TAG only drives the
			// fuse pod image and the mount-proxy RPM used by RunC/RunD.
			// TODO: confirm the ECI guest image ships ossfs2 >= v2.0.9.
			mountOptions, mountFlags, err = makeMountOptionsAndFlags(opts, fusePodManager, ns.metadata, req.VolumeCapability, fdPassingEffective, &fpm.MountOptionDefaults{LogDir: "syslog"})
			if err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
			// only for MicroVM
			mountOptions, err = ossfpm.AppendRRSAAuthOptions(ns.metadata, mountOptions, req.VolumeId, targetPath, authCfg)
			if err != nil {
				return nil, status.Error(codes.Internal, err.Error())
			}
		}
		// needRotateToken or new mount
		// case 2-2 & 3: New mounter with cmd-mounter and interceptors.
		// For token rotation, skip validation to avoid CSI version iteration updates causing failures.
		// The interceptor will handle updating token files and skipping the mount operation.
		interceptors, ok := ossfpm.GetFuseMountInterceptors(opts.FuseType)
		if !ok {
			klog.ErrorS(errors.New("error getting fuse mount interceptors"), "no interceptors found", "fuseType", opts.FuseType)
		}
		ossfsMounter = mounter.NewForMounter(
			mounter.NewOssCmdMounter(ns.ossfsPaths[opts.FuseType], req.VolumeId, ns.rawMounter),
			interceptors...,
		)
	}

	// New mounter in RunC and RunD scenario
	// RunC and RunD share the same mounter and the related preparation logic
	if runtimeType == RuntimeTypeRunD || runtimeType == RuntimeTypeRunC {
		if !forwardToMounter {
			// case 1: mounted, no token rotation, no overlay — nothing to do
			klog.Infof("NodePublishVolume: %s already mounted", targetPath)
			return &csi.NodePublishVolumeResponse{}, nil
		}
		if notMntTarget || opts.Overlay {
			// case 2-1: new mount, or an overlay republish that may re-mount the lower
			// dir and therefore needs the full option set
			if err = checkOssOptions(opts, fusePodManager); err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
			mountOptions, mountFlags, err = makeMountOptionsAndFlags(opts, fusePodManager, ns.metadata, req.VolumeCapability, fdPassingEffective, nil)
			if err != nil {
				return nil, status.Error(codes.InvalidArgument, err.Error())
			}
		}
		// needRotateToken or new mount
		// case 2 & 3: New mounter with proxy-mounter.
		// ProxyMounter will forward the request to proxy server, which has interceptors configured
		ossfsMounter = mounter.NewForMounter(mounter.NewProxyMounter(socketPath, ns.rawMounter))
	}

	// Perform mount operation (or token rotation)
	// The interceptor will check mount point existence and handle token rotation:
	// - If mount point exists and token rotation is needed: update token files and return ErrSkipMount
	// - If mount point doesn't exist: proceed with normal mount

	// When work as csi-agent, directly mount on the target path.
	if runtimeType == RuntimeTypeRunD || runtimeType == RuntimeTypeMicroVM {
		var metricsPath string
		if notMntTarget || opts.Overlay {
			// Overlay can restart its lower mount on republish. Only the first
			// publish needs to create metadata in the agent's filesystem.
			metricsPath = publishedMetricsPath(req)
			if notMntTarget && metricsPath != "" {
				dir := metricsPath
				if runtimeType == RuntimeTypeRunD {
					dir = metricsHostPrefix + dir
				}
				utils.WritePodMetricsInfo(dir, req, opts.MetricsTop, opts.FuseType, "oss", opts.MountBucket())
			}
		}
		// fd-passing and recovery are not enabled for RunD/MicroVM:
		// 1. Both depend on ProxyMounter (only available for RunC/RunD with proxy)
		// 2. Recovery requires extra volumes (/sys/fs/fuse/) mounted in fuse pod
		// 3. In RunC the FUSE daemon is shared across pods, making recovery more
		//    critical; RunD/MicroVM has per-pod daemons with lower blast radius
		// TODO: enable for RunD after stabilization in RunC
		err := ossfsMounter.ExtendedMount(ctx, &mounter.MountOperation{
			Source:      mountSource,
			Target:      targetPath,
			FsType:      opts.FuseType,
			Options:     mountOptions,
			Secrets:     authCfg.Secrets,
			MetricsPath: metricsPath,
			Overlay:     opts.Overlay,
		})
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		if !notMntTarget {
			// Republish: a token rotation, or an overlay recovery
			klog.Infof("NodePublishVolume(csi-agent): successfully republished %s on %s", mountSource, targetPath)
		} else {
			klog.Infof("NodePublishVolume(csi-agent): successfully mounted %s on %s", mountSource, targetPath)
		}
		return &csi.NodePublishVolumeResponse{}, nil
	} // else: runtimeType == RuntimeTypeRunC

	// Note: For RunC, if attachPath is already mounted, ExtendedMount is skipped (only bind mount was done above)
	attachPath := mounterutils.GetAttachPath(req.VolumeId, mounterutils.OssFuseAttachDir)
	// fuseUnsafe=true: in fd-passing mode, attachPath may be a FUSE mount with dead daemon
	// but alive connection (fuse pod holds /dev/fuse fd), stat would D-state hang
	notMntAttach, err := mounterutils.SafeIsNotMountPoint(ns.rawMounter, attachPath, fdPassingEffective)
	if err != nil {
		return nil, err
	}

	// If attachPath is not mounted (new mounts), or targetPath is mounted (token rotation),
	// we need to call ExtendedMount
	if !notMntTarget || notMntAttach {
		var metricsPath string
		if notMntAttach {
			// new mounts
			metricsPath = utils.WriteSharedMetricsInfo(metricsPathPrefix, req, opts.FuseType, "oss", opts.MountBucket(), attachPath)
			if opts.RecoveryDegraded {
				metricsDir := utils.GetFuseMetricsMountDir(metricsPathPrefix, req.GetVolumeId())
				_ = utils.WriteAndSyncFile(filepath.Join(metricsDir, utils.MetricsRecoveryDegraded), []byte("1"), 0o644)
			}
		}
		// Fd-passing and recovery are enabled only for RunC:
		// the FUSE daemon is shared across pods via bind mounts, so a daemon crash
		// affects all consumers — recovery provides automatic failover.
		// For token rotation (attachPath already mounted), disable fd-passing and
		// recovery: no new kernel mount or daemon start is needed.
		err = ossfsMounter.ExtendedMount(ctx, &mounter.MountOperation{
			Source:      mountSource,
			Target:      attachPath,
			FsType:      opts.FuseType,
			Options:     mountOptions,
			Args:        mountFlags, // consumed by proxy client for kernel mount in fd-passing mode; ignored otherwise
			Secrets:     authCfg.Secrets,
			MetricsPath: metricsPath,
			FdPassing:   fdPassingEffective && notMntAttach,
			Recovery:    opts.Recovery && notMntAttach,
		})
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		if !notMntTarget {
			klog.Infof("NodePublishVolume: successfully rotated token for volume %s on %s", req.VolumeId, attachPath)
			return &csi.NodePublishVolumeResponse{}, nil
		}
		// should not return here, still need to bind mount
		klog.Infof("NodePublishVolume: successfully mounted volume %s on %s", req.VolumeId, attachPath)
	}

	// If attachPath is mounted, we only need bind mount (no ExtendedMount)
	// Note: Since targetPath does not exist in this scenario, options validation is still performed.
	// This behavior is consistent with previous implementations.
	if err := ns.rawMounter.Mount(attachPath, targetPath, "", []string{"bind"}); err != nil {
		return nil, status.Errorf(codes.Internal, "bind mount failed: %v", err)
	}
	klog.Infof("NodePublishVolume: bind mounted %s to %s", attachPath, targetPath)

	return &csi.NodePublishVolumeResponse{}, nil
}

// publishedMetricsPath returns the directory as seen by the OSS client.
func publishedMetricsPath(req *csi.NodePublishVolumeRequest) string {
	if utils.IsSubstrateVolumeContext(req.VolumeContext) {
		return ""
	}
	var dir string
	if parent, ok := strings.CutSuffix(strings.TrimRight(req.TargetPath, "/"), "/mount"); ok {
		// Legacy ossfs derives the PV name from kubelet's <pv>/mount.
		dir = filepath.Base(parent)
	} else {
		// Sandbox targets can share a parent, even for the same volume.
		dir = fmt.Sprintf("%x", sha256.Sum256([]byte(req.VolumeId+"\x00"+req.TargetPath)))
	}
	return agentMetricsPathPrefix + utils.MountOwnerUID(req.VolumeContext) + "/" + dir + "/"
}

func validateNodeUnpublishVolumeRequest(m mountutils.Interface, req *csi.NodeUnpublishVolumeRequest) error {
	valid, err := utils.ValidateMountTarget(m, req.GetTargetPath())
	if !valid {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	return nil
}

func (ns *nodeServer) NodeUnpublishVolume(ctx context.Context, req *csi.NodeUnpublishVolumeRequest) (*csi.NodeUnpublishVolumeResponse, error) {
	klog.Infof("NodeUnpublishVolume: Starting Umount OSS: %s", req.TargetPath)
	if !ns.locks.TryAcquire(req.VolumeId) {
		return nil, status.Errorf(codes.Aborted, "There is already an operation for %s", req.VolumeId)
	}
	defer ns.locks.Release(req.VolumeId)
	targetPath := req.TargetPath
	err := validateNodeUnpublishVolumeRequest(ns.rawMounter, req)
	if err != nil {
		return nil, err
	}
	if isDirectVolumePath(targetPath) {
		return ns.unPublishDirectVolume(ctx, req)
	}

	// fuseUnsafe=false: by the time NodeUnpublish runs, kubelet has already killed
	// the pod's containers, closing all fds to the FUSE mount — connection is dead.
	// Note: this delegates to CleanupMountPoint with extensiveMountPointCheck=false,
	// whereas the original code used true. The difference is immaterial for FUSE mounts
	// (FUSE has an independent st_dev, so stat-only check works correctly).
	err = mounterutils.SafeCleanupFuseMount(targetPath, ns.rawMounter, false)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to unmount target %q: %v", targetPath, err)
	}
	klog.Infof("NodeUnpublishVolume: Umount OSS Successful: %s", targetPath)

	// Best-effort cleanup of overlay lower dir (FUSE mount).
	// In RunD/Sandbox with overlay, mount-proxy-server mounted FUSE to a lower dir.
	// After overlay unmount above, the lower dir mount may still be alive.
	// VM destruction will reclaim all resources regardless.
	mounterutils.CleanupOverlayLowerDir(targetPath)

	return &csi.NodeUnpublishVolumeResponse{}, nil
}

func (ns *nodeServer) NodeStageVolume(
	ctx context.Context,
	req *csi.NodeStageVolumeRequest) (
	*csi.NodeStageVolumeResponse, error) {
	return &csi.NodeStageVolumeResponse{}, nil
}

func (ns *nodeServer) NodeUnstageVolume(
	ctx context.Context,
	req *csi.NodeUnstageVolumeRequest) (
	*csi.NodeUnstageVolumeResponse, error) {
	klog.Infof("NodeUnstageVolume: starting to unmount volume, volumeId: %s, target: %v", req.VolumeId, req.StagingTargetPath)
	if !ns.locks.TryAcquire(req.VolumeId) {
		return nil, status.Errorf(codes.Aborted, "There is already an operation for %s", req.VolumeId)
	}
	defer ns.locks.Release(req.VolumeId)

	attachPath := mounterutils.GetAttachPath(req.VolumeId, mounterutils.OssFuseAttachDir)
	// fuseUnsafe=true unconditionally: NodeUnstage has no access to the volume's
	// fd-passing state, and must be safe for both modes. In fd-passing mode, the
	// fuse pod still holds /dev/fuse fd (ControllerUnpublish deletes it later),
	// so stat would hang. In legacy mode this is harmless — the mountinfo+syscall
	// path produces the same result as the standard CleanupMountPoint.
	if err := mounterutils.SafeCleanupFuseMount(attachPath, ns.rawMounter, true); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to unmount target %q: %v", attachPath, err)
	}

	// The metricsPath in fuse Pod will be cleaned and not allowed to update the metrics
	utils.RemoveMetrics(metricsPathPrefix, req)

	// fuseUnsafe=false: legacy staging path never used fd-passing, no "daemon dead + fd held" scenario
	if err := mounterutils.SafeCleanupFuseMount(req.StagingTargetPath, ns.rawMounter, false); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to unmount target %q: %v", req.StagingTargetPath, err)
	}

	// Note: credentialSecret has been deprecated, but we still need to clean up the credentialSecret
	// in case csi-plugin is upgraded from these versions.
	// credentialSecret only supports ossfs.
	if err := mounterutils.CleanupCredentialSecret(ctx, ns.clientset, ns.nodeName, req.VolumeId, unifiedFsType); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to cleanup ossfs credential secret: %v", err)
	}
	return &csi.NodeUnstageVolumeResponse{}, nil
}

type publishRequest interface {
	GetVolumeCapability() *csi.VolumeCapability
	GetReadonly() bool
	GetVolumeContext() map[string]string
	GetSecrets() map[string]string
}
