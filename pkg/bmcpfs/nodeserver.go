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

package bmcpfs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cloud/metadata"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/common"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"k8s.io/klog/v2"
	"k8s.io/mount-utils"
)

type nodeServer struct {
	common.GenericNodeServer
	mounter mount.Interface
	locks   *utils.VolumeLocks
	// credsRoot is where per-volume EFC credential files live; a field so
	// tests can redirect it away from the /run/cnfs hostPath.
	credsRoot string

	// The EFCCache API client is initialized only for volumes that opt in via
	// efcCacheRef. Direct volumes therefore do not depend on the CRD or API.
	cacheGetterMu      sync.Mutex
	cacheGetter        efcCacheGetter
	cacheGetterFactory func() (efcCacheGetter, error)
}

// Keep CleanupMountPoint's checks and directory cleanup, preferring the EFC
// helper in mount-proxy. Fall back to the legacy local unmount only when the
// broker does not support the request or cannot claim the target.
type proxyUnmounter struct {
	mount.Interface
	ctx context.Context
}

func (m *proxyUnmounter) Unmount(target string) error {
	err := m.Interface.(mounter.ProxyUnmounter).ExtendedUnmount(m.ctx, target, "alinas")
	if m.ctx.Err() == nil && errors.Is(err, mounter.ErrTargetNotManagedByBroker) {
		klog.InfoS("Falling back to legacy local unmount", "target", target, "proxyError", err)
		return m.Interface.Unmount(target)
	}
	// Return connection and helper errors for retry instead of bypassing EFC cleanup.
	return err
}

const (
	defaultAlinasMountProxySocket = "/run/cnfs/alinas-mounter.sock"
	metricsPathPrefix             = "/run/cnfs/efc/"

	// EFC mount options managed by this driver. The credential file options
	// are always generated from the driver-managed credentials directory;
	// user-supplied ones are rejected.
	optionKeyAKFile  = "g_unas_AKFile"
	optionKeySTSFile = "g_unas_STSFile"

	// Access point mount option name (EFC GA naming).
	apOptionKey = "accesspoint"
)

func newNodeServer(meta metadata.MetadataProvider) (*nodeServer, error) {
	var nodeID string
	data, err := os.ReadFile(metadata.LingjunConfigFile)
	if err != nil {
		if os.IsNotExist(err) {
			// if not lingjun instance
			isVsc, err := meta.Get(metadata.IsVscEnable)
			if err == nil && isVsc == "true" {
				instance, err := meta.Get(metadata.InstanceID)
				if err != nil {
					return nil, fmt.Errorf("get instance ID failed: %w", err)
				}
				nodeID = VSCNodeIDPrefix + instance
			} else {
				klog.InfoS("Not a lingjun instance", "isVsc", isVsc, "err", err, "nodeID", nodeID)
				nodeID = CommonNodeIDPrefix + os.Getenv(metadata.KUBE_NODE_NAME_ENV)
			}
		} else {
			return nil, fmt.Errorf("read lingjun_config file: %w", err)
		}
	} else {
		var lingjunConfig struct {
			NodeId string `json:"NodeId"`
		}
		if err := json.Unmarshal(data, &lingjunConfig); err != nil {
			return nil, fmt.Errorf("parse lingjun_config: %w", err)
		}
		if lingjunConfig.NodeId == "" {
			return nil, errors.New("unexpected lingjun_config: NodeId is empty")
		}
		nodeID = LingjunNodeIDPrefix + lingjunConfig.NodeId
	}
	klog.Infof("bmcpfsplugin nodeId: %s", nodeID)
	mounter := mounter.NewProxyMounter(defaultAlinasMountProxySocket, mount.NewWithoutSystemd(""))
	return &nodeServer{
		GenericNodeServer: common.GenericNodeServer{NodeID: nodeID},
		locks:             utils.NewVolumeLocks(),
		mounter:           mounter,
		credsRoot:         defaultCredentialsRoot,
	}, nil
}

func (ns *nodeServer) NodeGetCapabilities(ctx context.Context, req *csi.NodeGetCapabilitiesRequest) (*csi.NodeGetCapabilitiesResponse, error) {
	return &csi.NodeGetCapabilitiesResponse{
		Capabilities: []*csi.NodeServiceCapability{
			{
				Type: &csi.NodeServiceCapability_Rpc{
					Rpc: &csi.NodeServiceCapability_RPC{
						Type: csi.NodeServiceCapability_RPC_STAGE_UNSTAGE_VOLUME,
					},
				},
			},
		},
	}, nil
}

func (ns *nodeServer) NodeStageVolume(ctx context.Context, req *csi.NodeStageVolumeRequest) (*csi.NodeStageVolumeResponse, error) {
	return &csi.NodeStageVolumeResponse{}, nil // no-op
}

func (ns *nodeServer) NodeUnstageVolume(ctx context.Context, req *csi.NodeUnstageVolumeRequest) (*csi.NodeUnstageVolumeResponse, error) {
	// All publishes for this volume on the node are gone; drop its EFC
	// credential files.
	if err := ns.cleanupCredentials(req.VolumeId); err != nil {
		return nil, status.Errorf(codes.Internal, "cleanup credentials: %v", err)
	}
	return &csi.NodeUnstageVolumeResponse{}, nil
}

func (ns *nodeServer) NodePublishVolume(ctx context.Context, req *csi.NodePublishVolumeRequest) (
	*csi.NodePublishVolumeResponse, error) {
	if !ns.locks.TryAcquire(req.VolumeId) {
		return nil, status.Errorf(codes.Aborted, "There is already an operation for %s", req.VolumeId)
	}
	defer ns.locks.Release(req.VolumeId)

	notMounted, err := ns.mounter.IsLikelyNotMountPoint(req.TargetPath)
	if err != nil {
		if os.IsNotExist(err) {
			if err := os.MkdirAll(req.TargetPath, os.ModePerm); err != nil {
				return nil, status.Error(codes.Internal, err.Error())
			}
			notMounted = true
		} else {
			return nil, status.Error(codes.Internal, err.Error())
		}
	}
	if !notMounted {
		// Republish (CSIDriver requiresRepublish): the mount point must not be
		// touched, only volume contents may change. Refresh the STS credential
		// file from the latest secrets so external rotation propagates.
		if err := ns.refreshCredentialsOnRepublish(req); err != nil {
			return nil, err
		}
		klog.InfoS("NodePublishVolume: target path is already mounted", "targetPath", req.TargetPath)
		return &csi.NodePublishVolumeResponse{}, nil
	}

	userMountOptions := append([]string(nil), req.VolumeCapability.GetMount().GetMountFlags()...)
	mountOptions := append([]string(nil), userMountOptions...)
	networkType := req.PublishContext[_networkType]
	var source string
	if err := validateCredentialMountOptions(mountOptions); err != nil {
		return nil, err
	}
	switch networkType {
	case networkTypeVPC:
		source = req.PublishContext[_vpcMountTarget]
		mountOptions = append(mountOptions, "net=tcp")
	case networkTypeVSC:
		mountOptions = append(mountOptions, "_netdev,net=vsc")
		source = req.PublishContext[_vscMountTarget]
	default:
		return nil, status.Errorf(codes.InvalidArgument, "unknown CPFS mountTarget networkType: %q", networkType)
	}
	if source == "" {
		return nil, status.Error(codes.InvalidArgument, "mountTarget is empty")
	}

	// Default g_lease_Enable=false unless user explicitly specified it
	// it turns on write caching for both data and metadata (backend support required), reducing read/write latency for small files. The risk is that it may increase the possibility of abnormal data loss in extreme cases.
	if !isNas2MountTarget(source) && !hasMountOption(mountOptions, "g_lease_Enable") {
		mountOptions = append(mountOptions, "g_lease_Enable=false")
	}

	var cacheConfig *efcCacheMountConfig
	if cacheRef := req.VolumeContext[efcCacheRefAttribute]; cacheRef != "" {
		if err := validateCacheManagedMountOptions(userMountOptions); err != nil {
			return nil, err
		}
		filesystemID, _ := parseVolumeHandle(req.VolumeId)
		resolved, err := ns.resolveEFCCache(ctx, cacheRef, filesystemID)
		if err != nil {
			return nil, err
		}
		cacheConfig = &resolved
	}

	authOptions, err := ns.prepareAuthMountOptions(req)
	if err != nil {
		return nil, err
	}
	mountOptions = append(mountOptions, authOptions...)
	if cacheConfig != nil {
		mountOptions = append(mountOptions, cacheMountOptions(*cacheConfig)...)
	}
	mountOptions = append(mountOptions, "efc,protocol=efc,fstype=cpfs")
	if cacheConfig != nil {
		bindTag, err := cacheBindTag(source, networkType, *cacheConfig, mountOptions)
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		mountOptions = append(mountOptions, "bindtag="+bindTag)
	}

	if path := req.VolumeContext[_path]; path != "" {
		source = fmt.Sprintf("%s:%s", source, path)
	}
	klog.InfoS("Mounting mount target", "targetPath", req.TargetPath, "source", source)

	err = ns.mounter.Mount(source, req.TargetPath, "alinas", mountOptions)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	utils.WriteMetricsInfo(metricsPathPrefix, req, "10", "efc", "cpfs", req.VolumeId)

	klog.InfoS("NodePublishVolume: succeeded to mount", "volumeId", req.VolumeId, "targetPath", req.TargetPath)
	return &csi.NodePublishVolumeResponse{}, nil
}

func (ns *nodeServer) NodeUnpublishVolume(ctx context.Context, req *csi.NodeUnpublishVolumeRequest) (
	*csi.NodeUnpublishVolumeResponse, error) {
	if !ns.locks.TryAcquire(req.VolumeId) {
		return nil, status.Errorf(codes.Aborted, "There is already an operation for %s", req.VolumeId)
	}
	defer ns.locks.Release(req.VolumeId)
	err := mount.CleanupMountPoint(req.TargetPath, &proxyUnmounter{Interface: ns.mounter, ctx: ctx}, false)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Cleanup mount point: %v", err)
	}
	klog.InfoS("NodeUnpublishVolume: succeeded to umount", "targetPath", req.TargetPath)
	return &csi.NodeUnpublishVolumeResponse{}, nil
}

// hasMountOption checks whether any option in the slice has the given key prefix (e.g. "g_lease_Enable").
func hasMountOption(options []string, key string) bool {
	prefix := key + "="
	return slices.ContainsFunc(options, func(opt string) bool {
		return opt == key || strings.HasPrefix(opt, prefix)
	})
}

// length of a BMCPFS V2 file system ID: region(2) + arch(2) + random(17)
const bmcpfsV2FSIDLength = 21

// isNas2MountTarget reports whether the mount target belongs to a nas2 (self-developed new
// architecture) file system, judged by the arch mark encoded in its file system ID.
//
// Supported mount target formats:
//
//	cpfs-<fsid>-<suffix>.<region>.cpfs.aliyuncs.com   (unified)
//	bmcpfs-<fsid>-<suffix>.<region>.cpfs.aliyuncs.com (BMCPFS original)
//	dcpfs-<fsid>-<suffix>.<region>.cpfs.aliyuncs.com  (dedicated CPFS)
//
// The arch mark is the 3rd and 4th character of the file system ID: 00 for GPFS, 01 for nas2.
// Only BMCPFS V2 file system IDs are 21 characters long, so the others (GPFS 19, NAS 10-16)
// never match here.
func isNas2MountTarget(mountTarget string) bool {
	host, _, _ := strings.Cut(mountTarget, ".")
	parts := strings.Split(host, "-")
	if len(parts) < 3 {
		return false
	}
	fsid := parts[1]
	if len(fsid) != bmcpfsV2FSIDLength {
		return false
	}
	return fsid[2:4] == "01"
}

// validateCredentialMountOptions rejects driver-managed credential file
// options in user-supplied mount flags. These options are generated from the
// mounted Secret by this driver; a user-supplied path would redirect the EFC
// credential source, so the publish fails loudly instead of proceeding.
func validateCredentialMountOptions(options []string) error {
	joined := strings.Join(options, ",")
	if strings.Contains(joined, optionKeyAKFile) || strings.Contains(joined, optionKeySTSFile) {
		return status.Errorf(codes.InvalidArgument,
			"mount options must not contain driver-managed credential options %q or %q; remove them from the PV/StorageClass mountOptions",
			optionKeyAKFile, optionKeySTSFile)
	}
	return nil
}

// prepareAuthMountOptions returns the driver-managed auth options for the
// publish: the access point option whenever an AP is configured, plus the
// credential file option for AK/STS modes, writing the credential file first.
func (ns *nodeServer) prepareAuthMountOptions(req *csi.NodePublishVolumeRequest) ([]string, error) {
	accessPointID := req.VolumeContext[_accessPointID]
	mode, err := detectAuthMode(req.Secrets)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid secret for RAM auth: %v", err)
	}
	if mode != authModeNone && accessPointID == "" {
		return nil, status.Errorf(codes.InvalidArgument, "RAM auth requires %q in volume attributes", _accessPointID)
	}

	var opts []string
	if accessPointID != "" {
		opts = append(opts, apOptionKey+"="+accessPointID)
	}
	if mode == authModeNone {
		return opts, nil
	}

	credsDir, err := credentialsDirForVolume(ns.credsRoot, req.VolumeId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	var opt string
	if mode == authModeAK {
		path, err := writeAKFile(credsDir, req.Secrets)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "write AK credentials: %v", err)
		}
		opt = optionKeyAKFile + "=" + path
	} else {
		path, _, err := writeSTSFile(credsDir, req.Secrets)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "write STS credentials: %v", err)
		}
		opt = optionKeySTSFile + "=" + path
	}
	opts = append(opts, opt)
	klog.V(2).InfoS("NodePublishVolume: prepared RAM auth credentials", "volumeId", req.VolumeId, "authMode", mode.String(), "accessPoint", accessPointID)
	return opts, nil
}

// refreshCredentialsOnRepublish handles the already-mounted NodePublishVolume
// path. The auth mode was fixed at the first publish and is recorded by which
// credential file exists; only STS-mode volumes are refreshed, so external
// Secret rotation propagates without touching the mount. Shape changes of the
// secret after mount are warned and ignored (a remount is required).
func (ns *nodeServer) refreshCredentialsOnRepublish(req *csi.NodePublishVolumeRequest) error {
	credsDir, err := credentialsDirForVolume(ns.credsRoot, req.VolumeId)
	if err != nil {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	stsExists := fileExists(filepath.Join(credsDir, stsFileName))
	akExists := fileExists(filepath.Join(credsDir, akFileName))

	mode, err := detectAuthMode(req.Secrets)
	if err != nil {
		if stsExists {
			// The rotation source is broken; surface it so kubelet retries and
			// operators see the event before the mounted credential expires.
			return status.Errorf(codes.InvalidArgument, "invalid secret on republish: %v", err)
		}
		klog.ErrorS(err, "NodePublishVolume: ignoring invalid secret on republish of a non-STS volume", "volumeId", req.VolumeId)
		return nil
	}

	switch {
	case stsExists:
		if mode != authModeSTS {
			klog.InfoS("NodePublishVolume: secret shape changed after mount, ignoring; recreate the pod to apply", "volumeId", req.VolumeId, "mountedMode", authModeSTS.String(), "secretMode", mode.String())
			return nil
		}
		_, changed, err := writeSTSFile(credsDir, req.Secrets)
		if err != nil {
			return status.Errorf(codes.Internal, "refresh STS credentials: %v", err)
		}
		if changed {
			klog.V(2).InfoS("NodePublishVolume: refreshed STS credentials", "volumeId", req.VolumeId)
		}
	case akExists:
		if mode != authModeAK {
			klog.InfoS("NodePublishVolume: secret shape changed after mount, ignoring; recreate the pod to apply", "volumeId", req.VolumeId, "mountedMode", authModeAK.String(), "secretMode", mode.String())
		}
		// AK does not support hot update.
	default:
		if mode != authModeNone {
			klog.InfoS("NodePublishVolume: secret appeared after an unauthenticated mount, ignoring; recreate the pod to apply", "volumeId", req.VolumeId, "secretMode", mode.String())
		}
	}
	return nil
}

// cleanupCredentials removes the per-volume EFC credential directory.
func (ns *nodeServer) cleanupCredentials(volumeID string) error {
	credsDir, err := credentialsDirForVolume(ns.credsRoot, volumeID)
	if err != nil {
		// Publish would never have created a directory for such an ID.
		klog.ErrorS(err, "NodeUnstageVolume: skip credentials cleanup", "volumeId", volumeID)
		return nil
	}
	return os.RemoveAll(credsDir)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
