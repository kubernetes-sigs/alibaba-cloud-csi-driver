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
	"reflect"
	"strconv"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cloud/metadata"
	cnfsv1beta1 "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cnfs/v1beta1"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/features"
	fpm "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/fuse_pod_manager"
	ossfpm "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/fuse_pod_manager/oss"
	_ "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/fuse_pod_manager/oss/ossfs"
	_ "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/fuse_pod_manager/oss/ossfs2"
	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
)

type fakeCNFSGetter struct {
	cnfs *cnfsv1beta1.ContainerNetworkFileSystem
	err  error
}

func (f *fakeCNFSGetter) GetCNFS(ctx context.Context, name string) (*cnfsv1beta1.ContainerNetworkFileSystem, error) {
	return f.cnfs, f.err
}

var m = &metadata.FakeProvider{
	Values: map[metadata.MetadataKey]string{
		metadata.RegionID:    "cn-beijing",
		metadata.RAMRoleName: "worker-role",
	},
}

func mustParseOptions(t *testing.T, volOptions, secrets map[string]string, volCaps []*csi.VolumeCapability,
	reqName string, onNode bool, provider metadata.MetadataProvider) *ossfpm.Options {
	t.Helper()
	// Default test assumption: node kernel supports recovery. Tests that need to
	// exercise the unsupported-kernel fallback path must call parseOptions directly.
	opts, err := parseOptions(context.Background(), nil, volOptions, secrets, volCaps, reqName, onNode, true, provider)
	require.NoError(t, err)
	return opts
}

func mustParseOptionsWithCNFS(t *testing.T, getter cnfsv1beta1.CNFSGetter, volOptions, secrets map[string]string, volCaps []*csi.VolumeCapability,
	reqName string, onNode bool, provider metadata.MetadataProvider) *ossfpm.Options {
	t.Helper()
	opts, err := parseOptions(context.Background(), getter, volOptions, secrets, volCaps, reqName, onNode, true, provider)
	require.NoError(t, err)
	return opts
}

func parseOptionsWithCNFSError(getter cnfsv1beta1.CNFSGetter, volOptions, secrets map[string]string, volCaps []*csi.VolumeCapability,
	reqName string, onNode bool, provider metadata.MetadataProvider) (*ossfpm.Options, error) {
	return parseOptions(context.Background(), getter, volOptions, secrets, volCaps, reqName, onNode, true, provider)
}

func TestParseCredentialsFromSecret(t *testing.T) {
	tests := []struct {
		name                string
		secrets             map[string]string
		expectedAccessKey   ossfpm.AccessKey
		expectedTokenSecret ossfpm.TokenSecret
	}{
		{
			name: "Case 1: Legacy keys (AkID and AkSecret) have valid values",
			secrets: map[string]string{
				AkID:     " validAkID ",
				AkSecret: " validAkSecret ",
			},
			expectedAccessKey: ossfpm.AccessKey{
				AkID:     "validAkID",
				AkSecret: "validAkSecret",
			},
			expectedTokenSecret: ossfpm.TokenSecret{},
		},
		{
			name: "Case 2: Legacy keys empty, standard keys (AccessKeyId, AccessKeySecret) have valid values",
			secrets: map[string]string{
				AkID:              "",
				AkSecret:          "",
				"AccessKeyId":     " validAccessKeyID ",
				"AccessKeySecret": " validAccessKeySecret ",
			},
			expectedAccessKey: ossfpm.AccessKey{
				AkID:     "validAccessKeyID",
				AkSecret: "validAccessKeySecret",
			},
			expectedTokenSecret: ossfpm.TokenSecret{},
		},
		{
			name: "Case 3: Legacy AkSecret set, standard keys ignored",
			secrets: map[string]string{
				AkID:              "",
				AkSecret:          "AkSecret",
				"AccessKeyId":     " validAccessKeyID ",
				"AccessKeySecret": " validAccessKeySecret ",
			},
			expectedAccessKey:   ossfpm.AccessKey{},
			expectedTokenSecret: ossfpm.TokenSecret{},
		},
		{
			name: "Case 4: Legacy keys set, standard keys ignored (priority test)",
			secrets: map[string]string{
				AkID:              "AkID",
				AkSecret:          "AkSecret",
				"AccessKeyId":     " validAccessKeyID ",
				"AccessKeySecret": " validAccessKeySecret ",
			},
			expectedAccessKey: ossfpm.AccessKey{
				AkID:     "AkID",
				AkSecret: "AkSecret",
			},
			expectedTokenSecret: ossfpm.TokenSecret{},
		},
		{
			name: "Case 5: All keys have empty values",
			secrets: map[string]string{
				AkID:              "",
				AkSecret:          "",
				"AccessKeyId":     "",
				"AccessKeySecret": "",
			},
			expectedAccessKey:   ossfpm.AccessKey{},
			expectedTokenSecret: ossfpm.TokenSecret{},
		},
		{
			name: "Case 6: Standard keys with case-insensitive matching",
			secrets: map[string]string{
				"accesskeyid":     " validAccessKeyID ",
				"ACCESSKEYSECRET": " validAccessKeySecret ",
			},
			expectedAccessKey: ossfpm.AccessKey{
				AkID:     "validAccessKeyID",
				AkSecret: "validAccessKeySecret",
			},
			expectedTokenSecret: ossfpm.TokenSecret{},
		},
		{
			name: "Case 7: Standard keys with SecurityToken and Expiration",
			secrets: map[string]string{
				"AccessKeyId":     " validAccessKeyID ",
				"AccessKeySecret": " validAccessKeySecret ",
				"SecurityToken":   " validToken ",
				"Expiration":      " 2024-01-01T00:00:00Z ",
			},
			expectedAccessKey: ossfpm.AccessKey{},
			expectedTokenSecret: ossfpm.TokenSecret{
				AccessKeyId:     "validAccessKeyID",
				AccessKeySecret: "validAccessKeySecret",
				SecurityToken:   "validToken",
				Expiration:      "2024-01-01T00:00:00Z",
			},
		},
		{
			name: "Case 8: Standard keys with case-insensitive SecurityToken and Expiration",
			secrets: map[string]string{
				"accesskeyid":     " validAccessKeyID ",
				"accesskeysecret": " validAccessKeySecret ",
				"securitytoken":   " validToken ",
				"expiration":      " 2024-01-01T00:00:00Z ",
			},
			expectedAccessKey: ossfpm.AccessKey{},
			expectedTokenSecret: ossfpm.TokenSecret{
				AccessKeyId:     "validAccessKeyID",
				AccessKeySecret: "validAccessKeySecret",
				SecurityToken:   "validToken",
				Expiration:      "2024-01-01T00:00:00Z",
			},
		},
		{
			name: "Case 9: Legacy keys set, standard SecurityToken and Expiration ignored",
			secrets: map[string]string{
				AkID:            "AkID",
				AkSecret:        "AkSecret",
				"SecurityToken": " validToken ",
				"Expiration":    " 2024-01-01T00:00:00Z ",
			},
			expectedAccessKey: ossfpm.AccessKey{
				AkID:     "AkID",
				AkSecret: "AkSecret",
			},
			expectedTokenSecret: ossfpm.TokenSecret{},
		},
		{
			name: "Case 10: Only SecurityToken and Expiration (no access keys)",
			secrets: map[string]string{
				"SecurityToken": " validToken ",
				"Expiration":    " 2024-01-01T00:00:00Z ",
			},
			expectedAccessKey:   ossfpm.AccessKey{},
			expectedTokenSecret: ossfpm.TokenSecret{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accessKey, tokenSecret := parseCredentialsFromSecret(tt.secrets)
			assert.Equal(t, tt.expectedAccessKey, accessKey)
			assert.Equal(t, tt.expectedTokenSecret, tokenSecret)
		})
	}
}

func TestParseOptions_credentialsCompatibility(t *testing.T) {
	tests := []struct {
		name     string
		options  map[string]string
		secrets  map[string]string
		akID     string
		akSecret string
	}{
		{
			name: "allows obtaining the credentials with the former way",
			secrets: map[string]string{
				AkID:     "validAkID",
				AkSecret: "validAkSecret",
			},
			akID:     "validAkID",
			akSecret: "validAkSecret",
		},
		{
			name: "allows the secret is empty",
		},
		{
			name: "prioritizes obtaining the credentials with the former way",
			secrets: map[string]string{
				AkID:              "validAkID",
				AkSecret:          "validAkSecret",
				"AccessKeyId":     "validAccessKeyID",
				"AccessKeySecret": "validAccessKeySecret",
			},
			akID:     "validAkID",
			akSecret: "validAkSecret",
		},
		{
			name: "allows obtaining the credentials with the latter way",
			secrets: map[string]string{
				"AccessKeyId":     "validAccessKeyID",
				"AccessKeySecret": "validAccessKeySecret",
			},
			akID:     "validAccessKeyID",
			akSecret: "validAccessKeySecret",
		},
		{
			name: "ignore invalid credentials",
			secrets: map[string]string{
				AkID:              "validAkID",
				"AccessKeySecret": "validAccessKeySecret",
			},
			akID:     "",
			akSecret: "",
		},
		{
			name: "options overwrite the credentials",
			secrets: map[string]string{
				AkID:              "validAkID",
				AkSecret:          "validAkSecret",
				"AccessKeyId":     "validAccessKeyID",
				"AccessKeySecret": "validAccessKeySecret",
			},
			options: map[string]string{
				AkID:     "optionsAkID",
				AkSecret: "optionsAkSecret",
			},
			akID:     "optionsAkID",
			akSecret: "optionsAkSecret",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotOptions := mustParseOptions(t, tt.options,
				tt.secrets, []*csi.VolumeCapability{},
				"", false, m)
			assert.Equal(t, tt.akID, gotOptions.AkID)
			assert.Equal(t, tt.akSecret, gotOptions.AkSecret)
		})
	}
}

func Test_parseOptions(t *testing.T) {
	t.Setenv("ALIBABA_CLOUD_NETWORK_TYPE", "vpc")

	var expectedOptions, gotOptions *ossfpm.Options
	// CreateVolume
	testCVReq := csi.CreateVolumeRequest{
		Parameters: map[string]string{
			"bucket":     "test-bucket",
			"url":        "oss-cn-hangzhou.aliyuncs.com",
			"volumeAs":   "subpath",
			"metricsTop": "20",
		},
		Secrets: map[string]string{
			AkID:     "test-akid",
			AkSecret: "test-aksecret",
		},
		VolumeCapabilities: []*csi.VolumeCapability{
			{
				AccessMode: &csi.VolumeCapability_AccessMode{
					Mode: csi.VolumeCapability_AccessMode_MULTI_NODE_MULTI_WRITER,
				},
			},
		},
	}
	expectedOptions = &ossfpm.Options{
		Bucket: "test-bucket",
		URL:    "https://oss-cn-hangzhou.aliyuncs.com",
		AccessKey: ossfpm.AccessKey{
			AkID:     "test-akid",
			AkSecret: "test-aksecret",
		},
		FuseType:      "ossfs",
		Path:          "/volume-id",
		UseSharedPath: true,
		MetricsTop:    "20",
	}
	gotOptions = mustParseOptions(t, testCVReq.GetParameters(),
		testCVReq.GetSecrets(), testCVReq.GetVolumeCapabilities(), "volume-id", false, m)
	assert.Equal(t, expectedOptions, gotOptions)

	// test STS.Token in secret
	options := map[string]string{
		"bucket": "test-bucket",
		"url":    "oss-cn-hangzhou.aliyuncs.com",
	}
	Secrets := map[string]string{
		mounterutils.KeyAccessKeyId:     "test-akid",
		mounterutils.KeyAccessKeySecret: "test-aksecret",
		mounterutils.KeySecurityToken:   "test-token",
		mounterutils.KeyExpiration:      "2024-01-01T00:00:00Z",
	}
	expectedOptions = &ossfpm.Options{
		Bucket: "test-bucket",
		URL:    "https://oss-cn-hangzhou.aliyuncs.com",
		TokenSecret: ossfpm.TokenSecret{
			AccessKeyId:     "test-akid",
			AccessKeySecret: "test-aksecret",
			SecurityToken:   "test-token",
			Expiration:      "2024-01-01T00:00:00Z",
		},
		Path:          "/",
		FuseType:      "ossfs",
		UseSharedPath: true,
	}
	gotOptions = mustParseOptions(t, options, Secrets, nil, "volume-id", false, m)
	assert.Equal(t, expectedOptions, gotOptions)

	// ControllerPublishVolume
	testCPVReq := csi.ControllerPublishVolumeRequest{
		VolumeContext: map[string]string{
			"bucket":        "test-bucket",
			"url":           "http://oss-cn-beijing.aliyuncs.com",
			"path":          "/test",
			"otheropts":     "-o max_stat_cache_size=0 -o allow_other",
			"akid":          "test-akid",
			"aksecret":      "test-aksecret",
			"useSharedPath": "invalid",
			"fuseType":      "Ossfs",
		},
		Readonly: false,
		Secrets:  nil,
		VolumeCapability: &csi.VolumeCapability{
			AccessMode: &csi.VolumeCapability_AccessMode{
				Mode: csi.VolumeCapability_AccessMode_MULTI_NODE_READER_ONLY,
			},
		},
	}
	expectedOptions = &ossfpm.Options{
		Bucket:    "test-bucket",
		URL:       "http://oss-cn-beijing-internal.aliyuncs.com",
		OtherOpts: "-o max_stat_cache_size=0 -o allow_other",
		AccessKey: ossfpm.AccessKey{
			AkID:     "test-akid",
			AkSecret: "test-aksecret",
		},
		UseSharedPath: true,
		FuseType:      "ossfs",
		Path:          "/test",
		ReadOnly:      true,
	}
	gotOptions = mustParseOptions(t, testCPVReq.GetVolumeContext(),
		testCPVReq.GetSecrets(), []*csi.VolumeCapability{testCPVReq.GetVolumeCapability()},
		"", false, m)
	assert.Equal(t, expectedOptions, gotOptions)

	// NodePublishVolume
	testNPReq := csi.NodePublishVolumeRequest{
		VolumeContext: map[string]string{
			"bucket":        "test-bucket",
			"url":           "oss-cn-beijing.aliyuncs.com",
			"otheropts":     "-o max_stat_cache_size=0 -o allow_other",
			"authType":      "RRSA",
			"UseSharedPath": "false",
		},
		VolumeCapability: &csi.VolumeCapability{
			AccessMode: &csi.VolumeCapability_AccessMode{
				Mode: csi.VolumeCapability_AccessMode_MULTI_NODE_MULTI_WRITER,
			},
			AccessType: &csi.VolumeCapability_Mount{
				Mount: &csi.VolumeCapability_MountVolume{
					FsType:     "ossfs2",
					MountFlags: []string{"-o max_stat_cache_size=0 -o allow_other"},
				},
			},
		},
		Readonly: true,
	}
	expectedOptions = &ossfpm.Options{
		Bucket:        "test-bucket",
		URL:           "http://oss-cn-beijing-internal.aliyuncs.com",
		OtherOpts:     "-o max_stat_cache_size=0 -o allow_other",
		AuthType:      "rrsa",
		FuseType:      "ossfs2",
		Path:          "/",
		ReadOnly:      false, // per-pod readOnly deferred to effectiveReadOnly in NodePublishVolume
		UseSharedPath: false,
	}
	gotOptions = mustParseOptions(t, testNPReq.GetVolumeContext(),
		testNPReq.GetSecrets(), []*csi.VolumeCapability{testNPReq.GetVolumeCapability()},
		"", true, m)
	assert.Equal(t, expectedOptions, gotOptions)

	// test authtype
	options = map[string]string{
		"url": "oss-cn-beijing.aliyuncs.com",
	}
	t.Setenv("ACCESS_KEY_ID", "test-akid")
	t.Setenv("ACCESS_KEY_SECRET", "test-aksecret")
	gotOptions = mustParseOptions(t, options, nil, nil, "", true, m)
	expectedOptions = &ossfpm.Options{
		AccessKey: ossfpm.AccessKey{
			AkID:     "test-akid",
			AkSecret: "test-aksecret",
		},
		FuseType:      "ossfs",
		Path:          "/",
		UseSharedPath: true,
		ReadOnly:      false,
		URL:           "http://oss-cn-beijing-internal.aliyuncs.com",
	}
	assert.Equal(t, expectedOptions, gotOptions)

	options = map[string]string{
		"authType": "sts",
		"roleName": "test-rolename",
		"url":      "oss-cn-beijing.aliyuncs.com",
	}
	gotOptions = mustParseOptions(t, options, nil, nil, "", true, m)
	expectedOptions = &ossfpm.Options{
		AuthType:      ossfpm.AuthTypeSTS,
		FuseType:      "ossfs",
		Path:          "/",
		UseSharedPath: true,
		ReadOnly:      false,
		RoleName:      "test-rolename",
		URL:           "http://oss-cn-beijing-internal.aliyuncs.com",
	}
	assert.Equal(t, expectedOptions, gotOptions)

	// Auto RoleName
	options = map[string]string{
		"authType": "sts",
		"url":      "oss-cn-beijing.aliyuncs.com",
	}
	gotOptions = mustParseOptions(t, options, nil, nil, "", true, m)
	expectedOptions = &ossfpm.Options{
		AuthType:      ossfpm.AuthTypeSTS,
		FuseType:      "ossfs",
		Path:          "/",
		UseSharedPath: true,
		ReadOnly:      false,
		RoleName:      "worker-role",
		URL:           "http://oss-cn-beijing-internal.aliyuncs.com",
	}
	assert.Equal(t, expectedOptions, gotOptions)

	// test region parameter
	options = map[string]string{
		"url":        "oss-cn-beijing.aliyuncs.com",
		"region":     "cn-shanghai",
		"sigVersion": "v4",
	}
	gotOptions = mustParseOptions(t, options, nil, nil, "", true, m)
	expectedOptions = &ossfpm.Options{
		AccessKey: ossfpm.AccessKey{
			AkID:     "test-akid",
			AkSecret: "test-aksecret",
		},
		FuseType:      "ossfs",
		Path:          "/",
		UseSharedPath: true,
		Region:        "cn-shanghai",
		SigVersion:    "v4",
		URL:           "http://oss-cn-beijing-internal.aliyuncs.com",
	}
	assert.Equal(t, expectedOptions, gotOptions)
}

func Test_parseOtherOpts(t *testing.T) {
	type args struct {
		otherOpts string
	}
	tests := []struct {
		name             string
		args             args
		wantMountOptions []string
		wantErr          bool
	}{
		{
			"normal",
			args{"-o max_stat_cache_size=0 -o allow_other"},
			[]string{"max_stat_cache_size=0", "allow_other"},
			false,
		},
		{
			"empty",
			args{""},
			nil,
			false,
		},
		{
			"spaces",
			args{"	 "},
			nil,
			false,
		},
		{
			"merged -o",
			args{"-omax_stat_cache_size=0 -o allow_other"},
			[]string{"max_stat_cache_size=0", "allow_other"},
			false,
		},
		{
			"missing -o",
			args{"-omax_stat_cache_size=0 allow_other"},
			nil,
			true,
		},
		{
			"concatenated options with ,",
			args{"-omax_stat_cache_size=0 -o allow_other -o gid=1000,uid=1000"},
			[]string{"max_stat_cache_size=0", "allow_other", "gid=1000", "uid=1000"},
			false,
		},
		{
			"merged -o and concatenated options with ,",
			args{"-omax_stat_cache_size=0 -o allow_other -ogid=1000,uid=1000"},
			[]string{"max_stat_cache_size=0", "allow_other", "gid=1000", "uid=1000"},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotMountOptions, err := parseOtherOpts(tt.args.otherOpts)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseOtherOpts() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotMountOptions, tt.wantMountOptions) {
				t.Errorf("parseOtherOpts() = %v, want %v", gotMountOptions, tt.wantMountOptions)
			}
		})
	}
}

func Test_parseVolumeAsOptions(t *testing.T) {
	tests := []struct {
		name            string
		volOptions      map[string]string
		reqName         string
		wantPath        string
		wantBucketSpace string
	}{
		{
			name:       "default path",
			volOptions: map[string]string{},
			reqName:    "pv-a",
			wantPath:   "/",
		},
		{
			name: "explicit path",
			volOptions: map[string]string{
				"path": "/base",
			},
			reqName:  "pv-a",
			wantPath: "/base",
		},
		{
			name: "subpath uses reqName",
			volOptions: map[string]string{
				"path":     "/base",
				"volumeAs": "subpath",
			},
			reqName:  "pv-a",
			wantPath: "/base/pv-a",
		},
		{
			name: "subpath with empty reqName keeps base path",
			volOptions: map[string]string{
				"path":     "/base",
				"volumeAs": "subpath",
			},
			reqName:  "",
			wantPath: "/base",
		},
		{
			name: "bucketspace uses reqName as BucketSpace",
			volOptions: map[string]string{
				"volumeAs": "bucketspace",
			},
			reqName:         "pvc-12345",
			wantPath:        "/",
			wantBucketSpace: "pvc-12345",
		},
		{
			name: "bucketspace with explicit path",
			volOptions: map[string]string{
				"path":     "/data",
				"volumeAs": "bucketspace",
			},
			reqName:         "pvc-12345",
			wantPath:        "/data",
			wantBucketSpace: "pvc-12345",
		},
		{
			name: "bucketspace with empty reqName",
			volOptions: map[string]string{
				"volumeAs": "bucketspace",
			},
			reqName:         "",
			wantPath:        "/",
			wantBucketSpace: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotPath, gotBucketSpace := parseVolumeAsOptions(tt.volOptions, tt.reqName)
			assert.Equal(t, tt.wantPath, gotPath)
			assert.Equal(t, tt.wantBucketSpace, gotBucketSpace)
		})
	}
}

func Test_validateAgenticBucketOptions(t *testing.T) {
	tests := []struct {
		name    string
		opts    *ossfpm.Options
		wantErr string
	}{
		{
			name:    "all empty - valid",
			opts:    &ossfpm.Options{},
			wantErr: "",
		},
		{
			name: "only bucket - valid",
			opts: &ossfpm.Options{
				Bucket: "my-bucket",
			},
			wantErr: "",
		},
		{
			name: "agenticBucket + bucketSpace - valid",
			opts: &ossfpm.Options{
				AgenticBucket: "my-ab",
				BucketSpace:   "my-bs",
			},
			wantErr: "",
		},
		{
			name: "agenticBucket + bucketSpace + bucket - mutually exclusive",
			opts: &ossfpm.Options{
				AgenticBucket: "my-ab",
				BucketSpace:   "my-bs",
				Bucket:        "my-bucket",
			},
			wantErr: "mutually exclusive",
		},
		{
			name: "bucketSpace + bucket - mutually exclusive",
			opts: &ossfpm.Options{
				BucketSpace: "my-bs",
				Bucket:      "my-bucket",
			},
			wantErr: "mutually exclusive",
		},
		{
			name: "agenticBucket without bucketSpace or prefix - invalid",
			opts: &ossfpm.Options{
				AgenticBucket: "my-ab",
			},
			wantErr: "bucketSpace or bucketSpacePrefix is required",
		},
		{
			name: "bucketSpace without agenticBucket - invalid",
			opts: &ossfpm.Options{
				BucketSpace: "my-bs",
			},
			wantErr: "agenticBucket is required",
		},
		{
			name: "agenticBucket + bucketSpacePrefix - valid",
			opts: &ossfpm.Options{
				AgenticBucket:     "my-ab",
				BucketSpacePrefix: "sandbox-a",
			},
			wantErr: "",
		},
		{
			name: "bucketSpace + bucketSpacePrefix - mutually exclusive",
			opts: &ossfpm.Options{
				AgenticBucket:     "my-ab",
				BucketSpace:       "my-bs",
				BucketSpacePrefix: "sandbox-a",
			},
			wantErr: "mutually exclusive",
		},
		{
			name: "bucketSpacePrefix + bucket - mutually exclusive",
			opts: &ossfpm.Options{
				AgenticBucket:     "my-ab",
				BucketSpacePrefix: "sandbox-a",
				Bucket:            "my-bucket",
			},
			wantErr: "mutually exclusive",
		},
		{
			name: "bucketSpacePrefix without agenticBucket - invalid",
			opts: &ossfpm.Options{
				BucketSpacePrefix: "sandbox-a",
			},
			wantErr: "agenticBucket is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAgenticBucketOptions(tt.opts)
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, tt.wantErr)
			}
		})
	}
}

func Test_parseOptions_agenticBucket(t *testing.T) {
	t.Setenv("ALIBABA_CLOUD_NETWORK_TYPE", "vpc")

	// Test parsing agenticBucket and bucketSpace from volumeAttributes
	opts := mustParseOptions(t, map[string]string{
		"agenticBucket": "my-agentic-xxx-ab-apsr",
		"bucketSpace":   "my-space-xxx-bs-apsr",
		"url":           "oss-cn-hangzhou-internal.aliyuncs.com",
		"authType":      "agent-identity",
	}, nil, nil, "", false, m)

	assert.Equal(t, "my-agentic-xxx-ab-apsr", opts.AgenticBucket)
	assert.Equal(t, "my-space-xxx-bs-apsr", opts.BucketSpace)
	assert.Equal(t, "", opts.Bucket)
	assert.Equal(t, "my-space-xxx-bs-apsr", opts.MountBucket())

	// Test mutual exclusion: agenticBucket + bucket should fail at resolve time
	opts2, err := parseOptions(context.Background(), nil, map[string]string{
		"agenticBucket": "my-ab",
		"bucketSpace":   "my-bs",
		"bucket":        "my-bucket",
		"url":           "oss-cn-hangzhou-internal.aliyuncs.com",
	}, nil, nil, "", false, true, m)
	require.NoError(t, err) // parseOptions itself should succeed
	err = resolveAgenticBucketOptions(opts2, m)
	assert.ErrorContains(t, err, "mutually exclusive")

	// Test agenticBucket without bucketSpace or prefix should fail at resolve time
	opts3, err := parseOptions(context.Background(), nil, map[string]string{
		"agenticBucket": "my-ab",
		"url":           "oss-cn-hangzhou-internal.aliyuncs.com",
	}, nil, nil, "", false, true, m)
	require.NoError(t, err)
	err = resolveAgenticBucketOptions(opts3, m)
	assert.ErrorContains(t, err, "bucketSpace or bucketSpacePrefix is required")
}

func Test_resolveAgenticBucketOptions_prefix(t *testing.T) {
	t.Setenv("ALIBABA_CLOUD_NETWORK_TYPE", "vpc")
	t.Setenv("ALIBABA_CLOUD_ACCOUNT_ID", "1301557714835034")
	t.Setenv("REGION_ID", "cn-hangzhou")

	prefixMeta := metadata.NewMetadata()

	// bucketSpacePrefix should be resolved into full BucketSpace name
	opts := mustParseOptions(t, map[string]string{
		"agenticBucket":     "my-agentic-xxx-ab-apsr",
		"bucketSpacePrefix": "sandbox-a",
		"url":               "oss-cn-hangzhou-internal.aliyuncs.com",
		"authType":          "agent-identity",
	}, nil, nil, "", false, prefixMeta)
	require.NoError(t, resolveAgenticBucketOptions(opts, prefixMeta))

	assert.Equal(t, "sandbox-a-1301557714835034-cn-hangzhou-bs-apsr", opts.BucketSpace)
	assert.Equal(t, "sandbox-a-1301557714835034-cn-hangzhou-bs-apsr", opts.MountBucket())
	assert.Equal(t, "sandbox-a", opts.BucketSpacePrefix)

	// bucketSpacePrefix without accountId env should fail
	t.Setenv("ALIBABA_CLOUD_ACCOUNT_ID", "")
	noAccountMeta := metadata.NewMetadata()
	opts2, err := parseOptions(context.Background(), nil, map[string]string{
		"agenticBucket":     "my-ab",
		"bucketSpacePrefix": "sandbox-a",
		"url":               "oss-cn-hangzhou-internal.aliyuncs.com",
	}, nil, nil, "", false, true, noAccountMeta)
	require.NoError(t, err)
	err = resolveAgenticBucketOptions(opts2, noAccountMeta)
	assert.ErrorContains(t, err, "accountId unavailable")
}

func Test_parseOptions_fuseTypeNormalization(t *testing.T) {
	t.Setenv("ALIBABA_CLOUD_NETWORK_TYPE", "vpc")

	tests := []struct {
		name         string
		fuseType     string
		fsType       string
		wantFuseType string
		wantErr      string
	}{
		{name: "default empty", fuseType: "", wantFuseType: mounterutils.OssFsType},
		{name: "ossfs canonical", fuseType: "ossfs", wantFuseType: mounterutils.OssFsType},
		{name: "ossfs2 canonical", fuseType: "ossfs2", wantFuseType: mounterutils.OssFs2Type},
		{name: "fuse compat", fuseType: "fuse", wantFuseType: mounterutils.OssFsType},
		{name: "ossfs1 legacy", fuseType: "ossfs1", wantFuseType: mounterutils.OssFsType},
		{name: "fsType fuse from VolumeCapability", fsType: "fuse", wantFuseType: mounterutils.OssFsType},
		{name: "unknown rejected", fuseType: "fakefs", wantErr: `unsupported fuseType "fakefs"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			volOpts := map[string]string{
				"bucket": "test-bucket",
				"url":    "oss-cn-hangzhou.aliyuncs.com",
			}
			if tt.fuseType != "" {
				volOpts["fuseType"] = tt.fuseType
			}

			var volCaps []*csi.VolumeCapability
			if tt.fsType != "" {
				volCaps = []*csi.VolumeCapability{{
					AccessMode: &csi.VolumeCapability_AccessMode{
						Mode: csi.VolumeCapability_AccessMode_MULTI_NODE_MULTI_WRITER,
					},
					AccessType: &csi.VolumeCapability_Mount{
						Mount: &csi.VolumeCapability_MountVolume{FsType: tt.fsType},
					},
				}}
			}

			opts, err := parseOptions(context.Background(), nil, volOpts, nil, volCaps, "", false, true, m)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantFuseType, opts.FuseType)
		})
	}
}

// Note: volumeAs=bucketspace is tested in Test_parseVolumeAsOptions (parsing)
// and Test_buildVolumeContext (CreateVolume validation, currently blocked).
// It is not tested via parseOptions because parseOptions discards the
// parsedBucketSpace return value from parseVolumeAsOptions — that value
// is only used by buildVolumeContext in the CreateVolume path.

func Test_checkOssOptions_agenticBucket(t *testing.T) {
	fakeMeta := metadata.NewMetadata()
	ossfs, _ := ossfpm.GetFuseMounter(mounterutils.OssFsType, utils.Config{}, fakeMeta)
	ossfsFpm := ossfpm.NewOSSFusePodManager(ossfs, nil, false)

	// BucketSpace should satisfy the "bucket not empty" check
	err := checkOssOptions(&ossfpm.Options{
		URL:           "http://oss-cn-hangzhou-internal.aliyuncs.com",
		BucketSpace:   "my-bs",
		AgenticBucket: "my-ab",
		Path:          "/",
		FuseType:      mounterutils.OssFsType,
	}, ossfsFpm)
	assert.NoError(t, err)
}

func Test_buildVolumeContext(t *testing.T) {
	tests := []struct {
		name            string
		params          map[string]string
		reqName         string
		wantPath        string
		wantBucketSpace string
		wantErr         string
	}{
		{
			name: "basic sharepath",
			params: map[string]string{
				"bucket": "my-bucket",
				"url":    "oss-cn-hangzhou-internal.aliyuncs.com",
			},
			reqName:  "pvc-123",
			wantPath: "/",
		},
		{
			name: "subpath appends reqName",
			params: map[string]string{
				"bucket":   "my-bucket",
				"path":     "/base",
				"volumeAs": "subpath",
			},
			reqName:  "pvc-123",
			wantPath: "/base/pvc-123",
		},
		{
			name: "bucketspace is not yet supported",
			params: map[string]string{
				"agenticBucket": "my-ab",
				"volumeAs":      "bucketspace",
			},
			reqName: "pvc-123",
			wantErr: "volumeAs=bucketspace is not yet supported",
		},
		{
			name: "sharepath with agenticBucket requires bucketSpace",
			params: map[string]string{
				"agenticBucket": "my-ab",
			},
			reqName: "pvc-123",
			wantErr: "bucketSpace is required",
		},
		{
			name: "sharepath with agenticBucket + bucketSpace is valid",
			params: map[string]string{
				"agenticBucket": "my-ab",
				"bucketSpace":   "my-bs",
			},
			reqName:         "pvc-123",
			wantPath:        "/",
			wantBucketSpace: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, err := buildVolumeContext(tt.params, tt.reqName)
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantPath, ctx[volKeyPath])
			if tt.wantBucketSpace != "" {
				assert.Equal(t, tt.wantBucketSpace, ctx[volKeyBucketSpace])
			}
		})
	}
}

func TestCreateVolume(t *testing.T) {
	cs := &controllerServer{}

	tests := []struct {
		name       string
		req        *csi.CreateVolumeRequest
		wantErr    bool
		wantErrMsg string
		wantPath   string
		wantBucket string // expected volumeContext["bucketSpace"]
	}{
		{
			name: "basic bucket volume",
			req: &csi.CreateVolumeRequest{
				Name: "pvc-123",
				Parameters: map[string]string{
					"bucket": "my-bucket",
					"url":    "oss-cn-hangzhou-internal.aliyuncs.com",
				},
				CapacityRange: &csi.CapacityRange{RequiredBytes: 10 * 1024 * 1024 * 1024},
			},
			wantPath: "/",
		},
		{
			name: "volumeAs=bucketspace is not yet supported",
			req: &csi.CreateVolumeRequest{
				Name: "pvc-456",
				Parameters: map[string]string{
					"agenticBucket": "my-ab",
					"url":           "oss-cn-hangzhou-internal.aliyuncs.com",
					"volumeAs":      "bucketspace",
				},
				CapacityRange: &csi.CapacityRange{RequiredBytes: 50 * 1024 * 1024 * 1024},
			},
			wantErr:    true,
			wantErrMsg: "volumeAs=bucketspace is not yet supported",
		},
		{
			name: "volumeAs=subpath with agenticBucket + bucketSpace",
			req: &csi.CreateVolumeRequest{
				Name: "pvc-789",
				Parameters: map[string]string{
					"agenticBucket": "my-ab",
					"bucketSpace":   "my-bs",
					"path":          "/data",
					"volumeAs":      "subpath",
				},
				CapacityRange: &csi.CapacityRange{RequiredBytes: 10 * 1024 * 1024 * 1024},
			},
			wantPath: "/data/pvc-789",
		},
		{
			name: "agenticBucket without bucketSpace fails",
			req: &csi.CreateVolumeRequest{
				Name: "pvc-err",
				Parameters: map[string]string{
					"agenticBucket": "my-ab",
				},
			},
			wantErr:    true,
			wantErrMsg: "bucketSpace is required when agenticBucket is specified",
		},
		{
			name: "non-Retain reclaimPolicy fails",
			req: &csi.CreateVolumeRequest{
				Name: "pvc-err2",
				Parameters: map[string]string{
					"csi.alibabacloud.com/reclaimPolicy": "Delete",
				},
			},
			wantErr:    true,
			wantErrMsg: "ReclaimPolicy must be Retain",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := cs.CreateVolume(context.Background(), tt.req)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErrMsg)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.req.Name, resp.Volume.VolumeId)
			assert.Equal(t, tt.wantPath, resp.Volume.VolumeContext[volKeyPath])
			if tt.wantBucket != "" {
				assert.Equal(t, tt.wantBucket, resp.Volume.VolumeContext[volKeyBucketSpace])
			}
		})
	}
}

func Test_setNetworkType(t *testing.T) {
	tests := []struct {
		name         string
		originURL    string
		regionID     string
		isPrivate    bool
		wantURL      string
		wantModified bool
	}{
		{
			"internal-modified",
			"http://oss-cn-beijing.aliyuncs.com",
			"cn-beijing",
			false,
			"http://oss-cn-beijing-internal.aliyuncs.com",
			true,
		},
		{
			"public-unmodified",
			"https://oss-cn-beijing.aliyuncs.com",
			"cn-hangzhou",
			false,
			"https://oss-cn-beijing.aliyuncs.com",
			false,
		},
		{
			"internal-unmodified",
			"oss-cn-beijing-internal.aliyuncs.com",
			"cn-beijing",
			false,
			"oss-cn-beijing-internal.aliyuncs.com",
			false,
		},
		{
			"private",
			"oss-cn-wulanchabu-xxx-xxxx.ops.xxx.com",
			"cn-wulanchabu",
			false,
			"oss-cn-wulanchabu-xxx-xxxx.ops.xxx.com",
			false,
		},
		{
			"old-oss-accelerator",
			"oss-cache-cn-beijing-h.aliyuncs.com",
			"cn-beijing",
			false,
			"oss-cache-cn-beijing-h.aliyuncs.com",
			false,
		},
		{
			"new-oss-accelerator",
			"cn-hangzhou.oss-data-acc.aliyuncs.com",
			"cn-hangzhou",
			false,
			"cn-hangzhou-internal.oss-data-acc.aliyuncs.com",
			true,
		},
		{
			"private-cloud",
			"http://oss-cn-beijing.aliyuncs.com",
			"cn-beijing",
			true,
			"http://oss-cn-beijing.aliyuncs.com",
			false,
		},
		{
			"vpc100",
			"vpc100-oss-cn-beijing.aliyuncs.com",
			"cn-beijing",
			false,
			"vpc100-oss-cn-beijing.aliyuncs.com",
			false,
		},
		{
			"vpc100-with-protocol",
			"http://vpc100-oss-cn-beijing.aliyuncs.com",
			"cn-beijing",
			false,
			"http://vpc100-oss-cn-beijing.aliyuncs.com",
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PRIVATE_CLOUD_TAG", strconv.FormatBool(tt.isPrivate))
			url, done := setNetworkType(tt.originURL, tt.regionID)
			assert.Equal(t, tt.wantURL, url)
			assert.Equal(t, tt.wantModified, done)
		})
	}
}

func Test_setTransmissionProtocol(t *testing.T) {
	tests := []struct {
		name         string
		originURL    string
		isPrivate    bool
		wantURL      string
		wantModified bool
	}{
		{
			"http-unmodified",
			"http://oss-cn-beijing.aliyuncs.com",
			false,
			"http://oss-cn-beijing.aliyuncs.com",
			false,
		},
		{
			"https-unmodified",
			"https://oss-cn-beijing-internal.aliyuncs.com",
			false,
			"https://oss-cn-beijing-internal.aliyuncs.com",
			false,
		},
		{
			"public-modified",
			"oss-cn-beijing.aliyuncs.com",
			false,
			"https://oss-cn-beijing.aliyuncs.com",
			true,
		},
		{
			"internal-modified",
			"oss-cn-beijing-internal.aliyuncs.com//",
			false,
			"http://oss-cn-beijing-internal.aliyuncs.com//",
			true,
		},
		{
			"public-modified",
			"oss-cn-beijing.aliyuncs.com",
			true,
			"oss-cn-beijing.aliyuncs.com",
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PRIVATE_CLOUD_TAG", strconv.FormatBool(tt.isPrivate))
			url, done := setTransmissionProtocol(tt.originURL)
			if url != tt.wantURL || done != tt.wantModified {
				t.Errorf("setTransmissionProtocol(%v) = %v, %v, want %v %v",
					tt.originURL, url, done, tt.wantURL, tt.wantModified)
			}
		})
	}
}

func Test_validateEndpoint(t *testing.T) {
	testCases := []struct {
		name          string
		originURL     string
		bucket        string
		isPrivate     bool
		expectedError bool
	}{
		{
			name:          "origin-url-is-not-domain-with-protocol",
			originURL:     "http://oss-cn-beijing.aliyuncs.com",
			bucket:        "my-bucket",
			isPrivate:     false,
			expectedError: false,
		},
		{
			name:          "origin-url-is-not-domain-without-protocol",
			originURL:     "oss-cn-beijing.aliyuncs.com",
			bucket:        "my-bucket",
			isPrivate:     false,
			expectedError: false,
		},
		{
			name:          "origin-url-is-domain-with-protocol",
			originURL:     "https://my-bucket.oss-cn-beijing.aliyuncs.com",
			bucket:        "my-bucket",
			isPrivate:     false,
			expectedError: true,
		},
		{
			name:          "origin-url-is-domain-without-protocol",
			originURL:     "my-bucket.oss-cn-beijing.aliyuncs.com",
			bucket:        "my-bucket",
			isPrivate:     false,
			expectedError: true,
		},
		{
			name:          "corner case",
			originURL:     "oss-accelerate.aliyuncs.com",
			bucket:        "oss-accelerate",
			isPrivate:     false,
			expectedError: false,
		},
		{
			name:          "private-cloud",
			originURL:     "my-bucket.oss-cn-beijing.aliyuncs.com",
			bucket:        "my-bucket",
			isPrivate:     true,
			expectedError: false,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PRIVATE_CLOUD_TAG", strconv.FormatBool(tt.isPrivate))
			err := validateEndpoint(tt.originURL, tt.bucket)
			assert.Equal(t, tt.expectedError, err != nil)
		})
	}
}

func Test_setCNFSOptions(t *testing.T) {
	tests := []struct {
		name      string
		opts      *ossfpm.Options
		cnfs      *cnfsv1beta1.ContainerNetworkFileSystem
		wantErr   bool
		errSubstr string
		want      *ossfpm.Options
	}{
		{
			name: "keep parseOptions values when bucket and url are already set",
			opts: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				Bucket:   "from-parse",
				URL:      "https://from-parse.endpoint",
			},
			cnfs: &cnfsv1beta1.ContainerNetworkFileSystem{
				Status: cnfsv1beta1.ContainerNetworkFileSystemStatus{
					FsAttributes: cnfsv1beta1.FsAttributes{
						BucketName: "from-parse",
						EndPoint:   &cnfsv1beta1.EndPoint{Internal: "https://from-cnfs.endpoint"},
					},
				},
			},
			want: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				Bucket:   "from-parse",
				URL:      "https://from-parse.endpoint",
			},
		},
		{
			name: "fill bucket and url from cnfs when parseOptions values are empty",
			opts: &ossfpm.Options{
				CNFSName: "cnfs-demo",
			},
			cnfs: &cnfsv1beta1.ContainerNetworkFileSystem{
				Status: cnfsv1beta1.ContainerNetworkFileSystemStatus{
					FsAttributes: cnfsv1beta1.FsAttributes{
						BucketName: "from-cnfs",
						EndPoint:   &cnfsv1beta1.EndPoint{Internal: "https://from-cnfs.endpoint"},
					},
				},
			},
			want: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				Bucket:   "from-cnfs",
				URL:      "https://from-cnfs.endpoint",
			},
		},
		{
			name: "fill only missing bucket from cnfs",
			opts: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				URL:      "https://from-parse.endpoint",
			},
			cnfs: &cnfsv1beta1.ContainerNetworkFileSystem{
				Status: cnfsv1beta1.ContainerNetworkFileSystemStatus{
					FsAttributes: cnfsv1beta1.FsAttributes{
						BucketName: "from-cnfs",
						EndPoint:   &cnfsv1beta1.EndPoint{Internal: "https://from-cnfs.endpoint"},
					},
				},
			},
			want: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				Bucket:   "from-cnfs",
				URL:      "https://from-parse.endpoint",
			},
		},
		{
			name: "fill only missing url from cnfs",
			opts: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				Bucket:   "from-parse",
			},
			cnfs: &cnfsv1beta1.ContainerNetworkFileSystem{
				Status: cnfsv1beta1.ContainerNetworkFileSystemStatus{
					FsAttributes: cnfsv1beta1.FsAttributes{
						BucketName: "from-parse",
						EndPoint:   &cnfsv1beta1.EndPoint{Internal: "https://from-cnfs.endpoint"},
					},
				},
			},
			want: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				Bucket:   "from-parse",
				URL:      "https://from-cnfs.endpoint",
			},
		},
		{
			name: "no error when endpoint missing but url already provided by parseOptions",
			opts: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				Bucket:   "from-parse",
				URL:      "https://from-parse.endpoint",
			},
			cnfs: &cnfsv1beta1.ContainerNetworkFileSystem{
				Status: cnfsv1beta1.ContainerNetworkFileSystemStatus{
					FsAttributes: cnfsv1beta1.FsAttributes{
						BucketName: "from-parse",
						EndPoint:   nil,
					},
				},
			},
			want: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				Bucket:   "from-parse",
				URL:      "https://from-parse.endpoint",
			},
		},
		{
			name: "error when endpoint missing and url is empty",
			opts: &ossfpm.Options{
				CNFSName: "cnfs-demo",
			},
			cnfs: &cnfsv1beta1.ContainerNetworkFileSystem{
				Status: cnfsv1beta1.ContainerNetworkFileSystemStatus{
					FsAttributes: cnfsv1beta1.FsAttributes{
						BucketName: "from-cnfs",
						EndPoint:   nil,
					},
				},
			},
			wantErr:   true,
			errSubstr: "missing endpoint in status of CNFS cnfs-demo",
		},
		{
			name: "setCNFSOptions keeps compatibility and uses internal endpoint",
			opts: &ossfpm.Options{
				CNFSName: "cnfs-demo",
			},
			cnfs: &cnfsv1beta1.ContainerNetworkFileSystem{
				Status: cnfsv1beta1.ContainerNetworkFileSystemStatus{
					FsAttributes: cnfsv1beta1.FsAttributes{
						RegionID:   "cn-beijing",
						BucketName: "from-cnfs",
						EndPoint: &cnfsv1beta1.EndPoint{
							Internal: "oss-cn-beijing-internal.aliyuncs.com",
							Extranet: "oss-cn-beijing.aliyuncs.com",
						},
					},
				},
			},
			want: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				Bucket:   "from-cnfs",
				URL:      "oss-cn-beijing-internal.aliyuncs.com",
			},
		},
		{
			name: "setCNFSOptions ignores region and keeps internal endpoint for compatibility",
			opts: &ossfpm.Options{
				CNFSName: "cnfs-demo",
			},
			cnfs: &cnfsv1beta1.ContainerNetworkFileSystem{
				Status: cnfsv1beta1.ContainerNetworkFileSystemStatus{
					FsAttributes: cnfsv1beta1.FsAttributes{
						RegionID:   "cn-shanghai",
						BucketName: "from-cnfs",
						EndPoint: &cnfsv1beta1.EndPoint{
							Internal: "oss-cn-shanghai-internal.aliyuncs.com",
							Extranet: "oss-cn-shanghai.aliyuncs.com",
						},
					},
				},
			},
			want: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				Bucket:   "from-cnfs",
				URL:      "oss-cn-shanghai-internal.aliyuncs.com",
			},
		},
		{
			name: "setCNFSOptions should keep raw cnfs endpoint without protocol normalization",
			opts: &ossfpm.Options{
				CNFSName: "cnfs-demo",
			},
			cnfs: &cnfsv1beta1.ContainerNetworkFileSystem{
				Status: cnfsv1beta1.ContainerNetworkFileSystemStatus{
					FsAttributes: cnfsv1beta1.FsAttributes{
						RegionID:   "cn-beijing",
						BucketName: "from-cnfs",
						EndPoint: &cnfsv1beta1.EndPoint{
							Internal: "oss-cn-beijing-internal.aliyuncs.com",
						},
					},
				},
			},
			want: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				Bucket:   "from-cnfs",
				URL:      "oss-cn-beijing-internal.aliyuncs.com",
			},
		},
		{
			name: "error when storageClass bucket conflicts with cnfs bucket",
			opts: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				Bucket:   "storageclass-bucket",
			},
			cnfs: &cnfsv1beta1.ContainerNetworkFileSystem{
				Status: cnfsv1beta1.ContainerNetworkFileSystemStatus{
					FsAttributes: cnfsv1beta1.FsAttributes{
						BucketName: "cnfs-bucket",
						EndPoint:   &cnfsv1beta1.EndPoint{Internal: "oss-cn-beijing-internal.aliyuncs.com"},
					},
				},
			},
			wantErr:   true,
			errSubstr: "bucket conflict for CNFS cnfs-demo",
		},
		{
			name: "keep storageClass endpoint when endpoint conflicts with cnfs default",
			opts: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				Bucket:   "same-bucket",
				URL:      "https://custom-endpoint.example.com",
			},
			cnfs: &cnfsv1beta1.ContainerNetworkFileSystem{
				Status: cnfsv1beta1.ContainerNetworkFileSystemStatus{
					FsAttributes: cnfsv1beta1.FsAttributes{
						BucketName: "same-bucket",
						EndPoint:   &cnfsv1beta1.EndPoint{Internal: "oss-cn-beijing-internal.aliyuncs.com"},
					},
				},
			},
			want: &ossfpm.Options{
				CNFSName: "cnfs-demo",
				Bucket:   "same-bucket",
				URL:      "https://custom-endpoint.example.com",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := setCNFSOptions(context.Background(), &fakeCNFSGetter{cnfs: tt.cnfs}, tt.opts, m)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errSubstr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, tt.opts)
		})
	}
}

func Test_parseOptions_CNFSPriorityAndURLNormalization(t *testing.T) {
	t.Setenv("ALIBABA_CLOUD_NETWORK_TYPE", "vpc")

	getter := &fakeCNFSGetter{
		cnfs: &cnfsv1beta1.ContainerNetworkFileSystem{
			Status: cnfsv1beta1.ContainerNetworkFileSystemStatus{
				FsAttributes: cnfsv1beta1.FsAttributes{
					BucketName: "cnfs-bucket",
					EndPoint: &cnfsv1beta1.EndPoint{
						Internal: "oss-cn-beijing-internal.aliyuncs.com",
					},
				},
			},
		},
	}

	t.Run("bucket conflict between storageClass and cnfs should return error", func(t *testing.T) {
		_, err := parseOptionsWithCNFSError(getter, map[string]string{
			"containernetworkfilesystem": "cnfs-demo",
			"bucket":                     "req-bucket",
			"url":                        "oss-cn-beijing.aliyuncs.com",
		}, nil, nil, "", false, m)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "bucket conflict for CNFS")
	})

	t.Run("request custom endpoint keeps precedence and still normalizes protocol", func(t *testing.T) {
		opts := mustParseOptionsWithCNFS(t, getter, map[string]string{
			"containernetworkfilesystem": "cnfs-demo",
			"bucket":                     "cnfs-bucket",
			"url":                        "custom-endpoint.example.com",
		}, nil, nil, "", false, m)
		assert.Equal(t, "cnfs-bucket", opts.Bucket)
		assert.Equal(t, "https://custom-endpoint.example.com", opts.URL)
	})

	t.Run("when request url empty use cnfs endpoint then normalize protocol", func(t *testing.T) {
		opts := mustParseOptionsWithCNFS(t, getter, map[string]string{
			"containernetworkfilesystem": "cnfs-demo",
		}, nil, nil, "", false, m)
		assert.Equal(t, "cnfs-bucket", opts.Bucket)
		assert.Equal(t, "http://oss-cn-beijing-internal.aliyuncs.com", opts.URL)
	})
}

func TestSetFsType(t *testing.T) {
	tests := []struct {
		name     string
		input    map[string]string
		expected map[string]string
	}{
		{
			name:     "vc is nil",
			input:    nil,
			expected: nil,
		},
		{
			name:     "fuseType exists and csiDefaultFsType does not",
			input:    map[string]string{fuseType: "fuse"},
			expected: map[string]string{fuseType: "fuse", csiDefaultFsType: "fuse"},
		},
		{
			name:     "fuseType exists and csiDefaultFsType exists",
			input:    map[string]string{fuseType: "fuse", csiDefaultFsType: "nfs"},
			expected: map[string]string{fuseType: "fuse", csiDefaultFsType: "nfs"},
		},
		{
			name:     "fuseType does not exist",
			input:    map[string]string{csiDefaultFsType: "nfs"},
			expected: map[string]string{csiDefaultFsType: "nfs"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setFsType(test.input)
			assert.Equal(t, test.expected, test.input)
		})
	}
}

func Test_checkOssOptions(t *testing.T) {
	fakeMeta := metadata.NewMetadata()
	ossfs, _ := ossfpm.GetFuseMounter(mounterutils.OssFsType, utils.Config{}, fakeMeta)
	ossfs2, _ := ossfpm.GetFuseMounter(mounterutils.OssFs2Type, utils.Config{}, fakeMeta)
	fusePodManagers := map[string]*ossfpm.OSSFusePodManager{
		mounterutils.OssFsType:  ossfpm.NewOSSFusePodManager(ossfs, nil, false),
		mounterutils.OssFs2Type: ossfpm.NewOSSFusePodManager(ossfs2, nil, false),
	}

	tests := []struct {
		name    string
		opts    *ossfpm.Options
		errType error
	}{
		{
			name: "invalid path",
			opts: &ossfpm.Options{
				URL:    "1.1.1.1",
				Bucket: "aliyun",
				Path:   "abc/",
				AccessKey: ossfpm.AccessKey{
					AkID:     "11111",
					AkSecret: "22222",
				},
				FuseType: mounterutils.OssFsType,
			},
			errType: PathError,
		},
		{
			name: "empty URL",
			opts: &ossfpm.Options{
				Bucket: "aliyun",
				Path:   "/path",
				AccessKey: ossfpm.AccessKey{
					AkID:     "11111",
					AkSecret: "22222",
				},
				FuseType: mounterutils.OssFsType,
			},
			errType: ParamError,
		},
		{
			name: "invalid encrypted type",
			opts: &ossfpm.Options{
				URL:    "1.1.1.1",
				Bucket: "aliyun",
				Path:   "/path",
				AccessKey: ossfpm.AccessKey{
					AkID:     "11111",
					AkSecret: "22222",
				},
				Encrypted: "invalid",
				FuseType:  mounterutils.OssFsType,
			},
			errType: EncryptError,
		},
		{
			name: "valid kms sse",
			opts: &ossfpm.Options{
				URL:    "1.1.1.1",
				Bucket: "aliyun",
				Path:   "/path",
				AccessKey: ossfpm.AccessKey{
					AkID:     "11111",
					AkSecret: "22222",
				},
				Encrypted: ossfpm.EncryptedTypeKms,
				FuseType:  mounterutils.OssFsType,
			},
			errType: nil,
		},
		{
			name: "invalid url",
			opts: &ossfpm.Options{
				URL:    "aliyun.oss-cn-hangzhou.aliyuncs.com",
				Bucket: "aliyun",
				Path:   "/path",
				AccessKey: ossfpm.AccessKey{
					AkID:     "11111",
					AkSecret: "22222",
				},
				FuseType: mounterutils.OssFsType,
			},
			errType: UrlError,
		},
		{
			name: "public bucket",
			opts: &ossfpm.Options{
				URL:      "1.1.1.1",
				Bucket:   "aliyun",
				Path:     "/path",
				FuseType: mounterutils.OssFsType,
				AuthType: ossfpm.AuthTypePublic,
			},
			errType: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkOssOptions(tt.opts, fusePodManagers[tt.opts.FuseType])
			assert.ErrorIs(t, err, tt.errType)
		})
	}
}

func TestRRSAAudienceFlowsIntoFusePod(t *testing.T) {
	for _, fuseType := range []string{mounterutils.OssFsType, mounterutils.OssFs2Type} {
		t.Run(fuseType, func(t *testing.T) {
			for _, audience := range []string{"", "volume-audience"} {
				fakeMeta := metadata.NewMetadata()
				options, err := parseOptions(t.Context(), nil, map[string]string{
					"authType": "rrsa", "bucket": "aliyun", "url": "1.1.1.1", "fuseType": fuseType,
					"roleArn": "test-role", "oidcProviderArn": "test-provider",
					"rrsaEndpoint": "https://proxy.ns.svc", "rrsaAudience": audience,
				}, nil, nil, "", false, true, fakeMeta)
				require.NoError(t, err)
				mounter, err := ossfpm.GetFuseMounter(fuseType, utils.Config{}, fakeMeta)
				require.NoError(t, err)
				auth, err := makeAuthConfig(options, ossfpm.NewOSSFusePodManager(mounter, nil, false), fakeMeta, false)
				require.NoError(t, err)
				assert.Equal(t, audience, auth.RRSAAudience)
			}
		})
	}
}

func TestRRSARoleChainRouting(t *testing.T) {
	const endpoint = "https://proxy.example.com"
	const audience = "rrsa.example.com"
	for _, tc := range []struct {
		name, endpoint, audience string
		singleHop                bool
		delegate                 bool
	}{
		{name: "default STS"},
		{name: "delegated endpoint", endpoint: endpoint, audience: audience, delegate: true},
		{name: "endpoint only", endpoint: "https://custom.example.com", delegate: true},
		{name: "audience only", audience: audience},
		{name: "external endpoint without a target role", endpoint: endpoint, audience: audience, singleHop: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, fuseType := range []string{mounterutils.OssFsType, mounterutils.OssFs2Type} {
				meta := metadata.NewMetadata()
				attributes := map[string]string{
					"authType": "rrsa", "bucket": "aliyun", "url": "https://oss-cn-hangzhou.aliyuncs.com", "fuseType": fuseType,
					"roleArn": "source-role", "oidcProviderArn": "test-provider",
					"rrsaEndpoint": tc.endpoint, "rrsaAudience": tc.audience,
				}
				if !tc.singleHop {
					attributes["assumeRoleArn"] = "target-role"
					attributes["externalId"] = "external-id"
				}
				opts, err := parseOptions(t.Context(), nil, attributes, nil, nil, "", false, true, meta)
				require.NoError(t, err)
				require.NoError(t, checkOssOptions(opts, nil))
				assert.Equal(t, tc.endpoint, opts.RRSAEndpoint)
				assert.Equal(t, tc.audience, opts.RRSAAudience)
				mounter, err := ossfpm.GetFuseMounter(fuseType, utils.Config{}, meta)
				require.NoError(t, err)
				fuse := ossfpm.NewOSSFusePodManager(mounter, nil, false)
				auth, err := makeAuthConfig(opts, fuse, meta, false)
				require.NoError(t, err)
				mountOptions, err := fuse.MakeMountOptions(opts, meta)
				require.NoError(t, err)
				if tc.delegate {
					assert.Equal(t, "target-role", auth.DelegatedAssumeRoleARN)
					assert.Equal(t, "external-id", auth.DelegatedExternalID)
					assert.NotContains(t, mountOptions, "assume_role_arn=target-role")
					assert.NotContains(t, mountOptions, "assume_role_external_id=external-id")
				} else {
					assert.Empty(t, auth.DelegatedAssumeRoleARN)
					assert.Empty(t, auth.DelegatedExternalID)
					if tc.singleHop {
						assert.NotContains(t, mountOptions, "assume_role_arn=target-role")
						assert.NotContains(t, mountOptions, "assume_role_external_id=external-id")
					} else {
						assert.Contains(t, mountOptions, "assume_role_arn=target-role")
						assert.Contains(t, mountOptions, "assume_role_external_id=external-id")
					}
				}
			}
		})
	}
}

func TestRRSAEndpointValidation(t *testing.T) {
	for _, test := range []struct {
		endpoint string
		valid    bool
	}{
		{"", true},
		{"https://rrsa.ns.svc", true},
		{"https://proxy.example.com:8443/token", true},
		{"http://proxy.example.com", false},
		{"https:///token", false},
		{"proxy.example.com", false},
		{"https://%zz", false},
	} {
		t.Run(test.endpoint, func(t *testing.T) {
			options := &ossfpm.Options{
				URL: "1.1.1.1", Bucket: "aliyun", Path: "/", FuseType: mounterutils.OssFsType,
				AuthType: ossfpm.AuthTypeRRSA, RRSAEndpoint: test.endpoint,
			}
			err := checkOssOptions(options, nil)
			if test.valid {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, ParamError)
			}
		})
	}
}

func TestMakeAuthConfig(t *testing.T) {
	fakeMeta := metadata.NewMetadata()
	ossfs, _ := ossfpm.GetFuseMounter(mounterutils.OssFsType, utils.Config{}, fakeMeta)
	ossfsFpm := ossfpm.NewOSSFusePodManager(ossfs, nil, false)
	opt := &ossfpm.Options{
		URL:    "1.1.1.1",
		Bucket: "aliyun",
		Path:   "/path",
		AccessKey: ossfpm.AccessKey{
			AkID:     "11111",
			AkSecret: "22222",
		},
		FuseType: mounterutils.OssFsType,
	}
	want := &fpm.AuthConfig{
		Secrets: map[string]string{
			mounterutils.GetPasswdFileName(mounterutils.OssFsType): fmt.Sprintf("%s:%s:%s", opt.Bucket, opt.AkID, opt.AkSecret),
		},
	}
	authCfg, err := makeAuthConfig(opt, ossfsFpm, fakeMeta, true)
	assert.NoError(t, err)
	assert.Equal(t, want, authCfg)

	ossfs2, _ := ossfpm.GetFuseMounter(mounterutils.OssFs2Type, utils.Config{}, fakeMeta)
	ossfs2Fpm := ossfpm.NewOSSFusePodManager(ossfs2, nil, false)
	opt2 := &ossfpm.Options{
		URL:    "1.1.1.1",
		Bucket: "aliyun",
		Path:   "/path",
		AccessKey: ossfpm.AccessKey{
			AkID:     "11111",
			AkSecret: "22222",
		},
		FuseType: mounterutils.OssFs2Type,
	}
	want2 := &fpm.AuthConfig{
		Secrets: map[string]string{
			mounterutils.GetPasswdFileName(mounterutils.OssFs2Type): fmt.Sprintf("--oss_access_key_id=%s\n--oss_access_key_secret=%s", opt.AkID, opt.AkSecret),
		},
	}
	authCfg2, err := makeAuthConfig(opt2, ossfs2Fpm, fakeMeta, true)
	assert.NoError(t, err)
	assert.Equal(t, want2, authCfg2)
}

func TestMakeMountOptionsAndFlags(t *testing.T) {
	t.Setenv("REGION_ID", "cn-beijing")
	fakeMeta := metadata.NewMetadata()
	ossfs, _ := ossfpm.GetFuseMounter(mounterutils.OssFsType, utils.Config{}, fakeMeta)
	ossfsFpm := ossfpm.NewOSSFusePodManager(ossfs, nil, false)
	opt := &ossfpm.Options{
		URL:    "1.1.1.1",
		Bucket: "aliyun",
		Path:   "/path",
		AccessKey: ossfpm.AccessKey{
			AkID:     "11111",
			AkSecret: "22222",
		},
		FuseType:   mounterutils.OssFsType,
		OtherOpts:  "-o allow_other -o max_stat_cache_size=0",
		SigVersion: "v4",
		Encrypted:  ossfpm.EncryptedTypeKms,
	}
	cap := &csi.VolumeCapability{
		AccessType: &csi.VolumeCapability_Mount{
			Mount: &csi.VolumeCapability_MountVolume{
				MountFlags: []string{"ro"},
			},
		},
	}
	// ossfs 1.x: mountFlags are merged into options by makeMountOptionsAndFlags
	// (otherOpts → mountFlags → generated).
	wantOptions := []string{
		"allow_other",
		"max_stat_cache_size=0",
		"ro",
		"url=1.1.1.1",
		"use_sse=kmsid",
		"sigv4",
		"region=cn-beijing",
		"dbglevel=warn",
		"use_metrics",
		"listobjectsv2",
	}
	wantFlags := []string{"ro"}
	gotOptions, gotFlags, err := makeMountOptionsAndFlags(opt, ossfsFpm, fakeMeta, cap, false, nil)
	assert.NoError(t, err)
	assert.Equal(t, wantOptions, gotOptions)
	assert.Equal(t, wantFlags, gotFlags)

	ossfs2, _ := ossfpm.GetFuseMounter(mounterutils.OssFs2Type, utils.Config{}, fakeMeta)
	ossfs2Fpm := ossfpm.NewOSSFusePodManager(ossfs2, nil, false)
	opt2 := &ossfpm.Options{
		URL:    "1.1.1.1",
		Bucket: "aliyun",
		Path:   "/path",
		AccessKey: ossfpm.AccessKey{
			AkID:     "11111",
			AkSecret: "22222",
		},
		FuseType:   mounterutils.OssFs2Type,
		OtherOpts:  "-o attr_timeout=60",
		SigVersion: "v4",
	}
	wantOptions2 := []string{
		"attr_timeout=60",
		"oss_endpoint=1.1.1.1",
		"oss_bucket=aliyun",
		"oss_bucket_prefix=/path",
		"oss_region=cn-beijing",
		"log_level=info",
		"log_dir=/dev/stdout",
		"use_metrics=true",
	}
	// With fd-passing, the proxy client uses these flags for the kernel mount.
	wantFlags2 := []string{"ro"}
	gotOptions2, gotFlags2, err := makeMountOptionsAndFlags(opt2, ossfs2Fpm, fakeMeta, cap, true, nil)
	assert.NoError(t, err)
	assert.Equal(t, wantOptions2, gotOptions2)
	assert.Equal(t, wantFlags2, gotFlags2)
}

func TestMakePodTemplateConfig(t *testing.T) {
	assert.Equal(t, &fpm.PodTemplateConfig{
		DnsPolicy: corev1.DNSClusterFirstWithHostNet,
	}, makePodTemplateConfig(&ossfpm.Options{
		DnsPolicy: corev1.DNSClusterFirstWithHostNet,
	}))

	assert.Equal(t, &fpm.PodTemplateConfig{}, makePodTemplateConfig(&ossfpm.Options{}))
}

func TestGetDirectAssignedValue(t *testing.T) {
	tests := []struct {
		name     string
		inputRC  string
		envRC    string
		expected bool
	}{
		{
			name:     "Test with rund runtime class",
			envRC:    "rund",
			expected: true,
		},
		{
			name:     "Test with runc runtime class",
			envRC:    "runc",
			expected: false,
		},
		{
			name:     "Test with empty runtime class",
			envRC:    "",
			expected: false,
		},
		{
			name:     "Test with invalid runtime class",
			envRC:    "invalid",
			expected: false,
		},
		{
			name:     "Test with Rund runtime class (case insensitive)",
			inputRC:  "Rund",
			expected: true,
		},
		{
			name:     "Test with runC runtime class (case insensitive)",
			inputRC:  "runC",
			expected: false,
		},
		{
			name:     "overwrite env",
			inputRC:  "runD",
			envRC:    "runc",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DEFAULT_RUNTIME_CLASS", tt.envRC)
			result := getDirectAssignedValue(tt.inputRC)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestParseOptions_DirectAssigned(t *testing.T) {
	tests := []struct {
		name                  string
		default_runtime_class string
		volOptions            map[string]string
		wantDirectAssigned    bool
	}{
		{
			name:                  "empty runtime, empty volOptions",
			default_runtime_class: "",
			volOptions:            map[string]string{},
			wantDirectAssigned:    false,
		},
		{
			name:                  "invalid runtime, empty volOptions",
			default_runtime_class: "invalid",
			volOptions:            map[string]string{},
			wantDirectAssigned:    false,
		},
		{
			name:                  "default rund, empty volOptions",
			default_runtime_class: "rund",
			volOptions:            map[string]string{},
			wantDirectAssigned:    true,
		},
		{
			name:                  "default runc, empty volOptions",
			default_runtime_class: "runc",
			volOptions:            map[string]string{},
			wantDirectAssigned:    false,
		},
		{
			name:                  "empty runtime, vol true",
			default_runtime_class: "",
			volOptions: map[string]string{
				optDirectAssigned: "true",
			},
			wantDirectAssigned: true,
		},
		{
			name:                  "invalid runtime, vol false",
			default_runtime_class: "invalid",
			volOptions: map[string]string{
				optDirectAssigned: "false",
			},
			wantDirectAssigned: false,
		},
		{
			name:                  "default rund, invalid volOptions",
			default_runtime_class: "rund",
			volOptions: map[string]string{
				optDirectAssigned: "invalid",
			},
			wantDirectAssigned: true,
		},
		{
			name:                  "default runc, vol true",
			default_runtime_class: "runc",
			volOptions: map[string]string{
				optDirectAssigned: "true",
			},
			wantDirectAssigned: true,
		},
		{
			name:                  "empty runtime, runtimeclass rund",
			default_runtime_class: "",
			volOptions: map[string]string{
				"runtimeclass": "rund",
			},
			wantDirectAssigned: true,
		},
		{
			name:                  "default runc, runtimeclass rund",
			default_runtime_class: "runc",
			volOptions: map[string]string{
				"runtimeclass": "rund",
			},
			wantDirectAssigned: true,
		},
		{
			name:                  "default rund, runtimeclass runc",
			default_runtime_class: "rund",
			volOptions: map[string]string{
				"runtimeclass": "runc",
			},
			wantDirectAssigned: false,
		},
		{
			name:                  "default runc, runtimeclass runc",
			default_runtime_class: "runc",
			volOptions: map[string]string{
				"runtimeclass": "runc",
			},
			wantDirectAssigned: false,
		},
		{
			name:                  "default runc, runtimeclass rund, direct true",
			default_runtime_class: "runc",
			volOptions: map[string]string{
				"runtimeclass":    "rund",
				optDirectAssigned: "true",
			},
			wantDirectAssigned: true,
		},
		{
			name:                  "default rund, runtimeclass rund, direct false",
			default_runtime_class: "rund",
			volOptions: map[string]string{
				"runtimeclass":    "rund",
				optDirectAssigned: "false",
			},
			wantDirectAssigned: false,
		},
		{
			name:                  "default rund, runtimeclass runc, direct invalid (fallback to runtimeclass)",
			default_runtime_class: "rund",
			volOptions: map[string]string{
				"runtimeclass":    "runc",
				optDirectAssigned: "invalid",
			},
			wantDirectAssigned: false,
		},
		{
			name:                  "default rund, runtimeclass invalid, direct invalid (fallback to runtimeclass result which is false)",
			default_runtime_class: "rund",
			volOptions: map[string]string{
				"runtimeclass":    "invalid",
				optDirectAssigned: "invalid",
			},
			wantDirectAssigned: false,
		},
		{
			name:                  "default runc, runtimeclass invalid, direct invalid (fallback to default)",
			default_runtime_class: "runc",
			volOptions: map[string]string{
				"runtimeclass":    "invalid",
				optDirectAssigned: "invalid",
			},
			wantDirectAssigned: false,
		},
		{
			name:                  "default rund, no runtimeclass, direct invalid (fallback to default)",
			default_runtime_class: "rund",
			volOptions: map[string]string{
				optDirectAssigned: "invalid",
			},
			wantDirectAssigned: true,
		},
		{
			name:                  "default runc, no runtimeclass, direct invalid (fallback to default)",
			default_runtime_class: "runc",
			volOptions: map[string]string{
				optDirectAssigned: "invalid",
			},
			wantDirectAssigned: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeMeta := metadata.NewMetadata()
			t.Setenv("DEFAULT_RUNTIME_CLASS", tt.default_runtime_class)
			opt := mustParseOptions(t, tt.volOptions, nil, nil, "", false, fakeMeta)
			assert.Equal(t, tt.wantDirectAssigned, opt.DirectAssigned)
		})
	}
}

func TestParseDirectAssigned(t *testing.T) {
	tests := []struct {
		name                  string
		val_runtime_class     string
		val_direct_assigned   string
		default_runtime_class string
		wantDirectAssigned    bool
	}{
		{
			name:                  "empty volOptions",
			default_runtime_class: "runc",
			wantDirectAssigned:    false,
		},
		{
			name:                  "empty runtime, empty volOptions",
			default_runtime_class: "",
			wantDirectAssigned:    false,
		},
		{
			name:                  "invalid runtime, empty volOptions",
			default_runtime_class: "invalid",
			wantDirectAssigned:    false,
		},
		{
			name:                  "default rund, empty volOptions",
			default_runtime_class: "rund",
			wantDirectAssigned:    true,
		},
		{
			name:                  "default runc, empty volOptions",
			default_runtime_class: "runc",
			wantDirectAssigned:    false,
		},
		{
			name:                  "empty runtime, direct true",
			default_runtime_class: "",
			val_direct_assigned:   "true",
			wantDirectAssigned:    true,
		},
		{
			name:                  "empty runtime, direct false",
			default_runtime_class: "",
			val_direct_assigned:   "false",
			wantDirectAssigned:    false,
		},
		{
			name:                  "invalid runtime, direct false",
			default_runtime_class: "invalid",
			val_direct_assigned:   "false",
			wantDirectAssigned:    false,
		},
		{
			name:                  "default rund, direct invalid (fallback to default)",
			default_runtime_class: "rund",
			val_direct_assigned:   "invalid",
			wantDirectAssigned:    true,
		},
		{
			name:                  "default runc, direct invalid (fallback to default)",
			default_runtime_class: "runc",
			val_direct_assigned:   "invalid",
			wantDirectAssigned:    false,
		},
		{
			name:                  "default runc, direct true",
			default_runtime_class: "runc",
			val_direct_assigned:   "true",
			wantDirectAssigned:    true,
		},
		{
			name:                  "empty runtime, runtimeclass rund",
			default_runtime_class: "",
			val_runtime_class:     "rund",
			wantDirectAssigned:    true,
		},
		{
			name:                  "empty runtime, runtimeclass runc",
			default_runtime_class: "",
			val_runtime_class:     "runc",
			wantDirectAssigned:    false,
		},
		{
			name:                  "default runc, runtimeclass rund",
			default_runtime_class: "runc",
			val_runtime_class:     "rund",
			wantDirectAssigned:    true,
		},
		{
			name:                  "default rund, runtimeclass runc",
			default_runtime_class: "rund",
			val_runtime_class:     "runc",
			wantDirectAssigned:    false,
		},
		{
			name:                  "default runc, runtimeclass runc",
			default_runtime_class: "runc",
			val_runtime_class:     "runc",
			wantDirectAssigned:    false,
		},
		{
			name:                  "default rund, runtimeclass rund",
			default_runtime_class: "rund",
			val_runtime_class:     "rund",
			wantDirectAssigned:    true,
		},
		{
			name:                  "default runc, runtimeclass rund, direct true",
			default_runtime_class: "runc",
			val_runtime_class:     "rund",
			val_direct_assigned:   "true",
			wantDirectAssigned:    true,
		},
		{
			name:                  "default rund, runtimeclass rund, direct false",
			default_runtime_class: "rund",
			val_runtime_class:     "rund",
			val_direct_assigned:   "false",
			wantDirectAssigned:    false,
		},
		{
			name:                  "default rund, runtimeclass runc, direct invalid (fallback to runtimeclass)",
			default_runtime_class: "rund",
			val_runtime_class:     "runc",
			val_direct_assigned:   "invalid",
			wantDirectAssigned:    false,
		},
		{
			name:                  "default rund, runtimeclass invalid, direct invalid (fallback to runtimeclass result which is false)",
			default_runtime_class: "rund",
			val_runtime_class:     "invalid",
			val_direct_assigned:   "invalid",
			wantDirectAssigned:    false,
		},
		{
			name:                  "default runc, runtimeclass invalid, direct invalid (fallback to runtimeclass result which is false)",
			default_runtime_class: "runc",
			val_runtime_class:     "invalid",
			val_direct_assigned:   "invalid",
			wantDirectAssigned:    false,
		},
		{
			name:                  "case insensitive runtimeclass",
			default_runtime_class: "runc",
			val_runtime_class:     "rund",
			wantDirectAssigned:    true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DEFAULT_RUNTIME_CLASS", tt.default_runtime_class)
			result := parseDirectAssigned(tt.val_runtime_class, tt.val_direct_assigned)
			assert.Equal(t, tt.wantDirectAssigned, result)
		})
	}
}

func TestDetermineRuntimeType(t *testing.T) {
	tests := []struct {
		name            string
		directAssigned  bool
		socketPath      string
		skipGlobalMount bool
		wantRuntimeType RuntimeType
		wantError       bool
		errorContains   string
	}{
		{
			name:            "COCO: directAssigned=true, socketPath=empty, skipGlobalMount=false",
			directAssigned:  true,
			socketPath:      "",
			skipGlobalMount: false,
			wantRuntimeType: RuntimeTypeCOCO,
			wantError:       false,
		},
		{
			name:            "RunD: directAssigned=true, socketPath=non-empty, skipGlobalMount=true",
			directAssigned:  true,
			socketPath:      "/path/to/socket",
			skipGlobalMount: true,
			wantRuntimeType: RuntimeTypeRunD,
			wantError:       false,
		},
		{
			name:            "RunD: directAssigned=false, socketPath=non-empty, skipGlobalMount=true",
			directAssigned:  false,
			socketPath:      "/path/to/socket",
			skipGlobalMount: true,
			wantRuntimeType: RuntimeTypeRunD,
			wantError:       false,
		},
		{
			name:            "RunC: directAssigned=false, socketPath=non-empty, skipGlobalMount=false",
			directAssigned:  false,
			socketPath:      "/path/to/socket",
			skipGlobalMount: false,
			wantRuntimeType: RuntimeTypeRunC,
			wantError:       false,
		},
		{
			name:            "MicroVM: directAssigned=true, socketPath=empty, skipGlobalMount=true",
			directAssigned:  true,
			socketPath:      "",
			skipGlobalMount: true,
			wantRuntimeType: RuntimeTypeMicroVM,
			wantError:       false,
		},
		{
			name:            "MicroVM: directAssigned=false, socketPath=empty, skipGlobalMount=true",
			directAssigned:  false,
			socketPath:      "",
			skipGlobalMount: true,
			wantRuntimeType: RuntimeTypeMicroVM,
			wantError:       false,
		},
		{
			name:            "Invalid: directAssigned=true, socketPath=non-empty, skipGlobalMount=false",
			directAssigned:  true,
			socketPath:      "/path/to/socket",
			skipGlobalMount: false,
			wantError:       true,
			errorContains:   "should not occur",
		},
		{
			name:            "Invalid: directAssigned=false, socketPath=empty, skipGlobalMount=false",
			directAssigned:  false,
			socketPath:      "",
			skipGlobalMount: false,
			wantError:       true,
			errorContains:   "should not occur",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotRuntimeType, err := DetermineRuntimeType(tt.directAssigned, tt.socketPath, tt.skipGlobalMount)
			if tt.wantError {
				assert.Error(t, err)
				if tt.errorContains != "" {
					assert.Contains(t, err.Error(), tt.errorContains)
				}
				assert.Equal(t, RuntimeTypeUnknown, gotRuntimeType)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantRuntimeType, gotRuntimeType)
			}
		})
	}
}

func TestNeedRotateToken(t *testing.T) {
	tests := []struct {
		name           string
		fuseType       string
		secrets        map[string]string
		expectedResult bool
	}{
		{
			name:           "empty secrets",
			fuseType:       mounterutils.OssFsType,
			secrets:        map[string]string{},
			expectedResult: false,
		},
		{
			name:           "nil secrets",
			fuseType:       mounterutils.OssFsType,
			secrets:        nil,
			expectedResult: false,
		},
		{
			name:     "ossfs with fixed AKSK (passwd-ossfs)",
			fuseType: mounterutils.OssFsType,
			secrets: map[string]string{
				"passwd-ossfs": "akid:aksecret",
			},
			expectedResult: false,
		},
		{
			name:     "ossfs with token (no fixed AKSK)",
			fuseType: mounterutils.OssFsType,
			secrets: map[string]string{
				mounterutils.KeySecurityToken:   "test-token",
				mounterutils.KeyAccessKeyId:     "test-akid",
				mounterutils.KeyAccessKeySecret: "test-aksecret",
			},
			expectedResult: true,
		},
		{
			name:     "ossfs with both fixed AKSK and token (should not rotate)",
			fuseType: mounterutils.OssFsType,
			secrets: map[string]string{
				"passwd-ossfs":                  "akid:aksecret",
				mounterutils.KeySecurityToken:   "test-token",
				mounterutils.KeyAccessKeyId:     "test-akid",
				mounterutils.KeyAccessKeySecret: "test-aksecret",
			},
			expectedResult: false,
		},
		{
			name:     "ossfs2 with fixed AKSK (passwd-ossfs2)",
			fuseType: mounterutils.OssFs2Type,
			secrets: map[string]string{
				"passwd-ossfs2": "akid:aksecret",
			},
			expectedResult: false,
		},
		{
			name:     "ossfs2 with token (no fixed AKSK)",
			fuseType: mounterutils.OssFs2Type,
			secrets: map[string]string{
				mounterutils.KeySecurityToken:   "test-token",
				mounterutils.KeyAccessKeyId:     "test-akid",
				mounterutils.KeyAccessKeySecret: "test-aksecret",
			},
			expectedResult: true,
		},
		{
			name:     "ossfs2 with both fixed AKSK and token (should not rotate)",
			fuseType: mounterutils.OssFs2Type,
			secrets: map[string]string{
				"passwd-ossfs2":                 "akid:aksecret",
				mounterutils.KeySecurityToken:   "test-token",
				mounterutils.KeyAccessKeyId:     "test-akid",
				mounterutils.KeyAccessKeySecret: "test-aksecret",
			},
			expectedResult: false,
		},
		{
			name:     "ossfs with token but empty SecurityToken",
			fuseType: mounterutils.OssFsType,
			secrets: map[string]string{
				mounterutils.KeySecurityToken:   "",
				mounterutils.KeyAccessKeyId:     "test-akid",
				mounterutils.KeyAccessKeySecret: "test-aksecret",
			},
			expectedResult: false,
		},
		{
			name:     "ossfs with only SecurityToken (no access keys)",
			fuseType: mounterutils.OssFsType,
			secrets: map[string]string{
				mounterutils.KeySecurityToken: "test-token",
			},
			expectedResult: true,
		},
		{
			name:     "ossfs with other secrets but no token or fixed AKSK",
			fuseType: mounterutils.OssFsType,
			secrets: map[string]string{
				"other-key": "other-value",
			},
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := needRotateToken(tt.fuseType, tt.secrets)
			assert.Equal(t, tt.expectedResult, result, "needRotateToken(%q, %v) = %v, want %v", tt.fuseType, tt.secrets, result, tt.expectedResult)
		})
	}
}

func TestParseOptions_SandboxCredProviderName(t *testing.T) {
	tests := []struct {
		name             string
		volOptions       map[string]string
		wantCredProvider string
		wantCredAny      []string // when set, asserts result is one of these (non-deterministic map iteration)
		wantSandboxId    string
	}{
		{
			name: "sandboxcredprovidername sets SandboxCredProviderName",
			volOptions: map[string]string{
				"sandboxcredprovidername": "aliyun-one",
			},
			wantCredProvider: "aliyun-one",
		},
		{
			name: "credentialprovidername is an alias for sandboxcredprovidername",
			volOptions: map[string]string{
				"credentialprovidername": "aliyun-one",
			},
			wantCredProvider: "aliyun-one",
		},
		{
			name: "mixed-case key is lowercased",
			volOptions: map[string]string{
				"SandboxCredProviderName": "aliyun-one",
			},
			wantCredProvider: "aliyun-one",
		},
		{
			name: "uppercase key is lowercased",
			volOptions: map[string]string{
				"CREDENTIALPROVIDERNAME": "aliyun-one",
			},
			wantCredProvider: "aliyun-one",
		},
		{
			name: "whitespace in key is trimmed",
			volOptions: map[string]string{
				"  sandboxcredprovidername  ": "aliyun-one",
			},
			wantCredProvider: "aliyun-one",
		},
		{
			name: "whitespace in value is trimmed",
			volOptions: map[string]string{
				"sandboxcredprovidername": "  aliyun-one  ",
			},
			wantCredProvider: "aliyun-one",
		},
		{
			name: "empty value is ignored",
			volOptions: map[string]string{
				"sandboxcredprovidername": "",
			},
			wantCredProvider: "",
		},
		{
			name: "whitespace-only value is ignored",
			volOptions: map[string]string{
				"sandboxcredprovidername": "   ",
			},
			wantCredProvider: "",
		},
		{
			name: "sandboxid sets SandboxId",
			volOptions: map[string]string{
				"sandboxid": "sandbox-123",
			},
			wantSandboxId: "sandbox-123",
		},
		{
			name: "sandboxid and sandboxcredprovidername together",
			volOptions: map[string]string{
				"sandboxid":               "sandbox-123",
				"sandboxcredprovidername": "aliyun-one",
			},
			wantCredProvider: "aliyun-one",
			wantSandboxId:    "sandbox-123",
		},
		{
			name: "sandboxid and credentialprovidername together",
			volOptions: map[string]string{
				"sandboxid":              "sandbox-456",
				"credentialprovidername": "cred-provider-x",
			},
			wantCredProvider: "cred-provider-x",
			wantSandboxId:    "sandbox-456",
		},
		{
			name:             "neither set leaves both empty",
			volOptions:       map[string]string{},
			wantCredProvider: "",
			wantSandboxId:    "",
		},
		{
			name: "value with special characters",
			volOptions: map[string]string{
				"sandboxcredprovidername": "my-provider_1.0",
			},
			wantCredProvider: "my-provider_1.0",
		},
		{
			name: "both sandboxcredprovidername and credentialprovidername — non-deterministic",
			volOptions: map[string]string{
				"sandboxcredprovidername": "provider-a",
				"credentialprovidername":  "provider-b",
			},
			// Map iteration order is non-deterministic; either value may win.
			// The duplicate detection logs a warning and overwrites with the last-processed value.
			wantCredAny: []string{"provider-a", "provider-b"},
		},
		{
			name: "both keys with same value — no ambiguity",
			volOptions: map[string]string{
				"sandboxcredprovidername": "same-provider",
				"credentialprovidername":  "same-provider",
			},
			wantCredProvider: "same-provider",
		},
		{
			name: "both keys with same value but different whitespace — no warning after trim",
			volOptions: map[string]string{
				"sandboxcredprovidername": "  same-provider  ",
				"credentialprovidername":  "same-provider",
			},
			// Both trim to "same-provider"; the != value check prevents a spurious warning.
			wantCredProvider: "same-provider",
		},
		{
			name: "duplicate detection: empty first then non-empty second",
			volOptions: map[string]string{
				"sandboxcredprovidername": "",
				"credentialprovidername":  "from-alias",
			},
			// Empty value is skipped (continue), so no duplicate warning.
			wantCredProvider: "from-alias",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := mustParseOptions(t, tt.volOptions, nil, nil, "", false, m)
			if len(tt.wantCredAny) > 0 {
				assert.Contains(t, tt.wantCredAny, opts.SandboxCredProviderName)
			} else {
				assert.Equal(t, tt.wantCredProvider, opts.SandboxCredProviderName)
			}
			assert.Equal(t, tt.wantSandboxId, opts.SandboxId)
		})
	}
}

func TestParseOptions_FeatureGate_FdPassingAndRecovery(t *testing.T) {
	baseOpts := map[string]string{
		"bucket":   "test-bucket",
		"url":      "oss-cn-hangzhou.aliyuncs.com",
		"fuseType": mounterutils.OssFs2Type,
	}
	baseSecrets := map[string]string{
		AkID:     "test-akid",
		AkSecret: "test-aksecret",
	}

	tests := []struct {
		name           string
		enableRecovery bool
		enableFdPass   bool
		wantRecovery   bool
		wantFdPassing  bool
	}{
		{
			name:           "both gates disabled",
			enableRecovery: false,
			enableFdPass:   false,
			wantRecovery:   false,
			wantFdPassing:  false,
		},
		{
			name:           "recovery gate enabled implies fd-passing",
			enableRecovery: true,
			enableFdPass:   false,
			wantRecovery:   true,
			wantFdPassing:  true,
		},
		{
			name:           "fd-passing gate enabled without recovery",
			enableRecovery: false,
			enableFdPass:   true,
			wantRecovery:   false,
			wantFdPassing:  true,
		},
		{
			name:           "both gates enabled",
			enableRecovery: true,
			enableFdPass:   true,
			wantRecovery:   true,
			wantFdPassing:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			featuregatetesting.SetFeatureGateDuringTest(t, features.FunctionalMutableFeatureGate, features.EnableOssfs2Recovery, tt.enableRecovery)
			featuregatetesting.SetFeatureGateDuringTest(t, features.FunctionalMutableFeatureGate, features.EnableFUSEFdPassing, tt.enableFdPass)

			result := mustParseOptions(t, baseOpts, baseSecrets, nil, "vol-1", true, m)
			assert.Equal(t, tt.wantRecovery, result.Recovery)
			assert.Equal(t, tt.wantFdPassing, result.FdPassing)
		})
	}
}

func TestParseOptions_FeatureGate_OssfsBypass(t *testing.T) {
	// For ossfs, feature gates should NOT set recovery/fd-passing
	featuregatetesting.SetFeatureGateDuringTest(t, features.FunctionalMutableFeatureGate, features.EnableOssfs2Recovery, true)
	featuregatetesting.SetFeatureGateDuringTest(t, features.FunctionalMutableFeatureGate, features.EnableFUSEFdPassing, true)

	opts := map[string]string{
		"bucket":   "test-bucket",
		"url":      "oss-cn-hangzhou.aliyuncs.com",
		"fuseType": mounterutils.OssFsType,
	}
	secrets := map[string]string{
		AkID:     "test-akid",
		AkSecret: "test-aksecret",
	}

	result := mustParseOptions(t, opts, secrets, nil, "vol-1", true, m)
	assert.False(t, result.Recovery)
	assert.False(t, result.FdPassing)
}

func Test_checkOssOptions_fdPassingRecoveryCapability(t *testing.T) {
	fakeMeta := metadata.NewMetadata()
	ossfs, _ := ossfpm.GetFuseMounter(mounterutils.OssFsType, utils.Config{}, fakeMeta)
	ossfs2, _ := ossfpm.GetFuseMounter(mounterutils.OssFs2Type, utils.Config{}, fakeMeta)
	fusePodManagers := map[string]*ossfpm.OSSFusePodManager{
		mounterutils.OssFsType:  ossfpm.NewOSSFusePodManager(ossfs, nil, false),
		mounterutils.OssFs2Type: ossfpm.NewOSSFusePodManager(ossfs2, nil, false),
	}

	tests := []struct {
		name    string
		opts    *ossfpm.Options
		errType error
	}{
		{
			name: "ossfs with fd-passing should fail",
			opts: &ossfpm.Options{
				URL:       "1.1.1.1",
				Bucket:    "aliyun",
				Path:      "/path",
				FuseType:  mounterutils.OssFsType,
				FdPassing: true,
				AccessKey: ossfpm.AccessKey{AkID: "11111", AkSecret: "22222"},
			},
			errType: ParamError,
		},
		{
			name: "ossfs with recovery should fail",
			opts: &ossfpm.Options{
				URL:       "1.1.1.1",
				Bucket:    "aliyun",
				Path:      "/path",
				FuseType:  mounterutils.OssFsType,
				Recovery:  true,
				AccessKey: ossfpm.AccessKey{AkID: "11111", AkSecret: "22222"},
			},
			errType: ParamError,
		},
		{
			name: "ossfs2 with fd-passing should pass",
			opts: &ossfpm.Options{
				URL:       "1.1.1.1",
				Bucket:    "aliyun",
				Path:      "/path",
				FuseType:  mounterutils.OssFs2Type,
				FdPassing: true,
				AccessKey: ossfpm.AccessKey{AkID: "11111", AkSecret: "22222"},
			},
			errType: nil,
		},
		{
			name: "ossfs2 with recovery should pass",
			opts: &ossfpm.Options{
				URL:       "1.1.1.1",
				Bucket:    "aliyun",
				Path:      "/path",
				FuseType:  mounterutils.OssFs2Type,
				Recovery:  true,
				FdPassing: true,
				AccessKey: ossfpm.AccessKey{AkID: "11111", AkSecret: "22222"},
			},
			errType: nil,
		},
		{
			name: "ossfs without fd-passing or recovery should pass",
			opts: &ossfpm.Options{
				URL:       "1.1.1.1",
				Bucket:    "aliyun",
				Path:      "/path",
				FuseType:  mounterutils.OssFsType,
				AccessKey: ossfpm.AccessKey{AkID: "11111", AkSecret: "22222"},
			},
			errType: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkOssOptions(tt.opts, fusePodManagers[tt.opts.FuseType])
			assert.ErrorIs(t, err, tt.errType)
		})
	}
}

func TestMountOptionsPipeline_Regression(t *testing.T) {
	t.Setenv("REGION_ID", "cn-beijing")
	t.Setenv("DEFAULT_OSSFS2_OPTIONS", "log_dir=/var/log/env,log_level=warn")
	fakeMeta := metadata.NewMetadata()

	ossfs1Fuse, _ := ossfpm.GetFuseMounter(mounterutils.OssFsType, utils.Config{}, fakeMeta)
	ossfs1Fpm := ossfpm.NewOSSFusePodManager(ossfs1Fuse, nil, false)
	ossfs2Fuse, _ := ossfpm.GetFuseMounter(mounterutils.OssFs2Type, utils.Config{}, fakeMeta)
	ossfs2Fpm := ossfpm.NewOSSFusePodManager(ossfs2Fuse, nil, false)

	tests := []struct {
		name       string
		fuseType   string
		fpm        *ossfpm.OSSFusePodManager
		otherOpts  string
		mountFlags []string
		readOnly   bool
		fdPassing  bool
		envOptions string
		defaults   *fpm.MountOptionDefaults
		wantErr    string
		check      func(t *testing.T, options []string, mountFlags []string)
	}{
		{
			name:       "ossfs1: Readonly + MountFlags=[rw] — rw before ro (libfuse2 last-wins → readonly)",
			fuseType:   mounterutils.OssFsType,
			fpm:        ossfs1Fpm,
			mountFlags: []string{"rw"},
			readOnly:   true,
			check: func(t *testing.T, options []string, _ []string) {
				rwIdx, roIdx := -1, -1
				for i, o := range options {
					if o == "rw" {
						rwIdx = i
					}
					if o == "ro" {
						roIdx = i
					}
				}
				assert.True(t, rwIdx >= 0, "rw should be in options: %v", options)
				assert.True(t, roIdx >= 0, "ro should be in options: %v", options)
				assert.True(t, rwIdx < roIdx,
					"rw (MountFlags) must precede ro (generated) for libfuse2 last-wins: %v", options)
			},
		},
		{
			name:     "ossfs1: no MountFlags + Readonly — only ro, no rw",
			fuseType: mounterutils.OssFsType,
			fpm:      ossfs1Fpm,
			readOnly: true,
			check: func(t *testing.T, options []string, _ []string) {
				for _, o := range options {
					assert.NotEqual(t, "rw", o, "no rw without MountFlags: %v", options)
				}
				assert.Contains(t, options, "ro")
			},
		},
		{
			name:       "ossfs1: MountFlags=[nodev,nosuid] — flags present in options",
			fuseType:   mounterutils.OssFsType,
			fpm:        ossfs1Fpm,
			mountFlags: []string{"nodev", "nosuid"},
			check: func(t *testing.T, options []string, _ []string) {
				assert.Contains(t, options, "nodev")
				assert.Contains(t, options, "nosuid")
			},
		},
		{
			name:       "ossfs2: MountFlags=[rw] — NOT in daemon options, returned separately",
			fuseType:   mounterutils.OssFs2Type,
			fpm:        ossfs2Fpm,
			mountFlags: []string{"rw"},
			fdPassing:  true,
			check: func(t *testing.T, options []string, flags []string) {
				for _, o := range options {
					assert.NotEqual(t, "rw", o, "ossfs2 daemon options must not contain mountFlags: %v", options)
				}
				assert.Equal(t, []string{"rw"}, flags)
			},
		},
		{
			name:       "ossfs2 with fd-passing: PV flags remain separate from daemon options",
			fuseType:   mounterutils.OssFs2Type,
			fpm:        ossfs2Fpm,
			mountFlags: []string{"nodev", "nosuid"},
			fdPassing:  true,
			otherOpts:  "-o log_level=debug",
			check: func(t *testing.T, options []string, flags []string) {
				assert.NotContains(t, options, "nodev")
				assert.NotContains(t, options, "nosuid")
				assert.Contains(t, options, "log_level=debug")
				assert.Contains(t, options, "log_level=warn")
				assert.Contains(t, options, "log_dir=/var/log/env")
				assert.Equal(t, []string{"nodev", "nosuid"}, flags)
			},
		},
		{
			name:       "ossfs2 without fd-passing: default kernel flags are omitted and PV daemon options win",
			fuseType:   mounterutils.OssFs2Type,
			fpm:        ossfs2Fpm,
			mountFlags: []string{"rw", "nodev", "nosuid", "log_dir=/var/log/pv", "ro=false"},
			otherOpts:  "-o log_dir=/var/log/other,log_level=debug,ro=true",
			defaults:   &fpm.MountOptionDefaults{LogDir: "syslog"},
			check: func(t *testing.T, options []string, flags []string) {
				assert.Equal(t, []string{
					"log_dir=/var/log/pv", "ro=false", "log_level=debug",
					"oss_endpoint=1.1.1.1", "oss_bucket=test-bucket",
					"oss_bucket_prefix=/", "oss_region=cn-beijing", "use_metrics=true",
				}, options)
				assert.Empty(t, flags)
			},
		},
		{
			name:       "ossfs2 MicroVM runtime default applies when log_dir is absent",
			fuseType:   mounterutils.OssFs2Type,
			fpm:        ossfs2Fpm,
			envOptions: "log_level=warn",
			defaults:   &fpm.MountOptionDefaults{LogDir: "syslog"},
			check: func(t *testing.T, options []string, _ []string) {
				assert.Contains(t, options, "log_dir=syslog")
			},
		},
		{
			name:       "ossfs2 without fd-passing: effective read-only overrides PV noro",
			fuseType:   mounterutils.OssFs2Type,
			fpm:        ossfs2Fpm,
			mountFlags: []string{"rw", "nodev", "nosuid", "ro=false", "noro"},
			otherOpts:  "-o ro=false",
			readOnly:   true,
			check: func(t *testing.T, options []string, flags []string) {
				assert.Equal(t, []string{
					"ro=false", "noro", "oss_endpoint=1.1.1.1", "oss_bucket=test-bucket",
					"oss_bucket_prefix=/", "oss_region=cn-beijing",
					"log_dir=/var/log/env", "log_level=warn", "use_metrics=true", "ro=true",
				}, options)
				assert.Empty(t, flags)
			},
		},
		{
			name:      "ossfs2 without fd-passing: effective read-only overrides otherOpts noro",
			fuseType:  mounterutils.OssFs2Type,
			fpm:       ossfs2Fpm,
			otherOpts: "-o noro",
			readOnly:  true,
			check: func(t *testing.T, options []string, _ []string) {
				require.Contains(t, options, "noro")
				assert.Equal(t, "ro=true", options[len(options)-1])
			},
		},
		{
			name:       "ossfs2 without fd-passing: effective read-only overrides environment noro",
			fuseType:   mounterutils.OssFs2Type,
			fpm:        ossfs2Fpm,
			envOptions: "noro",
			readOnly:   true,
			check: func(t *testing.T, options []string, _ []string) {
				require.Contains(t, options, "noro")
				assert.Equal(t, "ro=true", options[len(options)-1])
			},
		},
		{
			name:       "ossfs2 without fd-passing: PV ro=true overrides otherOpts ro=false",
			fuseType:   mounterutils.OssFs2Type,
			fpm:        ossfs2Fpm,
			mountFlags: []string{"ro=true"},
			otherOpts:  "-o ro=false",
			check: func(t *testing.T, options []string, flags []string) {
				assert.Contains(t, options, "ro=true")
				assert.NotContains(t, options, "ro=false")
				assert.Empty(t, flags)
			},
		},
		{
			name:     "ossfs2: no MountFlags — empty flags",
			fuseType: mounterutils.OssFs2Type,
			fpm:      ossfs2Fpm,
			check: func(t *testing.T, _ []string, flags []string) {
				assert.Empty(t, flags)
			},
		},
		{
			name:       "ossfs2 rejects a PV prefix conflicting with the resolved path",
			fuseType:   mounterutils.OssFs2Type,
			fpm:        ossfs2Fpm,
			mountFlags: []string{"oss_bucket_prefix=/shared"},
			wantErr:    `PV spec.mountOptions: option "oss_bucket_prefix" conflicts`,
		},
		{
			name:      "ossfs2 rejects a conflicting otherOpts bucket even with fd-passing",
			fuseType:  mounterutils.OssFs2Type,
			fpm:       ossfs2Fpm,
			otherOpts: "-o oss_bucket=another-bucket",
			fdPassing: true,
			wantErr:   `volumeAttributes.otherOpts: option "oss_bucket" conflicts`,
		},
		{
			name:       "ossfs2 keeps one copy of each matching target option",
			fuseType:   mounterutils.OssFs2Type,
			fpm:        ossfs2Fpm,
			mountFlags: []string{"oss_bucket=test-bucket", "log_level=debug"},
			otherOpts:  "-o oss_bucket_prefix=/",
			check: func(t *testing.T, options []string, flags []string) {
				assert.Equal(t, []string{
					"log_level=debug", "oss_endpoint=1.1.1.1", "oss_bucket=test-bucket",
					"oss_bucket_prefix=/", "oss_region=cn-beijing",
					"log_dir=/var/log/env", "use_metrics=true",
				}, options)
				assert.Empty(t, flags)
			},
		},
		{
			name:       "ossfs2 rejects a PV access key secret",
			fuseType:   mounterutils.OssFs2Type,
			fpm:        ossfs2Fpm,
			mountFlags: []string{"oss_access_key_secret=test-sensitive-value"},
			wantErr:    `PV spec.mountOptions: option "oss_access_key_secret" is reserved`,
		},
		{
			name:      "ossfs2 rejects an otherOpts config file",
			fuseType:  mounterutils.OssFs2Type,
			fpm:       ossfs2Fpm,
			otherOpts: "-o conf=/tmp/test-sensitive-value",
			wantErr:   `volumeAttributes.otherOpts: option "conf" is reserved`,
		},
		{
			name:       "ossfs2 rejects a PV gflags config file",
			fuseType:   mounterutils.OssFs2Type,
			fpm:        ossfs2Fpm,
			mountFlags: []string{"flagfile=/tmp/test-sensitive-value"},
			wantErr:    `PV spec.mountOptions: option "flagfile" is reserved`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envOptions != "" {
				t.Setenv("DEFAULT_OSSFS2_OPTIONS", tt.envOptions)
			}
			opt := &ossfpm.Options{
				URL:    "1.1.1.1",
				Bucket: "test-bucket",
				Path:   "/",
				AccessKey: ossfpm.AccessKey{
					AkID:     "ak",
					AkSecret: "sk",
				},
				FuseType:   tt.fuseType,
				OtherOpts:  tt.otherOpts,
				ReadOnly:   tt.readOnly,
				SigVersion: "v4",
			}
			var cap *csi.VolumeCapability
			if len(tt.mountFlags) > 0 || tt.readOnly {
				mount := &csi.VolumeCapability_MountVolume{MountFlags: tt.mountFlags}
				cap = &csi.VolumeCapability{
					AccessType: &csi.VolumeCapability_Mount{Mount: mount},
				}
				if tt.readOnly {
					cap.AccessMode = &csi.VolumeCapability_AccessMode{
						Mode: csi.VolumeCapability_AccessMode_SINGLE_NODE_READER_ONLY,
					}
				}
			}

			options, flags, err := makeMountOptionsAndFlags(opt, tt.fpm, fakeMeta, cap, tt.fdPassing, tt.defaults)
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				assert.NotContains(t, err.Error(), "test-sensitive-value")
				return
			}
			require.NoError(t, err)

			t.Logf("options: %v", options)
			t.Logf("flags: %v", flags)
			tt.check(t, options, flags)
		})
	}
}
