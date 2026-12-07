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

package nas

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/losetup"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/interceptors"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/jwtauth"
	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/nas/cloud"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/nas/interfaces"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	utilsio "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils/io"
	"golang.org/x/sys/unix"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"k8s.io/klog/v2"
	mountutils "k8s.io/mount-utils"
)

const (
	// RegionTag is region id
	RegionTag = "region-id"
	// LoopLockFile lock file for nas loopsetup
	LoopLockFile = "loopsetup.nas.csi.alibabacloud.com.lck"
	// LoopImgFile image file for nas loopsetup
	LoopImgFile = "loopsetup.nas.csi.alibabacloud.com.img"
	// Resize2fsFailedFilename ...
	Resize2fsFailedFilename = "resize2fs_failed.txt"
	// Resize2fsFailedFixCmd ...
	Resize2fsFailedFixCmd = "%s fsck -a %s"
	// GiB bytes
	GiB = 1 << 30
	// see https://help.aliyun.com/zh/nas/modify-the-maximum-number-of-concurrent-nfs-requests
	TcpSlotTableEntries      = "/proc/sys/sunrpc/tcp_slot_table_entries"
	TcpSlotTableEntriesValue = "128\n"

	// Keys of the publish secret (nodePublishSecretRef on the PV). They are a
	// user-facing contract shared with the OSS driver and documented as such, so
	// renaming one breaks every Secret already written. They spell the same words as
	// the keys the mount broker reads (interceptors.SecretKey*) by history, not by
	// agreement: neither side may be renamed to follow the other.
	publishSecretAkID          = "akId"
	publishSecretAkSecret      = "akSecret"
	publishSecretSecurityToken = "securityToken"

	filesystemIDKey   = "fileSystemId"
	filesystemTypeKey = "fileSystemType"
)

// RoleAuth define STS Token Response
type RoleAuth struct {
	AccessKeyID     string
	AccessKeySecret string
	Expiration      time.Time
	SecurityToken   string
	LastUpdated     time.Time
	Code            string
}

// prepareMount derives everything a mount of opt consists of, without performing
// it. Anything that has to agree with a mount after the fact goes through here
// rather than being recomputed: the fstype identifies the mount-proxy-server
// driver that owns the mount, and Secrets is the credential to install on it, so
// a later credential rotation asks this function what the mount was made of
// instead of deriving it a second time.
//
// isPathNotFound recognizes the "subpath does not exist" error of whichever client
// this mount uses, and is nil when that client has none.
func prepareMount(opt *Options, targetPath, volumeId, podUid string, agentMode bool) (op *mounter.MountOperation, isPathNotFound func(error) bool, err error) {
	var (
		mountFstype     string
		source          string
		combinedOptions []string
		secrets         map[string]string
	)
	if opt.Accesspoint != "" {
		source = fmt.Sprintf("%s:%s", opt.Accesspoint, opt.Path)
	} else {
		source = fmt.Sprintf("%s:%s", opt.Server, opt.Path)
	}
	combinedOptions = append(combinedOptions, opt.Options...)
	combinedOptions = appendJWTAuthOptions(combinedOptions, opt)
	// A lone token is never forwarded: mount.alinas reads it as its ID token-only
	// mode and then hangs against a server that rejects it.
	if opt.AkID != "" && opt.AkSecret != "" {
		secrets = map[string]string{
			interceptors.SecretKeyAccessKeyID:     opt.AkID,
			interceptors.SecretKeyAccessKeySecret: opt.AkSecret,
		}
		// STS credentials only; mount.alinas needs it to sign.
		if opt.SecurityToken != "" {
			secrets[interceptors.SecretKeySecurityToken] = opt.SecurityToken
		}
	}

	switch opt.ClientType {
	case EFCClient:
		combinedOptions = append(combinedOptions, "efc", fmt.Sprintf("bindtag=%s", volumeId), fmt.Sprintf("client_owner=%s", podUid))
		switch opt.FSType {
		case "standard":
		case "cpfs":
			combinedOptions = append(combinedOptions, "protocol=nfs3")
		default:
			return nil, nil, errors.New("EFC Client don't support this storage type:" + opt.FSType)
		}
		mountFstype = "alinas"
		isPathNotFound = isEFCPathNotFoundError
	case NativeClient:
		switch opt.FSType {
		case "cpfs":
		default:
			return nil, nil, errors.New("Native Client don't support this storage type:" + opt.FSType)
		}
		mountFstype = "cpfs"
	default:
		//NFS Mount(Capacdity/Performance Extreme Nas、Cpfs2.0, AliNas)
		versStr := fmt.Sprintf("vers=%s", opt.Vers)
		hasVersion := slices.Contains(opt.Options, versStr)
		if opt.VolumeAs == agenticFsVolumeAs {
			// Preserve any explicitly supplied version; only append the NAS
			// fallback when the key is absent, not when its value differs.
			_, hasVersion = mounterutils.IndexMountOptions(opt.Options)["vers"]
		}
		if !hasVersion {
			combinedOptions = append(combinedOptions, versStr)
		}
		if opt.Accesspoint != "" {
			mountFstype = "alinas"
			// must enable tls when using accesspoint
			combinedOptions = addTLSMountOptions(combinedOptions)
		}
		isPathNotFound = isNFSPathNotFoundError
		// Enable compatibility for BMCPFS VPC mount points using the NAS Driver, to support the same usage in ECI.
		if isCPFS(opt.FSType, opt.Server) && opt.MountProtocol == "efc" {
			mountFstype = "alinas"
			combinedOptions = append(combinedOptions, "efc", "protocol=efc", "net=tcp", "fstype=cpfs")
			if agentMode {
				isPathNotFound = isEFCPathNotFoundError
			} else {
				klog.V(4).InfoS("When using EFC, automatic directory creation is only supported in agent mode.")
			}
		}
		if mountFstype == "" {
			// "efc" is a protocol consumed by mount.alinas through mount options,
			// never a kernel filesystem type: no mount.efc helper exists in any
			// alinas-utils version. Reaching this fallback with it means isCPFS
			// did not recognize the source, and "mount -t efc" would fail with
			// "unknown filesystem type 'efc'".
			if opt.MountProtocol == MountProtocolEFC {
				return nil, nil, status.Errorf(codes.InvalidArgument,
					"cannot select an EFC client for server %q. For standard NAS, set useClient=%s. For a BMCPFS VPC mount target with a custom hostname, set %s=cpfs.",
					opt.Server, EFCClient, filesystemTypeKey)
			}
			mountFstype = opt.MountProtocol
		}
	}

	return &mounter.MountOperation{
		Source:   source,
		Target:   targetPath,
		FsType:   mountFstype,
		Options:  combinedOptions,
		Secrets:  secrets,
		VolumeID: volumeId,
	}, isPathNotFound, nil
}

// prepareRefresh derives the credential refresh of an existing mount of opt from
// the very preparation that mount is made with, so the fstype the broker routes
// on and the credential installed cannot drift from what was mounted.
//
// Only the fields a refresh acts on are carried over: it replaces a credential
// and changes no mount option, which is also why podUid (an EFC mount option) is
// not needed here.
func prepareRefresh(opt *Options, targetPath, volumeId string, agentMode bool) (*mounter.RefreshOperation, error) {
	op, _, err := prepareMount(opt, targetPath, volumeId, "", agentMode)
	if err != nil {
		return nil, err
	}
	return &mounter.RefreshOperation{
		Target:  op.Target,
		FsType:  op.FsType,
		Secrets: op.Secrets,
	}, nil
}

func doMount(m mounter.Mounter, opt *Options, targetPath, volumeId, podUid string, agentMode bool) error {
	op, isPathNotFound, err := prepareMount(opt, targetPath, volumeId, podUid, agentMode)
	if err != nil {
		return err
	}

	err = m.ExtendedMount(context.Background(), op)
	if err == nil {
		return nil
	}
	if isPathNotFound == nil || !isPathNotFound(err) {
		return err
	}

	rootSource, relPath := getMountRootAndRelPath(op.FsType, opt)
	if rootSource == "" {
		return err
	}
	// The failed attempt leaves op enriched by the interceptors that ran on it
	// (AlinasSecretInterceptor appends ram_config_file), so everything below starts
	// from a freshly prepared operation instead of a used one.
	op, _, err = prepareMount(opt, targetPath, volumeId, podUid, agentMode)
	if err != nil {
		return err
	}
	klog.Infof("trying to create subpath %s in %s", opt.Path, opt.Server)
	tmpPath := filepath.Join(utils.KubeletRootDir, "csi-plugins", driverName, "node")
	if err := os.MkdirAll(tmpPath, 0o700); err != nil {
		return err
	}
	tmpPath, err = os.MkdirTemp(tmpPath, "subpath-creation_"+volumeId+"_")
	if err != nil {
		return err
	}
	defer os.Remove(tmpPath)
	// mount without "ro" since we need to create the subpath directory
	rwOptions := slices.DeleteFunc(slices.Clone(op.Options), func(s string) bool {
		return s == "ro"
	})
	if err := m.ExtendedMount(context.Background(), &mounter.MountOperation{
		Source:   rootSource,
		Target:   tmpPath,
		FsType:   op.FsType,
		Options:  rwOptions,
		Secrets:  op.Secrets,
		VolumeID: volumeId,
	}); err != nil {
		return err
	}
	subDir := filepath.Join(tmpPath, relPath)
	if err := os.MkdirAll(subDir, os.ModePerm); err != nil {
		return err
	}
	// MkdirAll honors the process umask, so the created subpath would typically
	// end up as 0755. Explicitly chmod to 0777 for OpenKruise sandbox (rootless containers are required)
	if os.Getenv("AGENT_SANDBOX") == "true" {
		if err := os.Chmod(subDir, 0o777); err != nil {
			return err
		}
	}
	if err := cleanupMountpoint(m, tmpPath); err != nil {
		klog.Errorf("failed to cleanup tmp mountpoint %s: %v", tmpPath, err)
	}
	return m.ExtendedMount(context.Background(), op)
}

func getMountRootAndRelPath(mountFsType string, opt *Options) (rootSource, relPath string) {
	if opt == nil {
		return
	}
	rootPath := "/"
	if opt.FSType == "cpfs" || mountFsType == MountProtocolCPFSNFS {
		rootPath = "/share"
	}
	relPath, isSubDir := extractSubDir(rootPath, opt.Path)
	if !isSubDir || relPath == "" {
		return "", ""
	}
	if isExtremeNAS(opt.FSType, opt.Server) {
		if opt.Path == "/share" {
			return "", ""
		}
		relPath, _ = strings.CutPrefix(relPath, "share/")
	}
	return fmt.Sprintf("%s:%s", opt.Server, rootPath), relPath
}

func extractSubDir(parent, child string) (string, bool) {
	child = filepath.Clean(child)
	if parent == child {
		return "", false
	}
	// Ensure parent ends with '/', to avoid /foo matching /foobar
	if !strings.HasSuffix(parent, "/") {
		parent += "/"
	}
	sub, found := strings.CutPrefix(child, parent)
	if !found {
		return "", false
	}
	return sub, true
}

func isEFCPathNotFoundError(err error) bool {
	return strings.Contains(err.Error(), "Failed to bind mount")
}

func isNFSPathNotFoundError(err error) bool {
	errors := []string{
		"reason given by server: No such file or directory",
		"access denied by server while mounting",
	}
	for _, error := range errors {
		if strings.Contains(err.Error(), error) {
			return true
		}
	}
	return false
}

// check system config,
// if tcp_slot_table_entries not set to 128, just config.
func checkSystemNasConfig() error {
	data, err := os.ReadFile(TcpSlotTableEntries)
	if err == nil && string(data) == TcpSlotTableEntriesValue {
		return nil
	}
	return os.WriteFile(TcpSlotTableEntries, []byte(TcpSlotTableEntriesValue), os.ModePerm)
}

// ParseMountFlags parse mountOptions.
// Input must be pre-split (each element is a single mount option).
func ParseMountFlags(mntOptions []string) (vers, akID, akSecret string, otherOptions []string) {
	return parseMountFlags(mntOptions, true)
}

// extractVersion retains the legacy version normalization for other NAS modes.
// AgenticFS leaves vers in otherOptions verbatim while still extracting secrets.
func parseMountFlags(mntOptions []string, extractVersion bool) (vers, akID, akSecret string, otherOptions []string) {
	for _, option := range mntOptions {
		if option == "" {
			continue
		}
		key, value, found := strings.Cut(option, "=")
		if !found {
			otherOptions = append(otherOptions, option)
			continue
		}
		switch key {
		case "vers":
			if extractVersion {
				vers = value
			} else {
				otherOptions = append(otherOptions, option)
			}
		case "access_key_id":
			akID = value
		case "access_key_secret":
			akSecret = value
		default:
			otherOptions = append(otherOptions, option)
		}
	}
	if vers == "3.0" {
		vers = "3"
	}
	return
}

func addTLSMountOptions(baseOptions []string) []string {
	for _, option := range baseOptions {
		key, _, _ := strings.Cut(option, "=")
		if key == "tls" {
			return baseOptions
		}
	}
	return append(baseOptions, "tls")
}

// appendJWTAuthOptions forwards the agent-identity settings to the mount broker,
// which exchanges that credential itself and strips them before mounting.
//
// No other auth type may be forwarded: its credential is already resolved here, so
// nothing would strip the options again, and mount.nfs rejects anything it does
// not know with "an incorrect mount option was specified".
func appendJWTAuthOptions(options []string, opt *Options) []string {
	effectiveAuthType := opt.AuthType
	filtered := make([]string, 0, len(options))
	for _, option := range options {
		parts := mounterutils.SplitMountOptions(option)
		kept := make([]string, 0, len(parts))
		for _, part := range parts {
			key, value, _ := strings.Cut(part, "=")
			if strings.TrimSpace(key) == jwtauth.OptAuthType {
				effectiveAuthType = strings.TrimSpace(value)
			}
			if strings.TrimSpace(key) != jwtauth.OptSubstrateMode {
				kept = append(kept, part)
			}
		}
		if len(kept) == len(parts) {
			filtered = append(filtered, option)
		} else if len(kept) > 0 {
			filtered = append(filtered, strings.Join(kept, ","))
		}
	}
	options = filtered
	if !jwtauth.IsAgentIdentity(effectiveAuthType) {
		return options
	}
	hasKey := func(k string) bool {
		for _, o := range options {
			for _, part := range mounterutils.SplitMountOptions(o) {
				key, _, _ := strings.Cut(part, "=")
				if strings.TrimSpace(key) == k {
					return true
				}
			}
		}
		return false
	}
	appendKV := func(k, v string) {
		if v == "" || hasKey(k) {
			return
		}
		options = append(options, fmt.Sprintf("%s=%s", k, v))
	}
	// sandboxId, authType and sandboxCredProviderName select the credential
	// exchange path in mount-proxy. Only inject them for agent-identity auth
	// so plain NFS mounts do not receive infrastructure keys the kernel does
	// not understand.
	if jwtauth.IsAgentIdentity(effectiveAuthType) {
		appendKV(jwtauth.OptAuthType, opt.AuthType)
		appendKV(jwtauth.OptSandboxId, opt.SandboxId)
		appendKV(jwtauth.OptSandboxCredProviderName, opt.SandboxCredProviderName)
	}
	if opt.SubstrateMode && jwtauth.IsAgentIdentity(effectiveAuthType) {
		appendKV(jwtauth.OptSubstrateMode, "true")
	}
	return options
}

func createLosetupPv(fullPath string, volSizeBytes int64) error {
	fileName := filepath.Join(fullPath, LoopImgFile)
	if utils.IsFileExisting(fileName) {
		klog.Infof("createLosetupPv: image file is exist, just skip: %s", fileName)
		return nil
	}
	if err := losetup.TruncateFile(fileName, volSizeBytes); err != nil {
		return err
	}
	return exec.Command("mkfs.ext4", "-F", "-m0", fileName).Run()
}

func unmountLosetupPv(mounter mountutils.Interface, mountPoint string) error {
	pathList := strings.Split(mountPoint, "/")
	if len(pathList) != 10 {
		klog.Infof("MountPoint not format as losetup type: %s", mountPoint)
		return nil
	}
	podID := pathList[5]
	pvName := pathList[8]
	nfsPath := filepath.Join(NasMntPoint, podID, pvName)
	imgFile := filepath.Join(nfsPath, LoopImgFile)
	lockFile := filepath.Join(nfsPath, LoopLockFile)
	if utils.IsFileExisting(imgFile) {
		klog.Infof("cleanup the losetup mountpoint due to the existence of image file %s", imgFile)
		if utils.IsFileExisting(lockFile) {
			if err := os.Remove(lockFile); err != nil {
				return fmt.Errorf("checkLosetupUnmount: remove lock file error %v", err)
			}
		}
		if err := cleanupMountpoint(mounter, nfsPath); err != nil {
			return fmt.Errorf("checkLosetupUnmount: umount nfs path error %v", err)
		}
		klog.Infof("Losetup Unmount successful %s", mountPoint)
	}
	return nil
}

func isLosetupMount(volumeID string) (bool, error) {
	devices, err := losetup.List()
	if err != nil {
		return false, err
	}
	for _, device := range devices {
		if strings.Contains(device.BackFile, volumeID+"/"+LoopImgFile) {
			return true, nil
		}
	}
	return false, nil
}

// rund-csi 2.0
func saveVolumeData(opt *Options, mountPath string) error {
	// save volume data to json file
	volumeData := map[string]string{}
	volumeData["csi.alibabacloud.com/version"] = opt.Vers
	if len(opt.Options) != 0 {
		volumeData["csi.alibabacloud.com/options"] = strings.Join(opt.Options, ",")
	}
	if len(opt.Server) != 0 {
		volumeData["csi.alibabacloud.com/server"] = opt.Server
	}
	if len(opt.Path) != 0 {
		volumeData["csi.alibabacloud.com/path"] = opt.Path
	}
	fileName := filepath.Join(filepath.Dir(mountPath), utils.VolDataFileName)
	if strings.HasSuffix(mountPath, "/") {
		fileName = filepath.Join(filepath.Dir(filepath.Dir(mountPath)), utils.VolDataFileName)
	}
	return utils.AppendJSONData(fileName, volumeData)
}

func cleanupMountpoint(mounter mountutils.Interface, mountPath string) (err error) {
	forceUnmounter, ok := mounter.(mountutils.MounterForceUnmounter)
	if ok {
		err = mountutils.CleanupMountWithForce(mountPath, forceUnmounter, false, time.Second*30)
	} else {
		err = mountutils.CleanupMountPoint(mountPath, mounter, false)
	}
	return
}

func getNASIDFromMapOrServer(params map[string]string, server string) string {
	if id := params[filesystemIDKey]; id != "" {
		return id
	}
	// AgenticFS AccessPoint domains look like "ap-<apId>.<fsId>-<suffix>.cn-beijing.nas.aliyuncs.com".
	// The fsId is in the second segment (after the first dot), before its own dash-suffix.
	// Plain NAS domains look like "<fsId>-<suffix>.cn-beijing.nas.aliyuncs.com".
	host := strings.SplitN(server, ".", 2)[0]
	if strings.HasPrefix(host, "ap-") {
		// AccessPoint: skip the "ap-<apId>" first segment, fsId is after the dot.
		parts := strings.SplitN(server, ".", 3)
		if len(parts) >= 2 {
			fsId, _, _ := strings.Cut(parts[1], "-")
			return fsId
		}
	}
	id, _, _ := strings.Cut(host, "-")
	return id
}

func getCPFSIDFromMapOrServer(params map[string]string, server string) string {
	if id := params[filesystemIDKey]; id != "" {
		return id
	}
	elems := strings.Split(server, "-")
	switch len(elems) {
	case 0:
		return ""
	case 1:
		return elems[0]
	default:
		return elems[0] + "-" + elems[1]
	}
}

func getFilesystemTypeFromAPIOrServer(ctx context.Context, filesystemID, server string, client interfaces.NasClientV2Interface) string {
	fs, err := client.DescribeFileSystems(ctx, filesystemID)
	if err != nil {
		klog.ErrorS(err, "DescribeFileSystems failed")
	}
	if fs != nil && fs.Body != nil && fs.Body.FileSystems != nil && len(fs.Body.FileSystems.FileSystem) > 0 {
		fs := fs.Body.FileSystems.FileSystem[0]
		if fs != nil && fs.FileSystemType != nil {
			return tea.StringValue(fs.FileSystemType)
		}
	}
	return cloud.GetFilesystemTypeByMountTargetDomain(server)
}

func isExtremeNAS(filesystemType, server string) bool {
	if filesystemType != "" {
		return filesystemType == "extreme"
	}
	return strings.Contains(server, "extreme.nas.aliyuncs.com")
}

func isCPFS(filesystemType, server string) bool {
	if filesystemType != "" {
		return filesystemType == "cpfs"
	}
	return strings.HasSuffix(server, "cpfs.aliyuncs.com")
}

const bdiReadAheadKB = "bdi/read_ahead_kb"

func setSysConfigs(mountPath string, sysConfigs []utilsio.SysConfig) error {
	if len(sysConfigs) == 0 {
		return nil
	}
	var stat unix.Stat_t
	err := unix.Stat(mountPath, &stat)
	if err != nil {
		return err
	}

	manager := utilsio.NewSysConfigManager(uint32(unix.Major(uint64(stat.Dev))), uint32(unix.Minor(uint64(stat.Dev))))
	var bdiValue string
	var hasBdi bool
	for _, entry := range sysConfigs {
		if entry.Key == bdiReadAheadKB {
			bdiValue = entry.Value
			hasBdi = true
			continue
		}
		err := manager.Set(entry.Key, entry.Value)
		if err != nil {
			return err
		}
	}

	if hasBdi {
		// nfs-utils versions later than nfs-utils-2.3.3-57.0.1.al8.1 have udev rules for nfsrahead enabled,
		// which automatically set a default read_ahead_kb after the bdi subsystem add event.
		// To avoid conflicts, we need to introduce a delay here.
		time.Sleep(time.Second * 2)
		err := manager.Set(bdiReadAheadKB, bdiValue)
		if err != nil {
			return err
		}
	}
	return nil
}

func allowSysConfigKey(key string) bool {
	// only support setting bdi/read_ahead_kb
	return key == bdiReadAheadKB
}
