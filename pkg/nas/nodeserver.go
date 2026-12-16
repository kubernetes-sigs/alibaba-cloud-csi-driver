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
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cnfs/v1beta1"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/common"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/dadi"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/features"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/losetup"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/jwtauth"
	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils/agentidentity"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/nas/internal"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	utilsio "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils/io"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils/rund/directvolume"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	v1 "k8s.io/api/core/v1"
	"k8s.io/client-go/tools/record"
	"k8s.io/klog/v2"
)

type nodeServer struct {
	config   *internal.NodeConfig
	mounter  mounter.Mounter
	locks    *utils.VolumeLocks
	recorder record.EventRecorder
	// rrsa is nil unless a kube client is available, since exchanging a Pod token
	// needs the API server to locate the proxy Service.
	rrsa *rrsaExchanger
	// installed answers, per mount, whether a rotated credential still has to be
	// pushed onto it.
	installed installedCredentials
	common.GenericNodeServer
}

func newNodeServer(config *internal.NodeConfig) *nodeServer {
	// configure efc dadi service discovery
	if config.EnableEFCCache {
		if config.KubeClient == nil {
			klog.ErrorS(errors.New("kube client is nil"), "failed to run dadi")
		} else {
			go dadi.Run(config.KubeClient)
		}
	}
	if err := checkSystemNasConfig(); err != nil {
		klog.Errorf("failed to config /proc/sys/sunrpc/tcp_slot_table_entries: %v", err)
	}

	ns := &nodeServer{
		config: config,
		locks:  utils.NewVolumeLocks(),
		GenericNodeServer: common.GenericNodeServer{
			NodeID: config.NodeName,
		},
		mounter: newNasMounter(config.AgentMode, config.MountProxySocket),
	}
	if config.KubeClient != nil {
		ns.rrsa = newRRSAExchanger(config.KubeClient, config.Region, config.AccountID, config.ClusterID, config.RRSACAFile, config.RRSADuration)
	}
	if !ns.config.AgentMode {
		ns.recorder = utils.NewEventRecorder(utils.EventComponentNode) // There is no kubeconfig under agent mode
	}
	return ns
}

// Options struct definition
type Options struct {
	VolumeAs                string   `json:"volumeAs,omitempty"`
	Server                  string   `json:"server"`
	Accesspoint             string   `json:"accesspoint"`
	Path                    string   `json:"path"`
	Vers                    string   `json:"vers"`
	Mode                    string   `json:"mode"`
	ModeType                string   `json:"modeType"`
	Options                 []string `json:"options"`
	MountType               string   `json:"mountType"`
	LoopImageSize           int      `json:"loopImageSize"`
	LoopLock                string   `json:"loopLock"`
	MountProtocol           string   `json:"mountProtocol"`
	ClientType              string   `json:"clientType"`
	FSType                  string   `json:"fsType"`
	SysConfigs              []utilsio.SysConfig
	AuthType                string `json:"authType"`
	RRSAEndpoint            string `json:"rrsaEndpoint"`
	RRSAAudience            string `json:"rrsaAudience"`
	OIDCProviderArn         string `json:"oidcProviderArn"`
	RoleArn                 string `json:"roleArn"`
	RoleName                string `json:"roleName"`
	SandboxId               string `json:"sandboxId"`
	SandboxCredProviderName string `json:"sandboxCredProviderName"`
	// RRSADuration is the credential lifetime this volume asks for, which wins
	// over the node-wide one: a StorageClass and a PV are as admin-owned as the
	// helm value, and letting that value cap would give one PV different lifetimes
	// depending on where its Pod lands. Volume attributes carry it as a duration
	// string, parsed in parseVolumeContext, so it is not part of the JSON shape.
	RRSADuration time.Duration `json:"-"`
	// The credential doMount hands to the mount broker. Tagged "-" so it can
	// neither be set from a PV attribute nor leak into anything that marshals
	// Options: it is filled in from publish secrets or an STS exchange.
	stsCredential `json:"-"`
	SubstrateMode bool `json:"-"`
}

// RunvNasOptions struct definition
type RunvNasOptions struct {
	Server     string `json:"server"`
	Path       string `json:"path"`
	Vers       string `json:"vers"`
	Mode       string `json:"mode"`
	ModeType   string `json:"modeType"`
	Options    string `json:"options"`
	RunTime    string `json:"runtime"`
	MountFile  string `json:"mountfile"`
	VolumeType string `json:"volumeType"`
}

const (
	// NasPortnum is nas port
	NasPortnum = "2049"
	// NasMntPoint tag
	NasMntPoint = "/mnt/nasplugin.alibabacloud.com"
	// MountProtocolNFS common nfs protocol
	MountProtocolNFS = "nfs"
	// MountProtocolEFC common efc protocol
	MountProtocolEFC = "efc"
	// MountProtocolCPFS common cpfs protocol
	MountProtocolCPFS = "cpfs"
	// MountProtocolCPFSNFS cpfs-nfs protocol
	MountProtocolCPFSNFS = "cpfs-nfs"
	// MountProtocolCPFSNative cpfs-native protocol
	MountProtocolCPFSNative = "cpfs-native"
	// MountProtocolAliNas alinas protocol
	MountProtocolAliNas = "alinas"
	// MountProtocolTag tag
	MountProtocolTag = "mountProtocol"
	//EFCClient
	EFCClient = "efcclient"
	//NFSClient
	NFSClient = "nfsclient"
	//NativeClient
	NativeClient                                = "nativeclient"
	cnfsAlwaysFallbackEventTmpl                 = "CNFS automatically switched from %s to %s."
	cnfsIfConnectFailedFallbackEventTmpl        = "Due to network issues, CNFS automatically switched from %s to %s."
	cnfsIfMountTargetUnhealthyFallbackEventTmpl = "Due to mount target inactive, CNFS automatically switched from %s to %s."
)

func validateNodePublishVolumeRequest(m mounter.Mounter, req *csi.NodePublishVolumeRequest) error {
	valid, err := utils.ValidateMountTarget(m, req.GetTargetPath())
	if !valid {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	return nil
}

func DetermineClientTypeAndMountProtocol(cnfs *v1beta1.ContainerNetworkFileSystem, opt *Options) error {
	useEaClient := cnfs.Status.FsAttributes.UseElasticAccelerationClient
	useClient := cnfs.Status.FsAttributes.UseClient
	if len(useClient) == 0 && useEaClient == "true" {
		useClient = "EFCClient"
	} else if len(useClient) == 0 {
		useClient = "NFSClient"
	}
	opt.ClientType = strings.ToLower(useClient)
	opt.FSType = strings.ToLower(cnfs.Status.FsAttributes.FilesystemType)
	switch opt.FSType {
	case "standard":
		opt.Server = cnfs.Status.FsAttributes.Server
		switch opt.ClientType {
		case EFCClient:
			opt.MountProtocol = MountProtocolEFC
		case NFSClient:
			opt.MountProtocol = MountProtocolNFS
		default:
			return errors.New("Don't Support useClient:" + useClient)
		}
	case "cpfs":
		switch opt.ClientType {
		case EFCClient:
			opt.Server = cnfs.Status.FsAttributes.ProtocolServer
			opt.MountProtocol = MountProtocolEFC
		case NFSClient:
			opt.Server = cnfs.Status.FsAttributes.ProtocolServer
			opt.MountProtocol = MountProtocolCPFSNFS
		case NativeClient:
			opt.Server = cnfs.Status.FsAttributes.Server
			opt.MountProtocol = MountProtocolCPFS
		default:
			return errors.New("Don't Support useClient:" + useClient)
		}
	default:
		return errors.New("Don't Support Storage type:" + opt.FSType)
	}
	return nil
}

// parseVolumeContext turns the PV volumeAttributes into mount Options, also
// returning the referenced CNFS name when one is set. Keys are matched
// case-insensitively.
func parseVolumeContext(volumeContext map[string]string) (*Options, string, error) {
	opt := &Options{SubstrateMode: utils.IsSubstrateVolumeContext(volumeContext)}
	var cnfsName string
	for key, value := range volumeContext {
		switch strings.ToLower(key) {
		case "volumeas":
			opt.VolumeAs = value
		case "filesystemtype":
			opt.FSType = value
		case "useclient": // only VK will fetch this parameter from CNFS and add it to VolumeContext
			opt.ClientType = strings.ToLower(value)
			if opt.ClientType == EFCClient {
				opt.MountProtocol = MountProtocolEFC
			}
			if isCPFS(volumeContext[filesystemTypeKey], volumeContext["server"]) {
				opt.FSType = "cpfs"
			} else {
				opt.FSType = "standard"
			}
		case "server":
			opt.Server = value
		case "accesspoint":
			opt.Accesspoint = value
		case "path":
			opt.Path = value
		case "vers":
			opt.Vers = value
		case "mode":
			opt.Mode = value
		case "options":
			opt.Options = mounterutils.SplitMountOptions(value)
		case "modetype":
			opt.ModeType = value
		case "mounttype":
			opt.MountType = value
		case "looplock":
			opt.LoopLock = value
		case "loopimagesize":
			size, err := strconv.Atoi(value)
			if err != nil {
				return nil, "", status.Errorf(codes.InvalidArgument, "invalid loopImageSize: %q", value)
			}
			opt.LoopImageSize = size
		case "containernetworkfilesystem":
			cnfsName = value
		case "mountprotocol":
			opt.MountProtocol = strings.TrimSpace(value)
		case "authtype":
			// Lowercased and taken verbatim otherwise, exactly as OSS does, so the
			// same volume definition is accepted by both drivers.
			opt.AuthType = strings.ToLower(value)
		case "rrsaendpoint":
			opt.RRSAEndpoint = value
		case "rrsaaudience":
			opt.RRSAAudience = value
		case "rrsaduration":
			// Empty means unset, as an empty StorageClass parameter already is.
			if value != "" {
				d, err := parseRRSADuration(value)
				if err != nil {
					return nil, "", status.Error(codes.InvalidArgument, err.Error())
				}
				opt.RRSADuration = d
			}
		case "oidcproviderarn":
			opt.OIDCProviderArn = value
		case "rolearn":
			opt.RoleArn = value
		case "rolename":
			opt.RoleName = value
		case "sandboxid":
			opt.SandboxId = value
		case "sandboxcredprovidername", "credentialprovidername":
			// Both spellings are accepted, matching OSS, so an agent-identity
			// volume definition can move between the drivers unchanged.
			if opt.SandboxCredProviderName != "" && opt.SandboxCredProviderName != value {
				// VolumeContext is a map, so which spelling is seen last is not
				// defined; report the one that ends up being used.
				klog.Warningf("credential provider name given more than once with different values, using %q", value)
			}
			opt.SandboxCredProviderName = value
		}
	}
	// Substrate mode: the actor identity keys (UID, name, namespace) are
	// mandatory and the sandboxId, when set, must match the actor UID so
	// a mount option cannot redirect credentials to a different actor.
	if opt.SubstrateMode {
		if err := agentidentity.ValidateActorIdentity(volumeContext); err != nil {
			return nil, "", status.Error(codes.InvalidArgument, err.Error())
		}
		actorUID := agentidentity.ActorUID(volumeContext)
		if jwtauth.IsAgentIdentity(opt.AuthType) {
			if opt.SandboxId != "" && opt.SandboxId != actorUID {
				return nil, "", status.Error(codes.PermissionDenied, "sandboxId differs from the actor UID")
			}
			if opt.SandboxId == "" {
				opt.SandboxId = actorUID
			}
		}
	}
	return opt, cnfsName, nil
}

func (ns *nodeServer) NodePublishVolume(ctx context.Context, req *csi.NodePublishVolumeRequest) (*csi.NodePublishVolumeResponse, error) {
	mountPath := req.GetTargetPath()
	if err := validateNodePublishVolumeRequest(ns.mounter, req); err != nil {
		return nil, err
	}

	if !ns.locks.TryAcquire(req.VolumeId) {
		return nil, status.Errorf(codes.Aborted, "There is already an operation for %s", req.VolumeId)
	}
	defer ns.locks.Release(req.VolumeId)

	// parse parameters
	opt, cnfsName, err := parseVolumeContext(req.VolumeContext)
	if err != nil {
		return nil, err
	}
	opt.AkID = req.Secrets[publishSecretAkID]
	opt.AkSecret = req.Secrets[publishSecretAkSecret]
	// An STS credential is the reason this is read on every republish: kubelet
	// resolves the secret each time, so replacing the token in it is how a user
	// rotates one, and syncMountCredentials installs it on the live mount.
	opt.SecurityToken = req.Secrets[publishSecretSecurityToken]

	opt.SysConfigs, err = utilsio.ParseSysConfigs(req.VolumeContext["sysConfig"], allowSysConfigKey)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if cnfsName != "" && ns.config.CNFSGetter != nil {
		cnfs, err := ns.getCNFS(ctx, req, cnfsName)
		if err != nil {
			return nil, err
		}
		err = DetermineClientTypeAndMountProtocol(cnfs, opt)
		if err != nil {
			return nil, err
		}
	}

	if opt.LoopLock != "false" {
		opt.LoopLock = "true"
	}
	if opt.MountProtocol == "" {
		opt.MountProtocol = MountProtocolNFS
	} else if opt.MountProtocol == MountProtocolCPFSNative {
		opt.FSType = "cpfs"
		opt.MountProtocol = MountProtocolCPFS
		opt.ClientType = NativeClient
	}

	// version/options used first in mountOptions
	if req.VolumeCapability != nil && req.VolumeCapability.GetMount() != nil {
		var mntOptions []string
		for _, o := range req.VolumeCapability.GetMount().MountFlags {
			mntOptions = append(mntOptions, mounterutils.SplitMountOptions(o)...)
		}
		// AgenticFS keeps vers in the option list verbatim; extracting it would
		// require the node to rebuild/normalize it later in doMount.
		parseVers, akID, akSecret, parseOptions := parseMountFlags(mntOptions, opt.VolumeAs != agenticFsVolumeAs)
		if parseVers != "" {
			if opt.Vers != "" {
				klog.Warningf("NodePublishVolume: Vers(%s) (in volumeAttributes) is ignored as Vers(%s) also configured in mountOptions", opt.Vers, parseVers)
			}
			opt.Vers = parseVers
		}
		if len(parseOptions) > 0 {
			if len(opt.Options) > 0 {
				klog.Warningf("NodePublishVolume: Options(%v) (in volumeAttributes) is ignored as Options(%v) also configured in mountOptions", opt.Options, parseOptions)
			}
			opt.Options = parseOptions
		}
		if akID != "" && akSecret != "" {
			opt.AkID = akID
			opt.AkSecret = akSecret
		}
	}

	// Validate the effective security options after mount flags override the PV.
	// The node must not repair missing TLS/RAM options. Version is optional here
	// because the ordinary NAS mount path supplies it when absent.
	if opt.VolumeAs == agenticFsVolumeAs {
		options := mounterutils.IndexMountOptions(opt.Options)
		for _, key := range []string{"tls", "ram"} {
			if _, ok := options[key]; !ok {
				return nil, status.Errorf(codes.InvalidArgument, "AgenticFS requires mount option %q; configure it in the PV options or overriding mountOptions", key)
			}
		}
	}

	readOnly := mounterutils.ReadOnlyRequested(req.GetReadonly(), req.GetVolumeCapability().GetAccessMode().GetMode())

	var runtimeVal string
	if utils.IsSubstrateVolumeContext(req.VolumeContext) {
		klog.InfoS("NodePublishVolume: substrate mode detected, skipping pod runtime lookup")
	} else if ns.config.KubeClient != nil {
		runtimeVal = utils.GetPodRunTime(ctx, req, ns.config.KubeClient)
	}

	// running in runc/runv mode
	if runtimeVal == utils.RunvRunTimeTag {
		fileName := filepath.Join(mountPath, utils.CsiPluginRunTimeFlagFile)
		options := opt.Options
		if readOnly {
			options = append(options, "ro")
		}
		runvOptions := RunvNasOptions{
			Options:    strings.Join(options, ","),
			Server:     opt.Server,
			ModeType:   opt.ModeType,
			Mode:       opt.Mode,
			Vers:       opt.Vers,
			Path:       opt.Path,
			RunTime:    utils.RunvRunTimeTag,
			VolumeType: "nfs",
			MountFile:  fileName,
		}
		if err := utils.WriteJSONFile(runvOptions, fileName); err != nil {
			return nil, errors.New("NodePublishVolume: Write Json File error: " + err.Error())
		}
		klog.Infof("Nas(Kata), Write Nfs Options to File Successful: %s", fileName)
		return &csi.NodePublishVolumeResponse{}, nil
	}

	if !isValidServer(opt.Server) {
		return nil, errors.New("invalid server address: mount path must be specified in the 'path' field")
	}

	if opt.Path == "" {
		opt.Path = "/"
	}
	// if path end with /, remove /;
	if opt.Path != "/" && strings.HasSuffix(opt.Path, "/") {
		opt.Path = opt.Path[0 : len(opt.Path)-1]
	}

	if opt.Path == "/" && opt.Mode != "" {
		return nil, errors.New("NAS: root directory cannot set mode: " + opt.Mode)
	}
	if !strings.HasPrefix(opt.Path, "/") {
		return nil, errors.New("the path format is illegal")
	}
	if opt.Vers == "" || opt.Vers == "3.0" {
		opt.Vers = "3"
	} else if opt.Vers == "4" {
		opt.Vers = "4.0"
	}

	if isExtremeNAS(opt.FSType, opt.Server) {
		if opt.Vers != "3" {
			return nil, errors.New("Extreme nas only support nfs v3 " + opt.Server)
		}
	}
	// check options, config defaults for aliyun nas
	if len(opt.Options) == 0 {
		if opt.Vers == "3" {
			opt.Options = []string{"nolock", "proto=tcp", "rsize=1048576", "wsize=1048576", "hard", "timeo=600", "retrans=2", "noresvport"}
		} else {
			opt.Options = []string{"noresvport"}
		}
	} else if len(opt.Options) == 1 && strings.EqualFold(opt.Options[0], "none") {
		opt.Options = nil
	}

	if readOnly {
		opt.Options = append(opt.Options, "ro")
	}

	notMounted, err := ns.mounter.IsLikelyNotMountPoint(mountPath)
	if err != nil {
		if os.IsNotExist(err) {
			if err := os.MkdirAll(mountPath, os.ModePerm); err != nil {
				klog.Errorf("NodePublishVolume: mkdir %s: %v", mountPath, err)
				return nil, status.Error(codes.Internal, err.Error())
			}
			notMounted = true
		} else {
			klog.Errorf("NodePublishVolume: check mountpoint %s: %v", mountPath, err)
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	// setup volume according to rund protocol 2.0 or 3.0
	if opt.MountType == SkipMountType || runtimeVal == utils.RundRunTimeTag {
		if features.FunctionalMutableFeatureGate.Enabled(features.RundCSIProtocol3) {
			source := opt.Server + ":"
			if opt.Path != "" {
				source += opt.Path
			} else {
				source += "/"
			}
			mountInfo := directvolume.MountInfo{
				Source:     source,
				DeviceType: directvolume.DeviceTypeNFS,
				FSType:     "",
				MountOpts:  opt.Options,
				Extra:      map[string]string{},
			}
			klog.Info("NodePublishVolume(rund3.0): Starting add mount info to DirectVolume")
			err := directvolume.AddMountInfo(filepath.Dir(mountPath), mountInfo)
			if err != nil {
				klog.Errorf("NodePublishVolume(rund3.0): Adding mount information to DirectVolume failed: %v", err)
				return nil, status.Error(codes.Internal, "NAS: failed to mount volume in rund-csi 3.0")
			}
			return &csi.NodePublishVolumeResponse{}, nil
		}
		if err := saveVolumeData(opt, mountPath); err != nil {
			return nil, status.Errorf(codes.Internal, "(rund2.0) failed to setup vol_data.json: %v", err)
		}
		if notMounted {
			err := ns.mounter.Mount("tmpfs", mountPath, "tmpfs", []string{"ro"})
			if err != nil {
				return nil, status.Errorf(codes.Internal, "(rund2.0) failed to mount tmpfs: %v", err)
			}
		}
		klog.Infof("NodePublishVolume:: Volume %s is Skip Mount type, just save the metadata: %s", req.VolumeId, mountPath)
		return &csi.NodePublishVolumeResponse{}, nil
	}

	// Checked before the Pod token is spent on an exchange, and before a mount that
	// would outlive its own credential.
	if err := ns.checkExpiringCredential(ctx, opt); err != nil {
		return nil, err
	}
	if opt.AuthType == AuthTypeRRSA {
		if err := ns.prepareRRSACredentials(ctx, req.VolumeId, mountPath, opt, req.VolumeContext, req.Secrets); err != nil {
			return nil, err
		}
	}

	if !notMounted {
		klog.Infof("NodePublishVolume: %s already mounted", mountPath)
		if err := setSysConfigs(mountPath, opt.SysConfigs); err != nil {
			return nil, status.Errorf(codes.Aborted, "set sysconfig: %v", err)
		}

		// An existing mount means the mount itself succeeded, so this republish is
		// the chance to keep its credential current. kubelet calls us about once a
		// minute per volume (CSIDriver.requiresRepublish) and resolves the publish
		// secret each time, which is the clock both our own rotation and a user
		// rotating their Secret run on.
		if err := ns.syncMountCredentials(ctx, req.VolumeId, mountPath, opt); err != nil {
			return nil, err
		}
		return &csi.NodePublishVolumeResponse{}, nil
	}

	// do losetup nas logical
	if ns.config.EnableLosetup && opt.MountType == LosetupType {
		if readOnly {
			return nil, status.Error(codes.InvalidArgument, "losetup volumes do not support readonly mode")
		}
		if err := ns.mountLosetupPv(mountPath, opt, req.VolumeId); err != nil {
			klog.Errorf("NodePublishVolume: mount losetup volume(%s) error %s", req.VolumeId, err.Error())
			return nil, errors.New("NodePublishVolume, mount Losetup volume error with: " + err.Error())
		}
		klog.Infof("NodePublishVolume: nas losetup volume successful %s", req.VolumeId)
		return &csi.NodePublishVolumeResponse{}, nil
	}

	// Do mount
	podUID := req.VolumeContext[utils.PodUIDKey]
	if podUID == "" {
		klog.Errorf("Volume(%s) Cannot get poduid and cannot set volume limit", req.VolumeId)
		return nil, errors.New("Cannot get poduid and cannot set volume limit: " + req.VolumeId)
	}

	// An empty mount source (neither server nor accesspoint) cannot yield a valid
	// fstype: prepareMount's fallback would turn mountProtocol (e.g. "efc") into a
	// bogus "mount -t efc", failing locally with "unknown filesystem type".
	if opt.Server == "" && opt.Accesspoint == "" {
		return nil, status.Error(codes.InvalidArgument, "mount source is empty: set 'server' or 'accesspoint' in PV volumeAttributes (for CNFS volumes, check the CNFS status)")
	}

	// TODO: Unify port-check error handling after NAS fixes the DNS publication
	// delay for newly created access points.
	// Keep the probe in csi-plugin. Probing from AlinasMountProxy through CoreDNS
	// can populate its negative cache before the AP record is published. CNFS
	// can still fail to resolve the AP after this probe succeeds. Let that mount
	// error surface until NAS fixes the publication delay.
	if ns.config.EnablePortCheck && opt.Server != "" && (opt.MountProtocol == MountProtocolNFS || opt.MountProtocol == MountProtocolAliNas) {
		conn, err := net.DialTimeout("tcp", opt.Server+":"+NasPortnum, time.Second*time.Duration(30))
		if err != nil {
			return nil, nasPortCheckError(opt.Server, req.VolumeContext, err, time.Now())
		}
		defer conn.Close()
	}

	if err := doMount(ns.mounter, opt, mountPath, req.VolumeId, utils.MountOwnerUID(req.VolumeContext), ns.config.AgentMode); err != nil {
		// Preserve explicit gRPC codes (e.g. InvalidArgument from mount preparation).
		if _, ok := status.FromError(err); ok {
			return nil, err
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	if opt.MountProtocol == "efc" {
		metricsPathPrefix := getMetricsPathPrefix()
		if strings.Contains(opt.Server, ".nas.aliyuncs.com") {
			fsID := getNASIDFromMapOrServer(req.VolumeContext, opt.Server)
			if len(fsID) != 0 {
				utils.WriteMetricsInfo(metricsPathPrefix, req, "10", "efc", "nas", fsID)
			}
		} else {
			fsID := getCPFSIDFromMapOrServer(req.VolumeContext, opt.Server)
			if len(fsID) != 0 {
				utils.WriteMetricsInfo(metricsPathPrefix, req, "10", "efc", "cpfs", fsID)
			}
		}

	}
	// change the mode
	if opt.Mode != "" && opt.Path != "/" && !readOnly {
		var args []string
		if opt.ModeType == "recursive" {
			args = append(args, "-R")
		}
		args = append(args, opt.Mode, mountPath)
		cmd := exec.Command("chmod", args...)
		done := make(chan struct{})
		go func() {
			if err := cmd.Run(); err != nil {
				klog.Errorf("Nas chmod cmd fail: %s %s", cmd, err)
			} else {
				klog.Infof("Nas chmod cmd success: %s", cmd)
			}
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(time.Second):
			klog.Infof("Chmod use more than 1s, running in Concurrency: %s", mountPath)
		}
	}

	// check mount
	notMounted, err = ns.mounter.IsLikelyNotMountPoint(mountPath)
	if err != nil {
		return &csi.NodePublishVolumeResponse{}, status.Errorf(codes.Internal, "check mount point %s: %v", mountPath, err)
	}
	if notMounted {
		return nil, errors.New("Check mount fail after mount:" + mountPath)
	}

	klog.Infof("NodePublishVolume:: Volume %s Mount success on mountpoint: %s", req.VolumeId, mountPath)

	// set sysconfigs
	if err := setSysConfigs(mountPath, opt.SysConfigs); err != nil {
		return nil, status.Errorf(codes.Aborted, "set sysconfig: %v", err)
	}

	// doMount handed this credential to the mount, so rotation starts from the next
	// republish that carries a different one.
	ns.installed.record(mountPath, opt.AkID)

	return &csi.NodePublishVolumeResponse{}, nil
}

const accessPointDNSRetryWindow = 5 * time.Minute

// nasPortCheckError lets Substrate retry DNS misses during AP creation.
func nasPortCheckError(server string, volumeContext map[string]string, err error, now time.Time) error {
	var dnsErr *net.DNSError
	if utils.IsSubstrateVolumeContext(volumeContext) && errors.As(err, &dnsErr) && dnsErr.IsNotFound && !dnsErr.IsTimeout {
		createdAt, parseErr := strconv.ParseInt(volumeContext[vcKeyAccessPointCreatedAt], 10, 64)
		if parseErr == nil && createdAt > 0 {
			age := now.Sub(time.UnixMicro(createdAt))
			if age >= 0 && age < accessPointDNSRetryWindow {
				return status.Errorf(codes.Unavailable, "cannot resolve NAS host %s during access point DNS retry window: %v", server, err)
			}
			if age >= accessPointDNSRetryWindow {
				return status.Errorf(codes.InvalidArgument, "cannot resolve NAS host %s after the %s access point DNS retry window: %v", server, accessPointDNSRetryWindow, err)
			}
		}
	}
	return status.Errorf(codes.InvalidArgument, "cannot connect to nas host %s: %v", server, err)
}

func getMetricsPathPrefix() string {
	if features.FunctionalMutableFeatureGate.Enabled(features.AlinasMountProxy) {
		return "/run/cnfs/efc/"
	}
	return "/host/var/run/efc/"
}

func isValidServer(server string) bool {
	if !strings.Contains(server, ":") {
		return true
	}
	return strings.HasPrefix(server, "[") && strings.HasSuffix(server, "]")
}

func (ns *nodeServer) getCNFS(ctx context.Context, req *csi.NodePublishVolumeRequest, name string) (*v1beta1.ContainerNetworkFileSystem, error) {
	cnfs, err := ns.config.CNFSGetter.GetCNFS(ctx, name)
	if err != nil {
		return nil, err
	}
	if cnfs.Spec.Fallback.Name == "" || !cnfsNeedsFallback(ctx, cnfs) {
		return cnfs, nil
	}
	return ns.fallbackCNFSAndRecord(ctx, req, cnfs)
}

func cnfsNeedsFallback(ctx context.Context, cnfs *v1beta1.ContainerNetworkFileSystem) bool {
	dialer := net.Dialer{Timeout: 5 * time.Second}
	return cnfsNeedsFallbackWithDial(ctx, cnfs, dialer.DialContext)
}

func cnfsNeedsFallbackWithDial(ctx context.Context, cnfs *v1beta1.ContainerNetworkFileSystem, dial func(context.Context, string, string) (net.Conn, error)) bool {
	if cnfs == nil {
		return false
	}
	switch cnfs.Spec.Fallback.Strategy {
	case v1beta1.FallbackStrategyAlways:
		return true
	case v1beta1.FallbackStrategyIfConnectFailed:
		server := cnfs.Spec.Parameters.Server
		conn, err := dial(ctx, "tcp", server+":2049")
		defer func() {
			if conn != nil {
				conn.Close()
			}
		}()
		return err != nil
	case v1beta1.FallbackStrategyIfMountTargetUnhealthy:
		return cnfs.Status.Status == v1beta1.StatusUnavailable
	}
	return false
}

func (ns *nodeServer) fallbackCNFSAndRecord(ctx context.Context, req *csi.NodePublishVolumeRequest, cnfs *v1beta1.ContainerNetworkFileSystem) (*v1beta1.ContainerNetworkFileSystem, error) {
	oldName, newName := cnfs.Name, cnfs.Spec.Fallback.Name
	pod, err := utils.GetPodFromContextOrK8s(ctx, ns.config.KubeClient, req)
	if err != nil {
		return nil, err
	}
	fallbackCNFS, err := ns.config.CNFSGetter.GetCNFS(ctx, newName)
	if err != nil {
		return nil, err
	}

	switch cnfs.Spec.Fallback.Strategy {
	case v1beta1.FallbackStrategyAlways:
		ns.recorder.Eventf(pod, v1.EventTypeWarning, "CNFSFallback", cnfsAlwaysFallbackEventTmpl, oldName, newName)
	case v1beta1.FallbackStrategyIfConnectFailed:
		ns.recorder.Eventf(pod, v1.EventTypeWarning, "CNFSFallback", cnfsIfConnectFailedFallbackEventTmpl, oldName, newName)
	case v1beta1.FallbackStrategyIfMountTargetUnhealthy:
		ns.recorder.Eventf(pod, v1.EventTypeWarning, "CNFSFallback", cnfsIfMountTargetUnhealthyFallbackEventTmpl, oldName, newName)
	}
	return fallbackCNFS, nil
}

// /var/lib/kubelet/pods/5e03c7f7-2946-4ee1-ad77-2efbc4fdb16c/volumes/kubernetes.io~csi/nas-f5308354-725a-4fd3-b613-0f5b384bd00e/mount
func (ns *nodeServer) mountLosetupPv(mountPoint string, opt *Options, volumeID string) error {
	pathList := strings.Split(mountPoint, "/")
	if len(pathList) != 10 {
		return fmt.Errorf("mountLosetupPv: mountPoint format error, %s", mountPoint)
	}

	podID := pathList[5]
	pvName := pathList[8]

	// /mnt/nasplugin.alibabacloud.com/6c690876-74aa-46f6-a301-da7f4353665d/pv-losetup/
	nfsPath := filepath.Join(NasMntPoint, podID, pvName)
	if err := utils.CreateDest(nfsPath); err != nil {
		return fmt.Errorf("mountLosetupPv: create nfs mountPath error %s ", err.Error())
	}
	//mount nas to use losetup dev
	err := doMount(ns.mounter, opt, nfsPath, volumeID, podID, ns.config.AgentMode)
	if err != nil {
		return fmt.Errorf("mountLosetupPv: mount losetup volume failed: %s", err.Error())
	}

	lockFile := filepath.Join(nfsPath, LoopLockFile)
	if opt.LoopLock == "true" && ns.isLosetupUsed(lockFile, opt, volumeID) {
		return fmt.Errorf("mountLosetupPv: nfs losetup file is used by others %s", lockFile)
	}
	imgFile := filepath.Join(nfsPath, LoopImgFile)
	_, err = os.Stat(imgFile)
	if err != nil {
		if os.IsNotExist(err) && opt.LoopImageSize != 0 {
			if err := createLosetupPv(nfsPath, int64(opt.LoopImageSize)); err != nil {
				return fmt.Errorf("init loop image file: %w", err)
			}
			klog.Infof("created loop image file for %s, size: %d", pvName, opt.LoopImageSize)
		} else {
			return err
		}
	}
	failedFile := filepath.Join(nfsPath, Resize2fsFailedFilename)
	if utils.IsFileExisting(failedFile) {
		// path/to/whatever does not exist
		cmd := exec.Command("fsck", "-a", imgFile)
		err := cmd.Run()
		if err != nil {
			return fmt.Errorf("mountLosetupPv: mount nfs losetup error %s", err.Error())
		}
		err = os.Remove(failedFile)
		if err != nil {
			klog.Errorf("mountLosetupPv: failed to remove failed file: %v", err)
		}
	}
	err = ns.mounter.Mount(imgFile, mountPoint, "", []string{"loop"})
	if err != nil {
		return fmt.Errorf("mountLosetupPv: mount nfs losetup error %s", err.Error())
	}
	lockContent := ns.config.NodeName + ":" + ns.config.NodeIP
	if err := os.WriteFile(lockFile, ([]byte)(lockContent), 0644); err != nil {
		return err
	}
	return nil
}

func (ns *nodeServer) isLosetupUsed(lockFile string, opt *Options, volumeID string) bool {
	if !utils.IsFileExisting(lockFile) {
		return false
	}
	fileContent := utils.GetFileContent(lockFile)
	contentParts := strings.Split(fileContent, ":")
	if len(contentParts) != 2 || contentParts[0] == "" || contentParts[1] == "" {
		return true
	}

	oldNodeName := contentParts[0]
	oldNodeIP := contentParts[1]
	if ns.config.NodeName == oldNodeName {
		mounted, err := isLosetupMount(volumeID)
		if err != nil {
			klog.Errorf("can not determine whether %s losetup image used: %v", volumeID, err)
			return true
		}
		if !mounted {
			klog.Warningf("Lockfile(%s) exist, but Losetup image not mounted %s.", lockFile, opt.Path)
			return false
		}
		klog.Warningf("Lockfile(%s) exist, but Losetup image mounted %s.", lockFile, opt.Path)
		return true
	}

	stat, err := utils.Ping(oldNodeIP)
	if err != nil {
		klog.Warningf("Ping node %s, but get error: %s, consider as volume used", oldNodeIP, err.Error())
		return true
	}
	if stat.PacketLoss == 100 {
		klog.Warningf("Cannot connect to node %s, consider the node as shutdown(%s).", oldNodeIP, lockFile)
		return false
	}
	return true
}

func validateNodeUnpublishVolumeRequest(m mounter.Mounter, req *csi.NodeUnpublishVolumeRequest) error {
	valid, err := utils.ValidateMountTarget(m, req.GetTargetPath())
	if !valid {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	return nil
}

func (ns *nodeServer) NodeUnpublishVolume(ctx context.Context, req *csi.NodeUnpublishVolumeRequest) (*csi.NodeUnpublishVolumeResponse, error) {
	klog.Infof("NodeUnpublishVolume:: Starting umount nas volume %s with req: %+v", req.VolumeId, req)
	err := validateNodeUnpublishVolumeRequest(ns.mounter, req)
	if err != nil {
		return nil, err
	}

	targetPath := req.TargetPath
	if !ns.locks.TryAcquire(req.VolumeId) {
		return nil, status.Errorf(codes.Aborted, "There is already an operation for %s", req.VolumeId)
	}
	defer ns.locks.Release(req.VolumeId)

	if err := cleanupMountpoint(ns.mounter, targetPath); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to unmount %s: %v", targetPath, err)
	}
	klog.Infof("NodeUnpublishVolume: unmount volume on %s successfully", targetPath)
	// Nothing references this target's credential anymore; a later mount of the
	// same path belongs to another Pod and must exchange its own.
	if ns.rrsa != nil {
		ns.rrsa.forget(targetPath)
	}
	ns.installed.forget(targetPath)

	// always try to remove ../alibabacloudcsiplugin.json
	// TODO: remove csi 2.0 vol_data.json
	fileName := filepath.Join(targetPath, utils.CsiPluginRunTimeFlagFile)
	err = os.Remove(fileName)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, status.Errorf(codes.Internal, "NodeUnpublishVolume(runv): remove %s: %v", fileName, err)
		}
	} else {
		klog.Infof("NodeUnpublishVolume(runv): Remove runv file successful: %s", fileName)
	}
	// try to remove csi 3.0 file when featuregate is enabled
	if features.FunctionalMutableFeatureGate.Enabled(features.RundCSIProtocol3) {
		if err := directvolume.Remove(filepath.Dir(targetPath)); err != nil {
			klog.Errorf("NodeUnpublishVolume(rund3.0): Remove mount information to DirectVolume failed: %v", err)
			return nil, status.Error(codes.Internal, "NAS: failed to unmount volume in rund-csi 3.0")
		}
	}

	// when losetup enabled, try to cleanup mountpoint under /mnt/nasplugin.alibabacloud.com/
	if ns.config.EnableLosetup {
		if err := unmountLosetupPv(ns.mounter, targetPath); err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
	}
	return &csi.NodeUnpublishVolumeResponse{}, nil
}

func (ns *nodeServer) NodeExpandVolume(ctx context.Context, req *csi.NodeExpandVolumeRequest) (
	*csi.NodeExpandVolumeResponse, error) {
	klog.Infof("NodeExpandVolume: nas expand volume with %v", req)
	if ns.config.EnableLosetup {
		if err := ns.LosetupExpandVolume(req); err != nil {
			return nil, fmt.Errorf("NodeExpandVolume: error with %v", err)
		}
	}
	return &csi.NodeExpandVolumeResponse{}, nil
}

// LosetupExpandVolume tag
func (ns *nodeServer) LosetupExpandVolume(req *csi.NodeExpandVolumeRequest) error {
	pathList := strings.Split(req.VolumePath, "/")
	if len(pathList) != 10 {
		klog.Warningf("NodeExpandVolume: Mountpoint Format illegal, just skip expand %s", req.VolumePath)
		return nil
	}
	podID := pathList[5]
	pvName := pathList[8]

	// /mnt/nasplugin.alibabacloud.com/6c690876-74aa-46f6-a301-da7f4353665d/pv-losetup/
	nfsPath := filepath.Join(NasMntPoint, podID, pvName)
	imgFile := filepath.Join(nfsPath, LoopImgFile)
	if utils.IsFileExisting(imgFile) {
		volSizeBytes := req.GetCapacityRange().GetRequiredBytes()
		err := losetup.TruncateFile(imgFile, volSizeBytes)
		if err != nil {
			klog.Errorf("NodeExpandVolume: nas resize img file error %v", err)
			return fmt.Errorf("NodeExpandVolume: nas resize img file error, %v", err)
		}
		devices, err := losetup.List(losetup.WithAssociatedFile(imgFile))
		if err != nil {
			klog.Errorf("NodeExpandVolume: search losetup device error %v", err)
			return fmt.Errorf("NodeExpandVolume: search losetup device error, %v", err)
		}
		if len(devices) == 0 {
			return fmt.Errorf("Not found this losetup device %s", imgFile)
		}
		loopDev := devices[0].Name
		if err := losetup.Resize(loopDev); err != nil {
			klog.Errorf("NodeExpandVolume: resize device error %v", err)
			return fmt.Errorf("NodeExpandVolume: resize device file error, %v", err)
		}

		if err := exec.Command("resize2fs", loopDev).Run(); err != nil {
			klog.Errorf("NodeExpandVolume: resize filesystem error %v", err)
			failedFile := filepath.Join(nfsPath, Resize2fsFailedFilename)
			if !utils.IsFileExisting(failedFile) {
				// path/to/whatever does not exist
				if werr := os.WriteFile(failedFile, ([]byte)(""), 0644); werr != nil {
					return fmt.Errorf("NodeExpandVolume: write file err %s, resizefs err: %s", werr, err)
				}
			}
			return fmt.Errorf("NodeExpandVolume: resize filesystem error, %v", err)
		}
		klog.Infof("NodeExpandVolume, losetup volume expand successful %s to %d B", req.VolumeId, volSizeBytes)
	} else {
		klog.Infof("NodeExpandVolume, only support losetup nas pv type for volume expand %s", req.VolumeId)
	}
	return nil
}

// NodeGetCapabilities node get capability
func (ns *nodeServer) NodeGetCapabilities(ctx context.Context, req *csi.NodeGetCapabilitiesRequest) (*csi.NodeGetCapabilitiesResponse, error) {
	// currently there is a single NodeServer capability according to the spec
	nscap := &csi.NodeServiceCapability{
		Type: &csi.NodeServiceCapability_Rpc{
			Rpc: &csi.NodeServiceCapability_RPC{
				Type: csi.NodeServiceCapability_RPC_GET_VOLUME_STATS,
			},
		},
	}
	nscap2 := &csi.NodeServiceCapability{
		Type: &csi.NodeServiceCapability_Rpc{
			Rpc: &csi.NodeServiceCapability_RPC{
				Type: csi.NodeServiceCapability_RPC_EXPAND_VOLUME,
			},
		},
	}

	// Nas Metric enable config
	nodeSvcCap := []*csi.NodeServiceCapability{nscap2}
	if ns.config.EnableVolumeStats {
		nodeSvcCap = []*csi.NodeServiceCapability{nscap, nscap2}
	}

	return &csi.NodeGetCapabilitiesResponse{
		Capabilities: nodeSvcCap,
	}, nil
}
