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
	"fmt"
	"net/url"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cloud/metadata"
	cnfsv1beta1 "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cnfs/v1beta1"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/features"
	fpm "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/fuse_pod_manager"
	ossfpm "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/fuse_pod_manager/oss"
	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/klog/v2"
)

// VolumeAs determines the mounting target path in OSS.
// Values are lowercase because callers normalize input with strings.ToLower before comparison.
type VolumeAsType string

const (
	// VolumeAsDirect means mount on the `path` directly
	VolumeAsDirect VolumeAsType = "direct"
	// VolumeAsSharePath is same with `direct`, keep compatible with CNFS-NAS
	VolumeAsSharePath VolumeAsType = "sharepath"
	// VolumeAsSubpath means mount on the subpath of `path` which is automatically generated
	VolumeAsSubpath VolumeAsType = "subpath"
	// VolumeAsBucketSpace means use volumeId as BucketSpace name (for AgenticBucket mode)
	VolumeAsBucketSpace VolumeAsType = "bucketspace"
)

const (
	// AkID and AkSecret are the key names we have always supported.
	// For compatibility with standard naming conventions, we also support customers configuring `accessKeyID` and `accessKeySecret`
	AkID     = "akId"
	AkSecret = "akSecret"
)

// volumeAttribute / StorageClass parameter keys for AgenticBucket
const (
	volKeyAgenticBucket = "agenticBucket"
	volKeyBucketSpace   = "bucketSpace"
	volKeyPath          = "path"
)

// parseCredentialsFromSecret retrieves credentials from the `Secret` field in request.
// It supports two credential formats:
//  1. Legacy format: `akId` and `akSecret` (case-sensitive, no trimming for key names)
//  2. Standard format: `AccessKeyId`, `AccessKeySecret`, `SecurityToken`, `Expiration` (case-insensitive)
//
// Priority and return logic:
//  1. Legacy keys (`akId` and `akSecret`):
//     - If both are set: returns AccessKey with legacy values, TokenSecret is empty (fixed credentials)
//     - If only one is set: returns empty AccessKey and empty TokenSecret (invalid, caller should handle)
//     - If both are empty: continues to check standard keys
//  2. Standard keys (searched in case-insensitive manner for SecretRef compatibility):
//     - If AccessKeyId or AccessKeySecret is missing: returns empty AccessKey and empty TokenSecret
//     - If SecurityToken is empty: returns AccessKey with standard values, TokenSecret is empty (fixed credentials)
//     - If SecurityToken is set: returns empty AccessKey, TokenSecret with all values (STS token credentials)
//
// Returns:
//   - AccessKey: Contains AkID and AkSecret for fixed credentials (either legacy or standard format)
//   - TokenSecret: Contains AccessKeyId, AccessKeySecret, SecurityToken, and Expiration for STS token credentials
//     Note: Only one of AccessKey or TokenSecret will be non-empty, never both
func parseCredentialsFromSecret(secrets map[string]string) (ossfpm.AccessKey, ossfpm.TokenSecret) {
	var nilAk = ossfpm.AccessKey{}
	var nilToken = ossfpm.TokenSecret{}
	// Maintain backward compatibility: legacy keys are case-sensitive and not trimmed
	akID := strings.TrimSpace(secrets[AkID])
	akSecret := strings.TrimSpace(secrets[AkSecret])
	if akID != "" && akSecret != "" {
		return ossfpm.AccessKey{
			AkID:     akID,
			AkSecret: akSecret,
		}, nilToken
	}
	// If either legacy key is set, return immediately without checking standard keys
	if akID != "" || akSecret != "" {
		return nilAk, nilToken
	}

	var token, expiration string
	// For SecretRef compatibility, search for standard keys in case-insensitive manner
	for k, v := range secrets {
		key := strings.TrimSpace(strings.ToLower(k))
		value := strings.TrimSpace(v)
		if value == "" {
			continue
		}
		// Can be either fixed credentials or rotating STS token
		switch key {
		case strings.ToLower(mounterutils.KeyAccessKeyId):
			akID = value
		case strings.ToLower(mounterutils.KeyAccessKeySecret):
			akSecret = value
		case strings.ToLower(mounterutils.KeySecurityToken):
			token = value
		case strings.ToLower(mounterutils.KeyExpiration):
			expiration = value
		}
	}
	// if akID or akSecret is empty, return nil
	if akID == "" || akSecret == "" {
		return nilAk, nilToken
	}
	// if token is empty, see as fixed credentials
	if token == "" {
		return ossfpm.AccessKey{
			AkID:     akID,
			AkSecret: akSecret,
		}, nilToken
	}
	// else, see as STS.Token
	return nilAk, ossfpm.TokenSecret{
		AccessKeyId:     akID,
		AccessKeySecret: akSecret,
		Expiration:      expiration, // optional
		SecurityToken:   token,
	}
}

// get Options for CreateVolume and PublishVolume
// volOptions: CreateVolumeRequest.GetParameters, PublishVolumeRequest.GetVolumeContext
// secrets: CreateVolumeRequest / PublishVolumeRequest.GetSecrets
// volCaps: CreateVolumeRequest.GetVolumeCapabilities, []{PublishVolumeRequest.GetVolumeCapability}
// readOnly: PublishVolumeRequest.GetReadonly
// region: for signature v4
// reqName: for subpath generating, CreateVolumeRequest.GetName
// onNode: run on nodeserver mode
// nodeKernelSupportsRecovery: only consulted when onNode is true. When false on a
// node that does not satisfy the FUSE recovery kernel/OS prerequisites, the
// computed opts.Recovery is forcibly downgraded to false. The flag is ignored
// in controller mode (onNode=false) because controllers don't run mounts and
// per-node capability is not their concern.
func parseOptions(ctx context.Context, cnfsGetter cnfsv1beta1.CNFSGetter, volOptions, secrets map[string]string, volCaps []*csi.VolumeCapability,
	reqName string, onNode bool, nodeKernelSupportsRecovery bool, m metadata.MetadataProvider) (*ossfpm.Options, error) {
	if volOptions == nil {
		volOptions = map[string]string{}
	}
	if secrets == nil {
		secrets = map[string]string{}
	}

	// credentials
	accessKey, tokenSecret := parseCredentialsFromSecret(secrets)
	parsedPath, _ := parseVolumeAsOptions(volOptions, reqName)
	opts := &ossfpm.Options{
		UseSharedPath: true,
		Path:          parsedPath,
		AccessKey:     accessKey,
		TokenSecret:   tokenSecret,
	}

	var runtimeClassValue, directAssignedValue string
	for k, v := range volOptions {
		key := strings.TrimSpace(strings.ToLower(k))
		value := strings.TrimSpace(v)
		if value == "" {
			continue
		}
		switch key {
		case "bucket":
			opts.Bucket = value
		case "agenticbucket":
			opts.AgenticBucket = value
		case "bucketspace":
			opts.BucketSpace = value
		case "bucketspaceprefix":
			opts.BucketSpacePrefix = value
		case "url":
			opts.URL = value
		case "otheropts":
			opts.OtherOpts = value
		case "secretref":
			opts.SecretRef = value
		case "usesharedpath":
			if res, err := strconv.ParseBool(value); err == nil {
				opts.UseSharedPath = res
			} else {
				klog.Warning(WrapOssError(ParamError, "the value(%q) of %q is invalid", v, k).Error())
			}
		case "authtype":
			opts.AuthType = strings.ToLower(value)
		case "rolename", "ramrole":
			opts.RoleName = value
		case "rolearn":
			opts.RoleArn = value
		case "oidcproviderarn":
			opts.OidcProviderArn = value
		case "serviceaccountname":
			opts.ServiceAccountName = value
		case "secretproviderclass":
			opts.SecretProviderClass = value
		case "fusetype":
			opts.FuseType = strings.ToLower(value)
		case "metricstop":
			opts.MetricsTop = strings.ToLower(value)
		case "containernetworkfilesystem":
			opts.CNFSName = value
		case optDirectAssigned:
			directAssignedValue = value
		case "encrypted":
			opts.Encrypted = strings.ToLower(value)
		case "kmskeyid":
			opts.KmsKeyId = value
		case "assumerolearn":
			opts.AssumeRoleArn = value
		case "externalid":
			opts.ExternalId = value
		case "sandboxid":
			opts.SandboxId = value
		case "sandboxcredprovidername", "credentialprovidername":
			if opts.SandboxCredProviderName != "" && opts.SandboxCredProviderName != value {
				klog.Warning(WrapOssError(ParamError, "multiple credential provider names are not allowed, use the first one").Error())
			}
			opts.SandboxCredProviderName = value
		case "region":
			opts.Region = value
		case "rrsaendpoint":
			opts.RRSAEndpoint = value
		case "rrsacasecret":
			opts.RRSACaSecret = value
		case "rrsaaudience":
			opts.RRSAAudience = value
		case "sigversion":
			switch ossfpm.SigVersion(value) {
			case ossfpm.SigV1, ossfpm.SigV4:
				opts.SigVersion = ossfpm.SigVersion(value)
			default:
				klog.Warning(WrapOssError(ParamError, "the value(%q) of %q is invalid, only support v1 and v4", v, k).Error())
			}
		case "dnspolicy":
			switch strings.ToLower(value) {
			case strings.ToLower(string(corev1.DNSClusterFirst)),
				strings.ToLower(string(corev1.DNSClusterFirstWithHostNet)),
				strings.ToLower(string(corev1.DNSDefault)):
				opts.DnsPolicy = corev1.DNSPolicy(value)
			default:
				klog.Warning(WrapOssError(ParamError, "the value(%q) of %q is invalid, only support %v, %v, %v",
					v, k, corev1.DNSClusterFirst, corev1.DNSClusterFirstWithHostNet, corev1.DNSDefault).Error())
			}
		case "overlay":
			if v, err := strconv.ParseBool(value); err != nil {
				klog.Warning(WrapOssError(ParamError, "the value(%q) of %q is invalid, expect a boolean", value, k).Error())
			} else {
				opts.Overlay = v
			}
		case "runtimeclass":
			runtimeClassValue = value
		case "recovery":
			if res, err := strconv.ParseBool(value); err == nil {
				opts.Recovery = res
			} else {
				klog.Warning(WrapOssError(ParamError, "the value(%q) of %q is invalid", v, k).Error())
			}
		// deprecated:
		case strings.ToLower(AkID):
			opts.AkID = value
		case strings.ToLower(AkSecret):
			opts.AkSecret = value
		}
	}

	opts.DirectAssigned = parseDirectAssigned(runtimeClassValue, directAssignedValue)

	for _, c := range volCaps {
		opts.ReadOnly = mounterutils.ReadOnlyRequested(opts.ReadOnly, c.AccessMode.GetMode())
		// set fuseType by fsType
		if opts.FuseType == "" && c.GetMount() != nil && c.GetMount().FsType != "" {
			opts.FuseType = c.GetMount().FsType
		}
	}

	// Normalize fuseType to a canonical registered name.
	//   ""/"ossfs"/"ossfs1" → ossfs   (ossfs1 is an alias for ossfs)
	//   "ossfs2"            → ossfs2
	//   "fuse"              → ossfs   (compat: microVM / inline-ephemeral volumes
	//                          historically set VolumeCapability.fsType to "fuse")
	// Anything else is rejected early so that a nil fusePodManager can never
	// reach makeAuthConfig and panic the whole CSI process.
	switch opts.FuseType {
	case "", mounterutils.OssFsType, "ossfs1":
		opts.FuseType = mounterutils.OssFsType
	case mounterutils.OssFs2Type:
	case "fuse":
		klog.Warningf("fuseType %q is deprecated, treating as %q", opts.FuseType, mounterutils.OssFsType)
		opts.FuseType = mounterutils.OssFsType
	default:
		return nil, fmt.Errorf("unsupported fuseType %q, expected one of %v", opts.FuseType, ossfpm.GetAllRegisteredFuseTypes())
	}

	// Feature gate override: enable recovery and fd-passing.
	// Capability validation is deferred to checkOssOptions.
	switch opts.FuseType {
	case mounterutils.OssFsType:
		// do nothing
	case mounterutils.OssFs2Type:
		if features.FunctionalMutableFeatureGate.Enabled(features.EnableOssfs2Recovery) {
			opts.Recovery = true
		}
		if opts.Recovery || features.FunctionalMutableFeatureGate.Enabled(features.EnableFUSEFdPassing) {
			opts.FdPassing = true
		}
	}

	// Node-local recovery capability fallback.
	//
	// Recovery has hard kernel/OS prerequisites that vary per node (see
	// utilsos.CheckKernelForRecovery). Once volumeAttributes and the feature
	// gate have decided opts.Recovery=true above, we still have to honor the
	// reality of the specific node we're running on: if this node's kernel does
	// not meet the prerequisites, recovery cannot work and must be downgraded
	// to false here, with a warning so operators can correlate.
	//
	// Why we don't reject this in checkOssOptions with a hard error: kernel
	// support is a node-local capability, not a configuration error. Failing
	// hard would block ossfs2 entirely on older nodes where it would otherwise
	// work fine in non-recovery mode. The intentional design is to fall back
	// silently-but-loudly (warning log) and let the mount succeed without
	// recovery. Validation in checkOssOptions only catches misconfigurations
	// (e.g. recovery requested on ossfs1) — not per-node kernel mismatches.
	//
	// FdPassing is intentionally NOT downgraded: it has no kernel/OS
	// prerequisite tied to CheckKernelForRecovery. Only opts.Recovery is
	// affected.
	if onNode && opts.Recovery && !nodeKernelSupportsRecovery {
		klog.Warningf("FUSE recovery requested for volume (fuseType=%s) but node kernel does not support it; falling back to non-recovery mode", opts.FuseType)
		opts.Recovery = false
		opts.RecoveryDegraded = true
	}

	// Resolve CNFS fallback before URL normalization:
	// 1) Keep StorageClass/request values as the source of truth.
	// 2) Fill only missing bucket/url from CNFS defaults.
	// Then normalize protocol/network based on the final endpoint.
	// This must happen before the onNode early-return branch, otherwise
	// controller-side flows may skip URL normalization unexpectedly.
	if err := setCNFSOptions(ctx, cnfsGetter, opts, m); err != nil {
		return nil, err
	}
	opts.URL = normalizeOSSURL(opts.URL, m)

	if !onNode || features.FunctionalMutableFeatureGate.Enabled(features.RundCSIProtocol3) {
		return opts, nil
	}
	// get auth config from ENV / metadata service
	switch opts.AuthType {
	case "":
		// try to get ak/sk from env
		if opts.SecretRef == "" &&
			(opts.AkID == "" && opts.AkSecret == "") &&
			(opts.AccessKeyId == "" && opts.AccessKeySecret == "" && opts.SecurityToken == "") {
			ac := utils.GetEnvAK()
			opts.AkID = ac.AccessKeyID
			opts.AkSecret = ac.AccessKeySecret
		}

	case ossfpm.AuthTypeSTS:
		// try to get default ECS worker role from metadata server
		if opts.RoleName == "" {
			workerRole, err := m.Get(metadata.RAMRoleName)
			if err != nil {
				klog.ErrorS(err, "get worker role name failed")
			} else {
				// Note: ossfs 1.0 supports 2 ram_role formats:
				// 1. utils.MetadataURL + utils.WorkerRoleResource + workerRole
				// 	Issues:
				//	* Incompatible with s3fs.
				// 	* Cannot support imdsv2 mode of ECS metadata server.
				// 2. workerRole
				//	Issues:
				// 	* Incompatible with older version (<=1.86) ossfs, which won't be used by containerized mounter.
				opts.RoleName = workerRole
			}
		}
	}

	return opts, nil
}

// parseVolumeAsOptions parses volumeAs-related options from volOptions.
// It handles:
// - path: base OSS path (default "/")
// - volumeAs=subpath: append reqName to base path (for CreateVolume)
// - volumeAs=bucketspace: use reqName as BucketSpace name (for CreateVolume)
//
// Returns (parsedPath, parsedBucketSpace).
// parsedBucketSpace is non-empty only when volumeAs=bucketspace.
func parseVolumeAsOptions(volOptions map[string]string, reqName string) (string, string) {
	parsedPath := "/"
	var parsedBucketSpace string
	var volumeAsSubpath, volumeAsBucketSpace bool
	for k, v := range volOptions {
		key := strings.TrimSpace(strings.ToLower(k))
		value := strings.TrimSpace(v)
		if value == "" {
			continue
		}
		switch key {
		case "path":
			parsedPath = value
		case "volumeas":
			switch VolumeAsType(value) {
			case VolumeAsDirect, VolumeAsSharePath:
				// do nothing
			case VolumeAsSubpath:
				volumeAsSubpath = true
			case VolumeAsBucketSpace:
				volumeAsBucketSpace = true
			default:
				klog.Warning(WrapOssError(ParamError, "the value(%q) of %q is invalid, only support direct, subpath, and bucketspace", v, k).Error())
			}
		}
	}
	if volumeAsSubpath {
		parsedPath = path.Join(parsedPath, reqName)
	}
	if volumeAsBucketSpace {
		parsedBucketSpace = reqName
	}
	return parsedPath, parsedBucketSpace
}

// buildVolumeContext processes StorageClass parameters for CreateVolume:
//   - resolves path and volumeAs (subpath / bucketspace)
//   - validates agenticBucket / bucketSpace field consistency
func buildVolumeContext(params map[string]string, reqName string) (map[string]string, error) {
	parsedPath, parsedBucketSpace := parseVolumeAsOptions(params, reqName)

	// TODO: volumeAs=bucketspace is not yet supported because the CSI external-provisioner
	// generates volumeId in UUID format (e.g. pvc-xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx)
	// which exceeds the BucketSpace naming length limit (63 chars) when used as a prefix.
	// Remove this block once OSS relaxes the naming length constraint, and implement
	// the prefix-to-full-name resolution here (requires accountId + region).
	if parsedBucketSpace != "" {
		return nil, fmt.Errorf("volumeAs=bucketspace is not yet supported for dynamic provisioning (BucketSpace naming length constraint)")
	}

	// Validate sharepath/subpath mode with agenticBucket
	if params[volKeyAgenticBucket] != "" && params[volKeyBucketSpace] == "" {
		return nil, fmt.Errorf("%s is required when %s is specified in StorageClass parameters", volKeyBucketSpace, volKeyAgenticBucket)
	}

	volumeContext := make(map[string]string, len(params)+2)
	for k, v := range params {
		volumeContext[k] = v
	}
	volumeContext[volKeyPath] = parsedPath
	return volumeContext, nil
}

func setCNFSOptions(ctx context.Context, cnfsGetter cnfsv1beta1.CNFSGetter, opts *ossfpm.Options, m metadata.MetadataProvider) error {
	if opts.CNFSName == "" || cnfsGetter == nil {
		return nil
	}
	cnfs, err := cnfsGetter.GetCNFS(ctx, opts.CNFSName)
	if err != nil {
		return err
	}
	if opts.Bucket == "" {
		opts.Bucket = cnfs.Status.FsAttributes.BucketName
	} else if cnfs.Status.FsAttributes.BucketName != "" && opts.Bucket != cnfs.Status.FsAttributes.BucketName {
		return fmt.Errorf("bucket conflict for CNFS %s: storageClass bucket %q != cnfs bucket %q", opts.CNFSName, opts.Bucket, cnfs.Status.FsAttributes.BucketName)
	}
	cnfsURLValid := cnfs.Status.FsAttributes.EndPoint != nil && cnfs.Status.FsAttributes.EndPoint.Internal != ""
	if opts.URL == "" {
		if !cnfsURLValid {
			return fmt.Errorf("missing endpoint in status of CNFS %s", opts.CNFSName)
		}
		// Keep backward compatibility: use CNFS INTERNAL endpoint when StorageClass
		// does not provide a custom endpoint.
		opts.URL = cnfs.Status.FsAttributes.EndPoint.Internal
	} else if cnfsURLValid && opts.URL != cnfs.Status.FsAttributes.EndPoint.Internal {
		// If both are set but conflict, keep the StorageClass endpoint.
		// CNFS endpoint is a default endpoint, while users may configure
		// accelerator or PrivateLink endpoints in StorageClass.
		klog.Infof("CNFS endpoint overridden by StorageClass endpoint: cnfs=%q, storageClass=%q", cnfs.Status.FsAttributes.EndPoint.Internal, opts.URL)
	}
	return nil
}

func normalizeOSSURL(originURL string, m metadata.MetadataProvider) string {
	url := originURL
	region, _ := m.Get(metadata.RegionID)
	if region != "" && utils.GetNetworkType() == "vpc" {
		url, _ = setNetworkType(url, region)
	}
	url, _ = setTransmissionProtocol(url)
	if url != originURL {
		klog.Infof("Changed oss URL from %s to %s", originURL, url)
	}
	return url
}

// parseOtherOpts extracts mount options from parameters.otherOpts string.
// example: "-o max_stat_cache_size=0 -o allow_other -ogid=1000,uid=1000" => {"max_stat_cache_size=0", "allow_other", "uid=1000", "gid=1000"}
func parseOtherOpts(otherOpts string) (mountOptions []string, err error) {
	elements := strings.Fields(otherOpts)
	accepting := false
	for _, ele := range elements {
		if accepting {
			eles := strings.Split(ele, ",")
			mountOptions = append(mountOptions, eles...)
			accepting = false
		} else {
			if ele == "-o" {
				accepting = true
			} else if after, ok := strings.CutPrefix(ele, "-o"); ok {
				eles := strings.Split(after, ",")
				mountOptions = append(mountOptions, eles...)
			} else {
				// missing -o
				return nil, status.Errorf(codes.InvalidArgument, "invalid otherOpts: %q", otherOpts)
			}
		}
	}
	return mountOptions, nil
}

func setNetworkType(originURL, regionID string) (URL string, modified bool) {
	URL = originURL
	if utils.IsPrivateCloud() {
		return
	}
	var protocol string
	if strings.HasPrefix(originURL, "https://") {
		protocol = "https://"
	} else if strings.HasPrefix(originURL, "http://") {
		protocol = "http://"
	}
	endpoint := strings.TrimPrefix(originURL, protocol)

	switch endpoint {
	case fmt.Sprintf("oss-%s.aliyuncs.com", regionID):
		endpoint = fmt.Sprintf("oss-%s-internal.aliyuncs.com", regionID)
	case fmt.Sprintf("%s.oss-data-acc.aliyuncs.com", regionID):
		endpoint = fmt.Sprintf("%s-internal.oss-data-acc.aliyuncs.com", regionID)
	default:
		return
	}
	URL = protocol + endpoint
	modified = true
	return
}

func setTransmissionProtocol(originURL string) (URL string, modified bool) {
	URL = originURL
	// for PrivateCloud, use the default protocol (http) of ossfs if not set.
	if utils.IsPrivateCloud() || strings.HasPrefix(URL, "http://") || strings.HasPrefix(URL, "https://") {
		return
	}
	if strings.HasSuffix(strings.TrimRight(URL, "/"), "-internal.aliyuncs.com") {
		return "http://" + URL, true
	}
	return "https://" + URL, true
}

// validateEndpoint will try to validate endpoint：
//
//	ban the bucket domain name like: bucket.oss-cn-beijing.aliyuncs.com
func validateEndpoint(originURL, bucket string) error {
	if utils.IsPrivateCloud() {
		return nil
	}
	if len(strings.Split(originURL, ".")) < 4 {
		return nil
	}
	woProtocol := strings.TrimPrefix(strings.TrimPrefix(originURL, "http://"), "https://")
	if strings.HasPrefix(woProtocol, bucket+".") {
		return fmt.Errorf("%s is a bucket domain name, please use endpoint instead", originURL)
	}
	return nil
}

const (
	csiDefaultFsType = "csi.storage.k8s.io/fstype"
	fuseType         = "fuseType"
)

// setFsType assigns the value of fuseType to csiDefaultFsType.
func setFsType(vc map[string]string) {
	if vc == nil {
		return
	}
	_, ok1 := vc[csiDefaultFsType]
	_, ok2 := vc[fuseType]
	if ok2 && !ok1 {
		vc[csiDefaultFsType] = vc[fuseType]
	}
}

// resolveAgenticBucketOptions validates and resolves AgenticBucket/BucketSpace options.
// It must be called after parseOptions and before using opts.MountBucket().
func resolveAgenticBucketOptions(opts *ossfpm.Options, m metadata.MetadataProvider) error {
	if err := validateAgenticBucketOptions(opts); err != nil {
		return err
	}
	if opts.BucketSpacePrefix != "" {
		resolved, err := resolveBucketSpacePrefix(opts, m)
		if err != nil {
			return err
		}
		opts.BucketSpace = resolved
	}
	return nil
}

// validateAgenticBucketOptions validates the mutual exclusion and required-field
// rules for AgenticBucket/BucketSpace vs Bucket.
func validateAgenticBucketOptions(opts *ossfpm.Options) error {
	if (opts.AgenticBucket != "" || opts.BucketSpace != "" || opts.BucketSpacePrefix != "") && opts.Bucket != "" {
		return WrapOssError(ParamError, "agenticBucket/bucketSpace/bucketSpacePrefix and bucket are mutually exclusive")
	}
	if opts.BucketSpace != "" && opts.BucketSpacePrefix != "" {
		return WrapOssError(ParamError, "bucketSpace and bucketSpacePrefix are mutually exclusive")
	}
	if opts.AgenticBucket != "" && opts.BucketSpace == "" && opts.BucketSpacePrefix == "" {
		return WrapOssError(ParamError, "bucketSpace or bucketSpacePrefix is required when agenticBucket is specified")
	}
	if (opts.BucketSpace != "" || opts.BucketSpacePrefix != "") && opts.AgenticBucket == "" {
		return WrapOssError(ParamError, "agenticBucket is required when bucketSpace or bucketSpacePrefix is specified")
	}
	return nil
}

// resolveBucketSpacePrefix resolves a BucketSpace prefix into the full BucketSpace name
// by appending accountId, region, and the -bs-apsr suffix.
// Format: {prefix}-{accountId}-{region}-bs-apsr
func resolveBucketSpacePrefix(opts *ossfpm.Options, m metadata.MetadataProvider) (string, error) {
	accountId, err := m.Get(metadata.AccountID)
	if err != nil || accountId == "" {
		return "", WrapOssError(ParamError, "cannot resolve bucketSpacePrefix: accountId unavailable (set ALIBABA_CLOUD_ACCOUNT_ID env or ensure IMDS/ack-cluster-profile is accessible)")
	}

	region := ossfpm.ResolveRegion(opts, m)
	if region == "" {
		return "", WrapOssError(ParamError, "cannot resolve bucketSpacePrefix: region unavailable (set region in volumeAttributes or REGION_ID env)")
	}

	fullName := fmt.Sprintf("%s-%s-%s-bs-apsr", opts.BucketSpacePrefix, accountId, region)
	klog.V(2).Infof("Resolved bucketSpacePrefix %q to full BucketSpace name %q", opts.BucketSpacePrefix, fullName)
	return fullName, nil
}

// Check oss options
func checkOssOptions(opt *ossfpm.Options, fpm *ossfpm.OSSFusePodManager) error {
	if opt.AuthType == ossfpm.AuthTypeRRSA && opt.RRSAEndpoint != "" {
		if opt.ExternalId != "" && opt.AssumeRoleArn == "" {
			return WrapOssError(ParamError, "externalId requires assumeRoleArn")
		}
		endpoint, err := url.Parse(opt.RRSAEndpoint)
		if err != nil || endpoint.Scheme != "https" || endpoint.Hostname() == "" {
			return WrapOssError(ParamError, "rrsaEndpoint must be an HTTPS URL with a host")
		}
	}

	// common: either Bucket or BucketSpace must be set
	if opt.URL == "" || opt.MountBucket() == "" {
		return WrapOssError(ParamError, "Url/Bucket empty")
	}

	err := validateEndpoint(opt.URL, opt.MountBucket())
	if err != nil {
		return WrapOssError(UrlError, "url is invalid, %v", err)
	}

	// TODO: Refactor per-client capability checks (encryption, fd-passing, recovery, etc.)
	// into a declarative capability registry instead of growing if-else chains.
	switch opt.FuseType {
	case mounterutils.OssFsType:
		if !strings.HasPrefix(opt.Path, "/") {
			return WrapOssError(PathError, "start with %s, should start with /", opt.Path)
		}
		if opt.Encrypted != "" && opt.Encrypted != ossfpm.EncryptedTypeKms && opt.Encrypted != ossfpm.EncryptedTypeAes256 {
			return WrapOssError(EncryptError, "invalid SSE encrypted type")
		}
		if opt.FdPassing {
			return WrapOssError(ParamError, "ossfs does not support fd-passing")
		}
		if opt.Recovery {
			return WrapOssError(ParamError, "ossfs does not support recovery")
		}

	case mounterutils.OssFs2Type:
		if opt.Encrypted != "" {
			return WrapOssError(EncryptError, "ossfs2 does not support encryption")
		}
	}

	return nil
}

func makeAuthConfig(opt *ossfpm.Options, fpm *ossfpm.OSSFusePodManager, m metadata.MetadataProvider, onNode bool) (*fpm.AuthConfig, error) {
	err := fpm.PrecheckAuthConfig(opt, onNode)
	if err != nil {
		return nil, WrapOssError(AuthError, "%s: %v", opt.FuseType, err)
	}
	authCfg, err := fpm.MakeAuthConfig(opt, m)
	if err != nil {
		return nil, WrapOssError(AuthError, "%s: %v", opt.FuseType, err)
	}
	if opt.AuthType == ossfpm.AuthTypeRRSA && opt.RRSAEndpoint != "" && opt.AssumeRoleArn != "" {
		authCfg.DelegatedAssumeRoleARN = opt.AssumeRoleArn
		authCfg.DelegatedExternalID = opt.ExternalId
	}
	return authCfg, nil
}
func makePodTemplateConfig(opt *ossfpm.Options) *fpm.PodTemplateConfig {
	return &fpm.PodTemplateConfig{
		DnsPolicy: opt.DnsPolicy,
	}
}

// filterOssfs2ReservedOptions validates user-supplied options before merging.
// CSI supplies the mount target and credentials. User-supplied config files
// could override those settings after this check.
func filterOssfs2ReservedOptions(options []string, opt *ossfpm.Options) ([]string, error) {
	var filtered []string
	for _, option := range options {
		key, value, hasValue := strings.Cut(option, "=")
		key = strings.TrimSpace(key)
		var expected string
		switch key {
		case "oss_bucket":
			expected = opt.MountBucket()
		case "oss_bucket_prefix":
			expected = opt.Path
		case "oss_access_key_id", "oss_access_key_secret":
			return nil, fmt.Errorf("option %q is reserved; configure OSS credentials through a Kubernetes Secret", key)
		case "conf", "flagfile":
			return nil, fmt.Errorf("option %q is reserved; configure mount options directly instead of loading a file", key)
		default:
			filtered = append(filtered, option)
			continue
		}
		if !hasValue || value != expected {
			return nil, fmt.Errorf("option %q conflicts with the resolved OSS volume target", key)
		}
	}
	return filtered, nil
}

func parseAndValidateMountInputs(opt *ossfpm.Options, volumeCapability *csi.VolumeCapability) ([]string, []string, error) {
	otherOpts, err := parseOtherOpts(opt.OtherOpts)
	if err != nil {
		return nil, nil, err
	}
	mountFlags := volumeCapability.GetMount().GetMountFlags()
	if opt.FuseType != mounterutils.OssFs2Type {
		return otherOpts, mountFlags, nil
	}

	otherOpts, err = filterOssfs2ReservedOptions(otherOpts, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("volumeAttributes.otherOpts: %w", err)
	}
	mountFlags, err = filterOssfs2ReservedOptions(mountFlags, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("PV spec.mountOptions: %w", err)
	}
	return otherOpts, mountFlags, nil
}

func makeMountOptionsAndFlags(opt *ossfpm.Options, manager *ossfpm.OSSFusePodManager, m metadata.MetadataProvider, volumeCapability *csi.VolumeCapability, fdPassing bool, defaults *fpm.MountOptionDefaults) (
	mountOptions []string, mountFlags []string, err error) {

	mountOptions, mountFlags, err = parseAndValidateMountInputs(opt, volumeCapability)
	if err != nil {
		return nil, nil, err
	}

	switch {
	case opt.FuseType == mounterutils.OssFsType:
		// Append PV flags after otherOpts, before merging generated options below.
		mountOptions = append(mountOptions, mountFlags...)
	case opt.FuseType == mounterutils.OssFs2Type && fdPassing && len(mountFlags) > 0:
		// The proxy uses these flags for the CSI-side kernel mount.
		klog.Warning("NodePublishVolume: with fd-passing, ossfs2 uses PV mountOptions " +
			"for the kernel mount only. Configure ossfs2 daemon options via volumeAttributes.otherOpts instead.")
	case opt.FuseType == mounterutils.OssFs2Type && !fdPassing:
		// Without fd-passing, ossfs2 consumes PV mount options itself. PV
		// options override otherOpts, and defaults fill the remaining keys.
		// Bare rw requests the default mode, and libfuse already mounts
		// with nodev and nosuid. These are not ossfs2 daemon flags.
		mountFlags = slices.DeleteFunc(mountFlags, func(flag string) bool {
			switch strings.TrimSpace(flag) {
			case "rw", "nodev", "nosuid":
				return true
			default:
				return false
			}
		})
		options := mounterutils.MergeMountOptions(nil, mountFlags)
		mountOptions = mounterutils.MergeMountOptions(options, mountOptions)
		mountFlags = nil
	}

	ops, err := manager.MakeMountOptions(opt, m)
	if err != nil {
		return nil, nil, err
	}
	mountOptions = mounterutils.MergeMountOptions(mountOptions, ops)
	mountOptions = manager.AddDefaultMountOptions(mountOptions, defaults)
	if opt.FuseType == mounterutils.OssFs2Type && !fdPassing {
		// Drop duplicate keys after environment defaults have been appended.
		mountOptions = mounterutils.MergeMountOptions(nil, mountOptions)
		if opt.ReadOnly {
			// gflags uses the last setting, including when a boolean flag
			// appears earlier in its negated form.
			mountOptions = append(mountOptions, "ro=true")
		}
	}
	return
}

// parseDirectAssigned parses the DirectAssigned value from volOptions with the following priority:
// 1. If both optDirectAssigned and "runtimeclass" are not set, use DEFAULT_RUNTIME_CLASS from env
// 2. If "runtimeclass" is set, use getDirectAssignedValue to get DirectAssigned (can override 1)
// 3. If optDirectAssigned is set, directly override 1 and 2; but if error, fallback to 1 or 2
func parseDirectAssigned(runtimeClassValue, directAssignedValue string) bool {
	// Priority 1 & 2: default from env, or from runtimeclass if set
	result := getDirectAssignedValue(runtimeClassValue)

	// Priority 3: if optDirectAssigned is set, try to parse and override (if error, keep previous value)
	if directAssignedValue != "" {
		if res, err := strconv.ParseBool(directAssignedValue); err == nil {
			result = res
		} else {
			klog.Warning(WrapOssError(ParamError, "the value(%q) of %q is invalid, fallback to previous value", directAssignedValue, optDirectAssigned).Error())
		}
	}

	return result
}

// RuntimeType represents the container runtime type
type RuntimeType string

const (
	RuntimeTypeCOCO    RuntimeType = "coco"
	RuntimeTypeRunD    RuntimeType = "rund"
	RuntimeTypeRunC    RuntimeType = "runc"
	RuntimeTypeMicroVM RuntimeType = "eci"
	RuntimeTypeUnknown RuntimeType = "unknown"
)

// effectiveReadOnly returns whether the ossfs daemon should launch read-only.
// RunC ignores per-pod readOnly (shared attachPath would be poisoned for
// other pods; kubelet/CRI enforces per-pod ro at the container bind instead).
func effectiveReadOnly(accessModeRO, podReadOnly bool, runtimeType RuntimeType) bool {
	if runtimeType == RuntimeTypeRunC {
		return accessModeRO
	}
	return accessModeRO || podReadOnly
}

// runtimeTypeResult represents the result of runtime type determination
type runtimeTypeResult struct {
	runtimeType RuntimeType
	err         error
}

// runtimeTypeLookupTable is a lookup table for all 8 possible combinations of
// (directAssigned, hasSocketPath, skipGlobalMount).
// Index calculation: index = (directAssigned ? 4 : 0) + (hasSocketPath ? 2 : 0) + (skipGlobalMount ? 1 : 0)å
var runtimeTypeLookupTable = [8]runtimeTypeResult{
	// Index 0: directAssigned=false, hasSocketPath=false, skipGlobalMount=false -> error (should not occur)
	{
		runtimeType: RuntimeTypeUnknown,
		err:         fmt.Errorf("socket path is empty in non csi-agent mode (should not occur)"),
	},
	// Index 1: directAssigned=false, hasSocketPath=false, skipGlobalMount=true -> MicroVM
	{
		runtimeType: RuntimeTypeMicroVM,
		err:         nil,
	},
	// Index 2: directAssigned=false, hasSocketPath=true, skipGlobalMount=false -> RunC
	{
		runtimeType: RuntimeTypeRunC,
		err:         nil,
	},
	// Index 3: directAssigned=false, hasSocketPath=true, skipGlobalMount=true -> RunD (pure rund cluster, no need to specify directAssigned)
	{
		runtimeType: RuntimeTypeRunD,
		err:         nil,
	},
	// Index 4: directAssigned=true, hasSocketPath=false, skipGlobalMount=false -> COCO
	{
		runtimeType: RuntimeTypeCOCO,
		err:         nil,
	},
	// Index 5: directAssigned=true, hasSocketPath=false, skipGlobalMount=true -> MicroVM (directAssigned not effective)
	{
		runtimeType: RuntimeTypeMicroVM,
		err:         nil,
	},
	// Index 6: directAssigned=true, hasSocketPath=true, skipGlobalMount=false -> error (should not occur, controller ensures empty socketPath for COCO)
	{
		runtimeType: RuntimeTypeUnknown,
		err:         fmt.Errorf("rund cannot be used in non csi-agent mode (should not occur)"),
	},
	// Index 7: directAssigned=true, hasSocketPath=true, skipGlobalMount=true -> RunD
	{
		runtimeType: RuntimeTypeRunD,
		err:         nil,
	},
}

// DetermineRuntimeType determines the container runtime type based on directAssigned, socketPath, and skipGlobalMount.
//
// This function uses a table-driven approach with a 3-bit index calculated from the three boolean parameters.
// The lookup table contains all 8 possible combinations, providing O(1) lookup performance.
//
// Returns:
//   - RuntimeType: the determined runtime type
//   - error: if the combination is invalid (should not occur scenarios)
func DetermineRuntimeType(directAssigned bool, socketPath string, skipGlobalMount bool) (RuntimeType, error) {
	hasSocketPath := socketPath != ""

	// Calculate index: (directAssigned ? 4 : 0) + (hasSocketPath ? 2 : 0) + (skipGlobalMount ? 1 : 0)
	index := 0
	if directAssigned {
		index += 4
	}
	if hasSocketPath {
		index += 2
	}
	if skipGlobalMount {
		index += 1
	}

	// Lookup result from table
	result := runtimeTypeLookupTable[index]
	return result.runtimeType, result.err
}

// getDirectAssignedValue returns the default value for DirectAssigned option based on the runtime class.
// The function reads DEFAULT_RUNTIME_CLASS environment variable and determines the appropriate default value:
// - For "rund" runtime, returns true (direct assignment enabled by default)
// - For "runc" runtime or empty value, returns false (direct assignment disabled by default)
// - For any other value, logs a warning and returns false
func getDirectAssignedValue(runtimeClass string) bool {
	// Get runtime class from environment variable
	if runtimeClass == "" {
		runtimeClass = os.Getenv("DEFAULT_RUNTIME_CLASS")
	}

	// Validate runtime class, only allow "runc", "rund" or empty (treated as "runc")
	// Note: Do not consider the confidential container scenario (coco),
	//  because in this scenario, PV.attributes must explicitly specify whether directAssigned
	switch strings.ToLower(runtimeClass) {
	case strings.ToLower(utils.RundRunTimeTag):
		return true
	case strings.ToLower(utils.RuncRunTimeTag), "":
		return false
	default:
		// Invalid runtime class, see as runc and return error
		klog.Warningf("invalid runtimeClass value: %q, only %s and %s are allowed", runtimeClass, utils.RuncRunTimeTag, utils.RundRunTimeTag)
		return false
	}
}

func needRotateToken(fuseType string, secrets map[string]string) (needRotate bool) {
	if len(secrets) == 0 {
		return false
	}
	// TODO: Remove this check if when ossfs support rotate fixed AKSK.
	ak := secrets[mounterutils.GetPasswdFileName(fuseType)]
	token := secrets[mounterutils.KeySecurityToken]
	if ak == "" && token != "" {
		needRotate = true
	}
	return
}
