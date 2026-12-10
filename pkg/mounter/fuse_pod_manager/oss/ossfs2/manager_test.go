package ossfs2

import (
	"context"
	"fmt"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cloud/metadata"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/features"
	fpm "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/fuse_pod_manager"
	ossfpm "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/fuse_pod_manager/oss"
	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/utils/ptr"
)

func TestRRSADNSPolicy(t *testing.T) {
	for _, test := range []struct {
		name, endpoint   string
		configured, want corev1.DNSPolicy
	}{
		{name: "direct STS"},
		{name: "proxy default", endpoint: "https://proxy.ns.svc", want: corev1.DNSClusterFirstWithHostNet},
		{name: "explicit policy", endpoint: "https://proxy.ns.svc", configured: corev1.DNSDefault, want: corev1.DNSDefault},
	} {
		t.Run(test.name, func(t *testing.T) {
			mounter := &fuseOssfs{}
			spec, err := mounter.buildPodSpec(&fpm.FusePodContext{
				AuthConfig:        &fpm.AuthConfig{RRSAEndpoint: test.endpoint},
				PodTemplateConfig: &fpm.PodTemplateConfig{DnsPolicy: test.configured},
			}, "/target")
			require.NoError(t, err)
			assert.Equal(t, test.want, spec.DNSPolicy)
		})
	}
}

func TestRRSACAMount(t *testing.T) {
	for _, secret := range []string{"", "proxy-ca"} {
		t.Run(secret, func(t *testing.T) {
			mounter := &fuseOssfs{}
			config := &fpm.FusePodContext{AuthConfig: &fpm.AuthConfig{
				AuthType: ossfpm.AuthTypeRRSA, RrsaConfig: &fpm.RrsaConfig{}, RRSACaSecret: secret,
			}}
			var spec corev1.PodSpec
			var container corev1.Container
			mounter.buildAuthSpec(config, "target", &spec, &container)
			options, err := mounter.getAuthOptions(&ossfpm.Options{
				AuthType: ossfpm.AuthTypeRRSA, RRSAEndpoint: "https://proxy.example.com", RRSACaSecret: secret,
			}, "")
			if !assert.NoError(t, err) {
				return
			}
			const caOption = "rrsa_ca_file=/etc/ssl/certs/rrsa-ca/ca.crt"
			if secret == "" {
				assert.NotContains(t, options, caOption)
				assert.Len(t, spec.Volumes, 1)
				assert.Len(t, container.VolumeMounts, 1)
				return
			}
			assert.Contains(t, options, caOption)
			assert.Contains(t, spec.Volumes, corev1.Volume{
				Name: "rrsa-ca",
				VolumeSource: corev1.VolumeSource{Secret: &corev1.SecretVolumeSource{
					SecretName: secret,
					Items:      []corev1.KeyToPath{{Key: "ca.crt", Path: "ca.crt", Mode: new(int32(0644))}},
				}},
			})
			assert.Contains(t, container.VolumeMounts, corev1.VolumeMount{
				Name: "rrsa-ca", MountPath: "/etc/ssl/certs/rrsa-ca", ReadOnly: true,
			})
		})
	}
}

func TestPrecheckAuthConfig_ossfs2(t *testing.T) {
	fakeMeta := metadata.NewMetadata()
	fakeOssfs := NewFuseOssfs(utils.Config{}, fakeMeta)
	tests := []struct {
		name     string
		opts     *ossfpm.Options
		wantErr  bool
		setupEnv func(t *testing.T)
	}{
		{
			name: "invalid authtype",
			opts: &ossfpm.Options{
				AuthType: ossfpm.AuthTypeCSS,
			},
			wantErr: true,
		},
		{
			name: "valid sts",
			opts: &ossfpm.Options{
				AuthType: ossfpm.AuthTypeSTS,
				RoleName: "test",
			},
			wantErr: false,
		},
		{
			name: "invalid sts",
			opts: &ossfpm.Options{
				AuthType: ossfpm.AuthTypeSTS,
			},
			wantErr: true,
		},
		{
			name: "invalid rrsa",
			opts: &ossfpm.Options{
				AuthType: ossfpm.AuthTypeRRSA,
			},
			wantErr: true,
		},
		{
			name: "valid rrsa",
			opts: &ossfpm.Options{
				AuthType: ossfpm.AuthTypeRRSA,
				RoleName: "test",
			},
			wantErr: false,
		},
		{
			name: "use assumeRole with non-RRSA authType",
			opts: &ossfpm.Options{
				AssumeRoleArn: "test-assume-role-arn",
			},
			wantErr: true,
		},
		{
			name: "empty aksecret",
			opts: &ossfpm.Options{
				AccessKey: ossfpm.AccessKey{
					AkID:     "test-ak",
					AkSecret: "",
				},
			},
			wantErr: true,
		},
		{
			name: "success - aksk",
			opts: &ossfpm.Options{
				AccessKey: ossfpm.AccessKey{
					AkID:     "test-ak",
					AkSecret: "test-ak-secret",
				},
			},
			wantErr: false,
		},
		{
			name: "success - secretref",
			opts: &ossfpm.Options{
				SecretRef: "test-secret-ref",
			},
			wantErr: false,
		},
		{
			name: "conflict between SecurityToken and SecretRef",
			opts: &ossfpm.Options{
				TokenSecret: ossfpm.TokenSecret{
					SecurityToken: "token",
				},
				SecretRef: "secret",
			},
			wantErr: true,
		},
		{
			name: "conflict between SecurityToken and AccessKey",
			opts: &ossfpm.Options{
				AccessKey: ossfpm.AccessKey{
					AkID: "11111",
				},
				TokenSecret: ossfpm.TokenSecret{
					SecurityToken: "token",
				},
			},
			wantErr: true,
		},
		{
			name: "success with SecurityToken only",
			opts: &ossfpm.Options{
				TokenSecret: ossfpm.TokenSecret{
					AccessKeyId:     "akid",
					AccessKeySecret: "aksecret",
					SecurityToken:   "token",
				},
			},
			wantErr: false,
		},
		{
			name:    "success with RundCSIProtocol3 enabled",
			opts:    &ossfpm.Options{},
			wantErr: false,
		},
		{
			name: "agent-identity: missing sandboxId",
			opts: &ossfpm.Options{
				AuthType:                ossfpm.AuthTypeAgentIdentity,
				SandboxCredProviderName: "aliyun-one",
			},
			wantErr: true,
		},
		{
			name: "agent-identity: missing sandboxCredProviderName",
			opts: &ossfpm.Options{
				AuthType:  ossfpm.AuthTypeAgentIdentity,
				SandboxId: "sandbox-123",
			},
			wantErr: true,
		},
		{
			name: "agent-identity: env not set",
			opts: &ossfpm.Options{
				AuthType:                ossfpm.AuthTypeAgentIdentity,
				SandboxId:               "sandbox-123",
				SandboxCredProviderName: "aliyun-one",
			},
			wantErr: true,
		},
		{
			name: "agent-identity: success",
			opts: &ossfpm.Options{
				AuthType:                ossfpm.AuthTypeAgentIdentity,
				SandboxId:               "sandbox-123",
				SandboxCredProviderName: "aliyun-one",
			},
			setupEnv: func(t *testing.T) {
				t.Setenv("AGENT_IDENTITY_ENDPOINT", "https://a-endpoint-for-agent-identity.aliyuncs.com")
				t.Setenv("AGENT_IDENTITY_TOKEN_DIR", "/a/path/to/agent-token")
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setupEnv != nil {
				tt.setupEnv(t)
			}
			// Enable RundCSIProtocol3 for the specific test case
			if tt.name == "success with RundCSIProtocol3 enabled" {
				err := features.FunctionalMutableFeatureGate.Set(fmt.Sprintf("%s=true", features.RundCSIProtocol3))
				require.NoError(t, err)
				defer func() {
					_ = features.FunctionalMutableFeatureGate.Set(fmt.Sprintf("%s=false", features.RundCSIProtocol3))
				}()
			}
			err := fakeOssfs.PrecheckAuthConfig(tt.opts, true)
			assert.Equal(t, tt.wantErr, err != nil)
		})

	}
}

func TestMakeAuthConfig_ossfs2(t *testing.T) {
	t.Setenv("CLUSTER_ID", "cluster-id")
	t.Setenv("ALIBABA_CLOUD_ACCOUNT_ID", "account-id")
	fakeMeta := metadata.NewMetadata()
	fakeOssfs := NewFuseOssfs(utils.Config{}, fakeMeta)
	tests := []struct {
		name    string
		options *ossfpm.Options
		wantCfg *fpm.AuthConfig
		wantErr bool
	}{
		{
			"sts",
			&ossfpm.Options{
				AuthType: ossfpm.AuthTypeSTS,
				RoleName: "test-role-name",
			},
			&fpm.AuthConfig{
				AuthType: ossfpm.AuthTypeSTS,
				RoleName: "test-role-name",
			},
			false,
		},
		{
			"aksk",
			&ossfpm.Options{
				AccessKey: ossfpm.AccessKey{
					AkID:     "test-ak",
					AkSecret: "test-ak-secret",
				},
			},
			&fpm.AuthConfig{
				Secrets: map[string]string{
					mounterutils.GetPasswdFileName(fakeOssfs.Name()): fmt.Sprintf("--oss_access_key_id=%s\n--oss_access_key_secret=%s", "test-ak", "test-ak-secret"),
				},
			},
			false,
		},
		{
			"secretref",
			&ossfpm.Options{
				SecretRef: "test-secretref",
			},
			&fpm.AuthConfig{
				SecretRef: "test-secretref",
			},
			false,
		},
		{
			"rrsa with rolename",
			&ossfpm.Options{
				AuthType: ossfpm.AuthTypeRRSA,
				RoleName: "test-role",
			},
			&fpm.AuthConfig{
				AuthType: ossfpm.AuthTypeRRSA,
				RrsaConfig: &fpm.RrsaConfig{
					ServiceAccountName: fpm.FuseServiceAccountName,
					RoleArn:            "acs:ram::account-id:role/test-role",
					OidcProviderArn:    "acs:ram::account-id:oidc-provider/ack-rrsa-cluster-id",
				},
			},
			false,
		},
		{
			"rrsa with arns",
			&ossfpm.Options{
				AuthType:           ossfpm.AuthTypeRRSA,
				ServiceAccountName: "test-sa",
				RoleArn:            "test-role-arn",
				OidcProviderArn:    "test-oidc-provider-arn",
				AssumeRoleArn:      "test-assume-role-arn",
			},
			&fpm.AuthConfig{
				AuthType: ossfpm.AuthTypeRRSA,
				RrsaConfig: &fpm.RrsaConfig{
					ServiceAccountName: "test-sa",
					RoleArn:            "test-role-arn",
					OidcProviderArn:    "test-oidc-provider-arn",
					AssumeRoleArn:      "test-assume-role-arn",
				},
			},
			false,
		},
		{
			"TokenSecret_republish_token_rotate",
			&ossfpm.Options{
				TokenSecret: ossfpm.TokenSecret{
					AccessKeyId:     "test-akid",
					AccessKeySecret: "test-aksecret",
					SecurityToken:   "test-token",
					Expiration:      "2024-01-01T00:00:00Z",
				},
			},
			&fpm.AuthConfig{
				Secrets: map[string]string{
					mounterutils.KeyAccessKeyId:     "test-akid",
					mounterutils.KeyAccessKeySecret: "test-aksecret",
					mounterutils.KeySecurityToken:   "test-token",
					mounterutils.KeyExpiration:      "2024-01-01T00:00:00Z",
				},
			},
			false,
		},
		{
			"AuthTypeAgentIdentity",
			&ossfpm.Options{
				AuthType:                ossfpm.AuthTypeAgentIdentity,
				SandboxId:               "sandbox-123",
				SandboxCredProviderName: "aliyun-one",
			},
			&fpm.AuthConfig{
				AuthType: ossfpm.AuthTypeAgentIdentity,
				AgentIdentityConfig: &fpm.AgentIdentityConfig{
					CredProviderName: "aliyun-one",
					SandboxId:        "sandbox-123",
				},
			},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotCfg, err := fakeOssfs.MakeAuthConfig(tt.options, fakeMeta)
			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, tt.wantCfg, gotCfg)
		})
	}
}

func TestMakeMountOptions_ossfs2(t *testing.T) {
	tests := []struct {
		name          string
		opts          *ossfpm.Options
		region        string
		expected      []string
		expectedError bool
		setupEnv      func(t *testing.T)
	}{
		{
			name: "ro",
			opts: &ossfpm.Options{
				AccessKey: ossfpm.AccessKey{
					AkID:     "test-ak",
					AkSecret: "test-ak-secret",
				},
				Bucket:   "test-bucket",
				Path:     "/",
				URL:      "oss://test-bucket/",
				ReadOnly: true,
			},
			expected: []string{
				"oss_endpoint=oss://test-bucket/",
				"oss_bucket=test-bucket",
				"oss_bucket_prefix=/",
				"ro=true",
			},
		},
		{
			name: "sigv4",
			opts: &ossfpm.Options{
				AccessKey: ossfpm.AccessKey{
					AkID:     "test-ak",
					AkSecret: "test-ak-secret",
				},
				Bucket:     "test-bucket",
				Path:       "/",
				URL:        "oss://test-bucket/",
				SigVersion: ossfpm.SigV4,
			},
			region: "test-region",
			expected: []string{
				"oss_endpoint=oss://test-bucket/",
				"oss_bucket=test-bucket",
				"oss_bucket_prefix=/",
				"oss_region=test-region",
			},
		},
		{
			name: "sigv4 with explicit region",
			opts: &ossfpm.Options{
				AccessKey: ossfpm.AccessKey{
					AkID:     "test-ak",
					AkSecret: "test-ak-secret",
				},
				Bucket:     "test-bucket",
				Path:       "/",
				URL:        "oss://test-bucket/",
				Region:     "cn-shanghai",
				SigVersion: ossfpm.SigV4,
			},
			region: "cn-beijing",
			expected: []string{
				"oss_endpoint=oss://test-bucket/",
				"oss_bucket=test-bucket",
				"oss_bucket_prefix=/",
				"oss_region=cn-shanghai",
			},
		},
		{
			name: "sigv4 with region parsed from URL",
			opts: &ossfpm.Options{
				AccessKey: ossfpm.AccessKey{
					AkID:     "test-ak",
					AkSecret: "test-ak-secret",
				},
				Bucket:     "test-bucket",
				Path:       "/",
				URL:        "https://oss-cn-hangzhou-internal.aliyuncs.com",
				SigVersion: ossfpm.SigV4,
			},
			expected: []string{
				"oss_endpoint=https://oss-cn-hangzhou-internal.aliyuncs.com",
				"oss_bucket=test-bucket",
				"oss_bucket_prefix=/",
				"oss_region=cn-hangzhou",
			},
		},
		{
			name: "sigv4 with empty region",
			opts: &ossfpm.Options{
				AccessKey: ossfpm.AccessKey{
					AkID:     "test-ak",
					AkSecret: "test-ak-secret",
				},
				Bucket:     "test-bucket",
				Path:       "/",
				URL:        "oss://test-bucket/",
				SigVersion: ossfpm.SigV4,
			},
			expectedError: true,
		},
		{
			name: "region without sigversion implies v4",
			opts: &ossfpm.Options{
				AccessKey: ossfpm.AccessKey{
					AkID:     "test-ak",
					AkSecret: "test-ak-secret",
				},
				Bucket: "test-bucket",
				Path:   "/",
				URL:    "oss://test-bucket/",
				Region: "cn-hangzhou",
			},
			expected: []string{
				"oss_endpoint=oss://test-bucket/",
				"oss_bucket=test-bucket",
				"oss_bucket_prefix=/",
				"oss_region=cn-hangzhou",
			},
			expectedError: false,
		},
		{
			name: "region with explicit sigv1 does not use v4",
			opts: &ossfpm.Options{
				AccessKey: ossfpm.AccessKey{
					AkID:     "test-ak",
					AkSecret: "test-ak-secret",
				},
				Bucket:     "test-bucket",
				Path:       "/",
				URL:        "oss://test-bucket/",
				Region:     "cn-hangzhou",
				SigVersion: ossfpm.SigV1,
			},
			expected: []string{
				"oss_endpoint=oss://test-bucket/",
				"oss_bucket=test-bucket",
				"oss_bucket_prefix=/",
			},
			expectedError: false,
		},
		{
			name: "secretref",
			opts: &ossfpm.Options{
				SecretRef: "test-secretref",
				FuseType:  "ossfs2",
				Bucket:    "test-bucket",
				Path:      "/",
				URL:       "oss://test-bucket/",
			},
			expected: []string{
				"oss_endpoint=oss://test-bucket/",
				"oss_bucket=test-bucket",
				"oss_bucket_prefix=/",
				"oss_sts_multi_conf_ak_file=/etc/ossfs2/passwd-ossfs2/AccessKeyId",
				"oss_sts_multi_conf_sk_file=/etc/ossfs2/passwd-ossfs2/AccessKeySecret",
				"oss_sts_multi_conf_token_file=/etc/ossfs2/passwd-ossfs2/SecurityToken",
			},
			expectedError: false,
		},
		{
			name: "metrics top",
			opts: &ossfpm.Options{
				AccessKey: ossfpm.AccessKey{
					AkID:     "test-ak",
					AkSecret: "test-ak-secret",
				},
				Bucket:     "test-bucket",
				Path:       "/",
				URL:        "oss://test-bucket/",
				MetricsTop: "5",
			},
			expected: []string{
				"oss_endpoint=oss://test-bucket/",
				"oss_bucket=test-bucket",
				"oss_bucket_prefix=/",
				"use_metrics=true",
				"metrics_top=5",
			},
		},
		{
			name: "agenticBucket with BucketSpace",
			opts: &ossfpm.Options{
				AccessKey: ossfpm.AccessKey{
					AkID:     "test-ak",
					AkSecret: "test-ak-secret",
				},
				AgenticBucket: "my-agentic-xxx-ab-apsr",
				BucketSpace:   "my-space-xxx-bs-apsr",
				Path:          "/data",
				URL:           "oss://test-endpoint/",
			},
			expected: []string{
				"oss_endpoint=oss://test-endpoint/",
				"oss_bucket=my-space-xxx-bs-apsr",
				"oss_bucket_prefix=/data",
				"auto_create_bucket=true",
				"agentic_bucket=my-agentic-xxx-ab-apsr",
			},
		},
		{
			name: "AuthTypeAgentIdentity",
			opts: &ossfpm.Options{
				Bucket:                  "test-bucket",
				Path:                    "/",
				URL:                     "oss://test-bucket/",
				AuthType:                ossfpm.AuthTypeAgentIdentity,
				SandboxId:               "sandbox-123",
				SandboxCredProviderName: "aliyun-one",
			},
			expected: []string{
				"oss_endpoint=oss://test-bucket/",
				"oss_bucket=test-bucket",
				"oss_bucket_prefix=/",
				"agent_identity_endpoint=https://a-endpoint-for-agent-identity.aliyuncs.com",
				"agent_identity_token_file=/a/path/to/agent-token/sandbox-123.token",
				"agent_identity_cred_provider=aliyun-one",
			},
			setupEnv: func(t *testing.T) {
				t.Setenv("AGENT_IDENTITY_ENDPOINT", "https://a-endpoint-for-agent-identity.aliyuncs.com")
				t.Setenv("AGENT_IDENTITY_TOKEN_DIR", "/a/path/to/agent-token")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setupEnv != nil {
				tt.setupEnv(t)
			}
			t.Setenv("REGION_ID", tt.region)
			fakeMeta := metadata.NewMetadata()
			fakeOssfs := NewFuseOssfs(utils.Config{}, fakeMeta)
			opts, err := fakeOssfs.MakeMountOptions(tt.opts, fakeMeta)
			assert.Equal(t, tt.expectedError, err != nil)
			assert.Equal(t, tt.expected, opts)
		})
	}
}

func TestAddDefaultMountOptions_ossfs2(t *testing.T) {
	fakeMeta := metadata.NewMetadata()
	fakeInter := NewFuseOssfs(utils.Config{}, fakeMeta)
	fakeOssfs, ok := fakeInter.(*fuseOssfs)
	if !ok {
		t.Fatalf("failed to cast to fuseOssfs")
	}
	tests := []struct {
		name        string
		options     []string
		defaults    *fpm.MountOptionDefaults
		config      *fpm.FuseContainerConfig
		defaultOpts string
		want        []string
	}{
		{
			name:    "empty option, empty config",
			options: []string{"others"},
			want:    []string{"others", "log_level=info", "log_dir=/dev/stdout", "use_metrics=true"},
		},
		{
			name:    "set option",
			options: []string{"others", "log_level=debug", "log_dir=/tmp/ossfs2", "others", "use_metrics=false"},
			want:    []string{"others", "log_level=debug", "log_dir=/tmp/ossfs2", "others", "use_metrics=false"},
		},
		{
			name: "set option, set config",
			config: &fpm.FuseContainerConfig{
				Dbglevel: fpm.DebugLevelInfo,
			},
			options: []string{"others", "log_level=debug", "others"},
			want:    []string{"others", "log_level=debug", "others", "log_dir=/dev/stdout", "use_metrics=true"},
		},
		{
			name: "empty option, set config",
			config: &fpm.FuseContainerConfig{
				Dbglevel: fpm.DebugLevelDebug,
			},
			options: []string{"others"},
			want:    []string{"others", "log_level=debug", "log_dir=/dev/stdout", "use_metrics=true"},
		},
		{
			name: "empty option, invalid config",
			config: &fpm.FuseContainerConfig{
				Dbglevel: "invalid",
			},
			options: []string{"others"},
			want:    []string{"others", "log_level=info", "log_dir=/dev/stdout", "use_metrics=true"},
		},
		{
			name:        "default options",
			options:     nil,
			defaultOpts: "others,log_dir=/tmp/ossfs2",
			want:        []string{"others", "log_dir=/tmp/ossfs2", "log_level=info", "use_metrics=true"},
		},
		{
			name: "set metrics mode to disabled",
			config: &fpm.FuseContainerConfig{
				MetricsMode: fpm.MetricsModeDisabled,
			},
			want: []string{"log_level=info", "log_dir=/dev/stdout"},
		},
		{
			// MicroVM asks for syslog because its daemon is a bare node process
			// with no container stdout to collect.
			name:     "defaults.LogDir replaces the built-in log_dir",
			options:  []string{"others"},
			defaults: &fpm.MountOptionDefaults{LogDir: "syslog"},
			want:     []string{"others", "log_level=info", "log_dir=syslog", "use_metrics=true"},
		},
		{
			name:     "explicit log_dir outranks defaults.LogDir",
			options:  []string{"log_dir=/tmp/ossfs2"},
			defaults: &fpm.MountOptionDefaults{LogDir: "syslog"},
			want:     []string{"log_dir=/tmp/ossfs2", "log_level=info", "use_metrics=true"},
		},
		{
			name:        "env log_dir outranks defaults.LogDir",
			defaultOpts: "log_dir=/tmp/ossfs2",
			defaults:    &fpm.MountOptionDefaults{LogDir: "syslog"},
			want:        []string{"log_dir=/tmp/ossfs2", "log_level=info", "use_metrics=true"},
		},
		{
			name:     "empty defaults.LogDir keeps the built-in log_dir",
			options:  []string{"others"},
			defaults: &fpm.MountOptionDefaults{},
			want:     []string{"others", "log_level=info", "log_dir=/dev/stdout", "use_metrics=true"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeOssfs.config = fpm.FuseContainerConfig{}
			if tt.defaultOpts != "" {
				t.Setenv("DEFAULT_OSSFS2_OPTIONS", tt.defaultOpts)
			}
			if tt.config != nil {
				fakeOssfs.config = *tt.config
			}
			got := fakeOssfs.AddDefaultMountOptions(tt.options, tt.defaults)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestGetAuthOpttions_ossfs2(t *testing.T) {
	tests := []struct {
		name        string
		opts        *ossfpm.Options
		wantOptions []string
		setupEnv    func(t *testing.T)
	}{
		{
			name: "secretref",
			opts: &ossfpm.Options{
				SecretRef: "test-secret",
				FuseType:  "ossfs2",
			},
			wantOptions: []string{
				"oss_sts_multi_conf_ak_file=/etc/ossfs2/passwd-ossfs2/AccessKeyId",
				"oss_sts_multi_conf_sk_file=/etc/ossfs2/passwd-ossfs2/AccessKeySecret",
				"oss_sts_multi_conf_token_file=/etc/ossfs2/passwd-ossfs2/SecurityToken",
			},
		},
		{
			name: "aksk",
			opts: &ossfpm.Options{
				FuseType: "ossfs2",
				AccessKey: ossfpm.AccessKey{
					AkID:     "test-ak",
					AkSecret: "test-ak-secret",
				},
			},
		},
		{
			name: "rrsa",
			opts: &ossfpm.Options{
				FuseType:   "ossfs2",
				AuthType:   ossfpm.AuthTypeRRSA,
				ExternalId: "test-id",
			},
			wantOptions: []string{
				"rrsa_endpoint=https://sts-vpc.cn-hangzhou.aliyuncs.com",
			},
			setupEnv: func(t *testing.T) {
				t.Setenv("ALIBABA_CLOUD_NETWORK_TYPE", "vpc")
			},
		},
		{
			name: "rrsa with AssumeRoleArn and ExternalId",
			opts: &ossfpm.Options{
				FuseType:      "ossfs2",
				AuthType:      ossfpm.AuthTypeRRSA,
				AssumeRoleArn: "test-assume-role-arn",
				ExternalId:    "test-external-id",
			},
			wantOptions: []string{
				"rrsa_endpoint=https://sts-vpc.cn-hangzhou.aliyuncs.com",
				"assume_role_arn=test-assume-role-arn",
				"assume_role_external_id=test-external-id",
			},
			setupEnv: func(t *testing.T) {
				t.Setenv("ALIBABA_CLOUD_NETWORK_TYPE", "vpc")
			},
		},
		{
			name: "TokenSecret_republish_token_rotate",
			opts: &ossfpm.Options{
				FuseType: "ossfs2",
				TokenSecret: ossfpm.TokenSecret{
					AccessKeyId:     "test-akid",
					AccessKeySecret: "test-aksecret",
					SecurityToken:   "test-token",
					Expiration:      "2024-01-01T00:00:00Z",
				},
			},
			wantOptions: nil, // Returns nil as passwd_file option is made in mount-proxy server
		},
		{
			name: "agent-identity",
			opts: &ossfpm.Options{
				AuthType:                ossfpm.AuthTypeAgentIdentity,
				SandboxId:               "sandbox-123",
				SandboxCredProviderName: "aliyun-one",
			},
			wantOptions: []string{
				"agent_identity_endpoint=https://a-endpoint-for-agent-identity.aliyuncs.com",
				"agent_identity_token_file=/a/path/to/agent-token/sandbox-123.token",
				"agent_identity_cred_provider=aliyun-one",
			},
			setupEnv: func(t *testing.T) {
				t.Setenv("AGENT_IDENTITY_ENDPOINT", "https://a-endpoint-for-agent-identity.aliyuncs.com")
				t.Setenv("AGENT_IDENTITY_TOKEN_DIR", "/a/path/to/agent-token")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setupEnv != nil {
				tt.setupEnv(t)
			}
			fakeOssfs := &fuseOssfs{}
			opts, err := fakeOssfs.getAuthOptions(tt.opts, "cn-hangzhou")
			assert.NoError(t, err)
			assert.Equal(t, tt.wantOptions, opts)
		})
	}
}

func TestBuildAuthSpec_ossfs2(t *testing.T) {
	nodeName := "test-node-name"
	volumeId := "test-pv-name"
	authCfg := &fpm.AuthConfig{
		SecretRef: "test-secret-ref",
	}
	container := corev1.Container{
		Name:  "fuse-mounter",
		Image: "test-image",
		VolumeMounts: []corev1.VolumeMount{
			{
				Name:      "test-mounts",
				MountPath: "target",
			},
		},
	}
	targetVolume := corev1.Volume{
		Name: "test-mounts",
		VolumeSource: corev1.VolumeSource{
			HostPath: &corev1.HostPathVolumeSource{
				Path: "target",
				Type: ptr.To(corev1.HostPathDirectoryOrCreate),
			},
		},
	}
	spec := corev1.PodSpec{}
	spec.Volumes = []corev1.Volume{targetVolume}
	fakeOssfs := &fuseOssfs{}
	fakeOssfs.buildAuthSpec(&fpm.FusePodContext{
		Context:    context.Background(),
		Namespace:  mounterutils.LegacyFusePodNamespace,
		NodeName:   nodeName,
		VolumeId:   volumeId,
		AuthConfig: authCfg,
		FuseType:   "ossfs2",
	}, "target", &spec, &container)

	volumeMount := container.VolumeMounts[len(container.VolumeMounts)-1]
	assert.Equal(t, "passwd-ossfs2", volumeMount.Name)

	volume := spec.Volumes[len(spec.Volumes)-1]
	assert.Equal(t, "passwd-ossfs2", volume.Name)
	expectedItems := []corev1.KeyToPath{
		{
			Key:  "AccessKeyId",
			Path: "passwd-ossfs2/AccessKeyId",
			Mode: tea.Int32(0600),
		},
		{
			Key:  "AccessKeySecret",
			Path: "passwd-ossfs2/AccessKeySecret",
			Mode: tea.Int32(0600),
		},
		{
			Key:  "Expiration",
			Path: "passwd-ossfs2/Expiration",
			Mode: tea.Int32(0600),
		},
		{
			Key:  "SecurityToken",
			Path: "passwd-ossfs2/SecurityToken",
			Mode: tea.Int32(0600),
		},
	}
	assert.Equal(t, expectedItems, volume.Secret.Items)
	assert.Equal(t, "test-secret-ref", volume.Secret.SecretName)

	spec = corev1.PodSpec{}
	spec.Volumes = []corev1.Volume{targetVolume}
	rrsaCfg := fpm.RrsaConfig{
		OidcProviderArn: "test-oidc-provider-arn",
		RoleArn:         "test-role-arn",
	}
	authCfg.RrsaConfig = &rrsaCfg
	authCfg.AuthType = ossfpm.AuthTypeRRSA
	fakeOssfs.buildAuthSpec(&fpm.FusePodContext{
		Context:    context.Background(),
		Namespace:  mounterutils.LegacyFusePodNamespace,
		NodeName:   nodeName,
		VolumeId:   volumeId,
		AuthConfig: authCfg,
		FuseType:   mounterutils.OssFsType,
	}, "target", &spec, &container)

	assert.Equal(t, "rrsa-oidc-token", spec.Volumes[len(spec.Volumes)-1].Name)
	volumeMount = container.VolumeMounts[len(container.VolumeMounts)-1]
	assert.Contains(t, "/var/run/secrets/ack.alibabacloud.com/rrsa-tokens", volumeMount.MountPath)
	assert.Contains(t, "rrsa-oidc-token", volumeMount.Name)

	// Test agent identity - should be a no-op (no volumes/mounts added)
	spec = corev1.PodSpec{}
	spec.Volumes = []corev1.Volume{targetVolume}
	initialVolumeCount := len(spec.Volumes)
	initialMountCount := len(container.VolumeMounts)
	agentIdentityCfg := &fpm.AuthConfig{
		AuthType: ossfpm.AuthTypeAgentIdentity,
		AgentIdentityConfig: &fpm.AgentIdentityConfig{
			CredProviderName: "aliyun-one",
			SandboxId:        "sandbox-123",
		},
	}
	fakeOssfs.buildAuthSpec(&fpm.FusePodContext{
		Context:    context.Background(),
		Namespace:  mounterutils.LegacyFusePodNamespace,
		NodeName:   nodeName,
		VolumeId:   volumeId,
		AuthConfig: agentIdentityCfg,
		FuseType:   "ossfs2",
	}, "target", &spec, &container)

	// Agent identity is sandbox-only; no volumes/mounts should be added
	assert.Equal(t, initialVolumeCount, len(spec.Volumes), "agent identity should not add volumes")
	assert.Equal(t, initialMountCount, len(container.VolumeMounts), "agent identity should not add volume mounts")
}

func TestBuildPodSpec_PrivilegedMode(t *testing.T) {
	tests := []struct {
		name           string
		fdPassing      bool
		wantPrivileged bool
	}{
		{
			name:           "fd-passing disabled, privileged",
			fdPassing:      false,
			wantPrivileged: true,
		},
		{
			name:           "fd-passing enabled, non-privileged",
			fdPassing:      true,
			wantPrivileged: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fuseOssfs{}
			spec, err := f.buildPodSpec(&fpm.FusePodContext{
				FdPassing:         tt.fdPassing,
				PodTemplateConfig: &fpm.PodTemplateConfig{},
			}, "/mnt/target")
			require.NoError(t, err)
			require.Len(t, spec.Containers, 1)
			require.NotNil(t, spec.Containers[0].SecurityContext)
			require.NotNil(t, spec.Containers[0].SecurityContext.Privileged)
			assert.Equal(t, tt.wantPrivileged, *spec.Containers[0].SecurityContext.Privileged)
		})
	}
}
