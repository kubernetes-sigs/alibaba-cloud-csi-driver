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
	"testing"

	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/interceptors"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/jwtauth"
	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	mountutils "k8s.io/mount-utils"
)

func TestParseMountFlags(t *testing.T) {
	tests := []struct {
		name         string
		mntOptions   []string
		wantVers     string
		wantAkID     string
		wantAkSecret string
		wantOptions  []string
	}{
		{
			"vers=3.0 normalized to 3",
			[]string{"mnt=/test", "vers=3.0"},
			"3", "", "", []string{"mnt=/test"},
		},
		{
			"vers=4.1 not normalized",
			[]string{"mnt=/test", "vers=4.1"},
			"4.1", "", "", []string{"mnt=/test"},
		},
		{
			"no vers",
			[]string{"mnt=/test", "a=b", "c=d"},
			"", "", "", []string{"mnt=/test", "a=b", "c=d"},
		},
		{
			"access_key_id and access_key_secret extracted",
			[]string{"mnt=/test", "access_key_id=myak", "access_key_secret=mysk", "vers=3"},
			"3", "myak", "mysk", []string{"mnt=/test"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotVers, gotAkID, gotAkSecret, gotOptions := ParseMountFlags(tt.mntOptions)
			assert.Equal(t, tt.wantVers, gotVers)
			assert.Equal(t, tt.wantAkID, gotAkID)
			assert.Equal(t, tt.wantAkSecret, gotAkSecret)
			assert.Equal(t, tt.wantOptions, gotOptions)
		})
	}
}

func Test_addTLSMountOptions(t *testing.T) {
	type args struct {
		baseOptions []string
	}
	tests := []struct {
		name string
		args args
		want []string
	}{
		{
			"already set tls",
			args{[]string{"vers=3", "tls"}},
			[]string{"vers=3", "tls"},
		},
		{
			"tls not set",
			args{[]string{"vers=3", "nolock"}},
			[]string{"vers=3", "nolock", "tls"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, addTLSMountOptions(tt.args.baseOptions))
		})
	}
}

func TestGetMountRootAndRelPath(t *testing.T) {
	tests := []struct {
		name             string
		mountFsType      string
		opt              *Options
		expectedRootPath string
		expectedRelpath  string
	}{
		{
			name: "nil options",
		},
		{
			name:             "general nas",
			mountFsType:      "nfs",
			opt:              &Options{FSType: "general", Path: "/test", Server: "test-server"},
			expectedRootPath: "test-server:/",
			expectedRelpath:  "test",
		},
		{
			name:             "extreme nas with share-prefixed path",
			mountFsType:      "nfs",
			opt:              &Options{FSType: "extreme", Path: "/share/test", Server: "test-server"},
			expectedRootPath: "test-server:/",
			expectedRelpath:  "test",
		},
		{
			name:             "extreme nas with plain path",
			mountFsType:      "nfs",
			opt:              &Options{FSType: "extreme", Path: "/test", Server: "test-server"},
			expectedRootPath: "test-server:/",
			expectedRelpath:  "test",
		},
		{
			name:             "cpfs with share-prefixed path",
			mountFsType:      "cpfs-nfs",
			opt:              &Options{FSType: "cpfs", Path: "/share/test", Server: "test-server"},
			expectedRootPath: "test-server:/share",
			expectedRelpath:  "test",
		},
		{
			name:             "cpfs with root path",
			mountFsType:      "cpfs-nfs",
			opt:              &Options{FSType: "cpfs", Path: "/", Server: "test-server"},
			expectedRootPath: "",
			expectedRelpath:  "",
		},
		{
			name:             "cpfs with plain path",
			mountFsType:      "cpfs-nfs",
			opt:              &Options{FSType: "cpfs", Path: "/test", Server: "test-server"},
			expectedRootPath: "",
			expectedRelpath:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actualRootPath, actualRelpath := getMountRootAndRelPath(tt.mountFsType, tt.opt)
			assert.Equal(t, tt.expectedRootPath, actualRootPath)
			assert.Equal(t, tt.expectedRelpath, actualRelpath)
		})
	}
}

func TestIsSubDir(t *testing.T) {
	tests := []struct {
		name            string
		parent          string
		child           string
		expected        bool
		expectedRelPath string
	}{
		{
			name:            "child is subdir of parent",
			parent:          "/parent",
			child:           "/parent/child",
			expected:        true,
			expectedRelPath: "child",
		},
		{
			name:            "child is subdir of parent with trailing slash",
			parent:          "/parent/",
			child:           "/parent/child",
			expected:        true,
			expectedRelPath: "child",
		},
		{
			name:            "child is not subdir of parent",
			parent:          "/parent",
			child:           "/child",
			expected:        false,
			expectedRelPath: "",
		},
		{
			name:            "parent equals child",
			parent:          "/parent",
			child:           "/parent",
			expected:        false,
			expectedRelPath: "",
		},
		{
			name:            "parent and child has the same prefix",
			parent:          "/parent",
			child:           "/parent-child",
			expected:        false,
			expectedRelPath: "",
		},
		{
			name:            "parent equals child with trailing slash",
			parent:          "/parent/",
			child:           "/parent",
			expected:        false,
			expectedRelPath: "",
		},
		{
			name:            "child with relative path",
			parent:          "/parent",
			child:           "parent",
			expected:        false,
			expectedRelPath: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actualRelpath, actual := extractSubDir(tt.parent, tt.child)
			assert.Equal(t, tt.expected, actual)
			assert.Equal(t, tt.expectedRelPath, actualRelpath)
		})
	}
}

type recordingMounter struct {
	mountutils.FakeMounter
	lastOp *mounter.MountOperation
}

func (m *recordingMounter) ExtendedMount(_ context.Context, op *mounter.MountOperation) error {
	m.lastOp = op
	return nil
}

func TestDoMount_AccesspointWithAkSkFromMountOptions(t *testing.T) {
	m := &recordingMounter{}
	opt := &Options{
		Accesspoint:   "ap-xxx.nas.aliyuncs.com",
		Path:          "/",
		Vers:          "3",
		Options:       []string{"nolock"},
		MountProtocol: MountProtocolNFS,
		stsCredential: stsCredential{AkID: "test-ak-id", AkSecret: "test-ak-secret"},
	}
	err := doMount(m, opt, "/mnt/target", "vol-123", "pod-uid", false)
	assert.NoError(t, err)

	assert.Equal(t, "ap-xxx.nas.aliyuncs.com:/", m.lastOp.Source)
	assert.Equal(t, "alinas", m.lastOp.FsType)
	assert.Equal(t, "test-ak-id", m.lastOp.Secrets[interceptors.SecretKeyAccessKeyID])
	assert.Equal(t, "test-ak-secret", m.lastOp.Secrets[interceptors.SecretKeyAccessKeySecret])
	assert.Contains(t, m.lastOp.Options, "tls")
}

func TestDoMountForwardsJWTAuthOptionsFromVolumeContext(t *testing.T) {
	m := &recordingMounter{}
	opt := &Options{
		Accesspoint:             "ap-xxx.nas.aliyuncs.com",
		Path:                    "/",
		Vers:                    "3",
		Options:                 []string{"nolock", "tls"},
		MountProtocol:           MountProtocolNFS,
		AuthType:                "agent-identity",
		SandboxId:               "sandbox-abc",
		SandboxCredProviderName: "nasfs-read-write",
	}
	err := doMount(m, opt, "/mnt/target", "vol-123", "pod-uid", false)
	assert.NoError(t, err)

	assert.Contains(t, m.lastOp.Options, "authType=agent-identity")
	assert.Contains(t, m.lastOp.Options, "sandboxId=sandbox-abc")
	assert.Contains(t, m.lastOp.Options, "sandboxCredProviderName=nasfs-read-write")
}

func TestAppendJWTAuthOptions(t *testing.T) {
	tests := []struct {
		name    string
		options []string
		opt     *Options
		want    []string
	}{
		{
			name:    "all empty, nothing appended",
			options: []string{"nolock", "tls"},
			opt:     &Options{},
			want:    []string{"nolock", "tls"},
		},
		{
			name:    "append all jwtauth options",
			options: []string{"tls"},
			opt: &Options{
				AuthType:                "agent-identity",
				SandboxId:               "sb-1",
				SandboxCredProviderName: "cp-1",
			},
			want: []string{"tls", "authType=agent-identity", "sandboxId=sb-1", "sandboxCredProviderName=cp-1"},
		},
		{
			name:    "non agent-identity: sandboxId and authType not injected",
			options: []string{"tls"},
			opt: &Options{
				AuthType:                "",
				SandboxId:               "sb-1",
				SandboxCredProviderName: "cp-1",
			},
			want: []string{"tls"},
		},
		{
			name:    "explicit non agent-identity authType: sandboxId not injected",
			options: []string{"tls"},
			opt: &Options{
				AuthType:                "access-key",
				SandboxId:               "sb-1",
				SandboxCredProviderName: "cp-1",
			},
			want: []string{"tls"},
		},
		{
			name:    "do not overwrite key already present in options",
			options: []string{"authType=preset"},
			opt:     &Options{AuthType: "agent-identity"},
			want:    []string{"authType=preset"},
		},
		{
			name:    "do not overwrite key present in comma-joined option",
			options: []string{"tls,authType=preset"},
			opt:     &Options{AuthType: "agent-identity"},
			want:    []string{"tls,authType=preset"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := appendJWTAuthOptions(tt.options, tt.opt)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPrepareRefreshMatchesTheMount(t *testing.T) {
	cred := stsCredential{AkID: "ak", AkSecret: "sk", SecurityToken: "token"}
	tests := []struct {
		name       string
		opt        *Options
		wantFsType string
	}{
		{
			name:       "accesspoint mounts through alinas",
			opt:        &Options{Accesspoint: "ap-xxx.nas.aliyuncs.com", Path: "/", Vers: "3", MountProtocol: MountProtocolNFS, stsCredential: cred},
			wantFsType: "alinas",
		},
		{
			name:       "plain NAS keeps its protocol",
			opt:        &Options{Server: "xxx.nas.aliyuncs.com", Path: "/", Vers: "3", MountProtocol: MountProtocolNFS},
			wantFsType: MountProtocolNFS,
		},
		{
			name:       "EFC client mounts through alinas",
			opt:        &Options{Server: "xxx.cpfs.nas.aliyuncs.com", Path: "/", FSType: "cpfs", ClientType: EFCClient, MountProtocol: MountProtocolEFC},
			wantFsType: "alinas",
		},
		{
			name:       "native cpfs client",
			opt:        &Options{Server: "xxx.cpfs.aliyuncs.com", Path: "/", FSType: "cpfs", ClientType: NativeClient},
			wantFsType: "cpfs",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mountOp, _, err := prepareMount(tt.opt, "/target", "vol-123", "pod-uid", false)
			require.NoError(t, err)
			refreshOp, err := prepareRefresh(tt.opt, "/target", "vol-123", false)
			require.NoError(t, err)

			assert.Equal(t, tt.wantFsType, mountOp.FsType)
			assert.Equal(t, mountOp.FsType, refreshOp.FsType)
			assert.Equal(t, mountOp.Secrets, refreshOp.Secrets)
			assert.Equal(t, mountOp.Target, refreshOp.Target)
		})
	}
}

func TestPrepareMountEFCFallback(t *testing.T) {
	tests := []struct {
		name       string
		opt        *Options
		wantFsType string
		wantErr    bool
	}{
		{
			name:    "efc with NAS server is rejected",
			opt:     &Options{Server: "xxx.nas.aliyuncs.com", Path: "/", MountProtocol: MountProtocolEFC},
			wantErr: true,
		},
		{
			name:    "efc with unrecognized cpfs 2.0 server is rejected",
			opt:     &Options{Server: "xxx.cpfs.nas.aliyuncs.com", Path: "/", MountProtocol: MountProtocolEFC},
			wantErr: true,
		},
		{
			name:       "efc with CPFS server mounts through alinas",
			opt:        &Options{Server: "cpfs-xxx-000001.cn-hangzhou.cpfs.aliyuncs.com", Path: "/", MountProtocol: MountProtocolEFC},
			wantFsType: "alinas",
		},
		{
			name:       "efc with explicit fileSystemType mounts through alinas",
			opt:        &Options{Server: "xxx.example.com", Path: "/", FSType: "cpfs", MountProtocol: MountProtocolEFC},
			wantFsType: "alinas",
		},
		{
			name:       "nfs protocol keeps fallback fstype",
			opt:        &Options{Server: "xxx.nas.aliyuncs.com", Path: "/", Vers: "3", MountProtocol: MountProtocolNFS},
			wantFsType: MountProtocolNFS,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			op, _, err := prepareMount(tt.opt, "/target", "vol-123", "pod-uid", false)
			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, codes.InvalidArgument, status.Code(err))
				assert.Nil(t, op)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantFsType, op.FsType)
		})
	}
}

func TestSubstrateAuthOptionsRequireVolumeContextMarker(t *testing.T) {
	for _, mode := range []string{"", "false", "true"} {
		t.Run(mode, func(t *testing.T) {
			opt, _, err := parseVolumeContext(map[string]string{
				"csi.alibabacloud.com/substrate-mode": mode,
				"csi.storage.k8s.io/pod.uid":          "actor-uid",
				"authType":                            "agent-identity",
				"sandboxCredProviderName":             "nas-provider",
				"unrelated":                           "must-not-be-forwarded",
			})
			if !assert.NoError(t, err) {
				return
			}
			got := appendJWTAuthOptions([]string{"tls,csi.alibabacloud.com/substrate-mode=true"}, opt)
			want := []string{"tls", "authType=agent-identity", "sandboxCredProviderName=nas-provider"}
			if mode == "true" {
				want = []string{"tls", "authType=agent-identity", "sandboxId=actor-uid", "sandboxCredProviderName=nas-provider", "csi.alibabacloud.com/substrate-mode=true"}
			}
			assert.Equal(t, want, got)
		})
	}
}

func TestPrepareRefreshRejectsWhatWouldNotMount(t *testing.T) {
	_, err := prepareRefresh(&Options{ClientType: NativeClient, FSType: "standard"}, "/target", "vol-123", false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Native Client don't support this storage type")
}

func TestPrepareMountForwardsSTSCredential(t *testing.T) {
	base := func() *Options {
		return &Options{Accesspoint: "ap-xxx.nas.aliyuncs.com", Path: "/", Vers: "3", MountProtocol: MountProtocolNFS}
	}

	opt := base()
	opt.AkID, opt.AkSecret, opt.SecurityToken = "STS.ak", "sk", "token"
	op, _, err := prepareMount(opt, "/mnt/target", "vol-123", "pod-uid", false)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		interceptors.SecretKeyAccessKeyID:     "STS.ak",
		interceptors.SecretKeyAccessKeySecret: "sk",
		interceptors.SecretKeySecurityToken:   "token",
	}, op.Secrets)

	opt = base()
	opt.SecurityToken = "token"
	op, _, err = prepareMount(opt, "/mnt/target", "vol-123", "pod-uid", false)
	require.NoError(t, err)
	assert.Empty(t, op.Secrets, "a token without an access key must not reach mount.alinas")
}

func TestSubstrateAuthUsesEffectiveMountAuthType(t *testing.T) {
	for _, tc := range []struct {
		name            string
		mountOptions    []string
		contextAuthType string
		wantSubstrate   bool
	}{
		{"auth supplied by mount options", []string{"tls,authType=agent-identity"}, "", true},
		{"mount options override context auth", []string{"authType=agent-identity"}, "workrole", true},
		{"legacy mount auth remains legacy", []string{"authType=workrole"}, "agent-identity", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			options := appendJWTAuthOptions(tc.mountOptions, &Options{
				SubstrateMode:           true,
				AuthType:                tc.contextAuthType,
				SandboxId:               "actor-uid",
				SandboxCredProviderName: "nas-provider",
			})
			resolved := jwtauth.ResolveOpts(mounterutils.IndexMountOptions(options))
			assert.Equal(t, tc.wantSubstrate, resolved.SubstrateMode)
		})
	}
}
