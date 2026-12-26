package fuse_pod_manager

import (
	"testing"
	"time"

	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/features"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apiserrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	k8sver "k8s.io/apimachinery/pkg/util/version"
	"k8s.io/client-go/kubernetes/fake"
	clientgotesting "k8s.io/client-go/testing"
	"k8s.io/klog/v2/ktesting"
)

func Test_ExtractFuseContainerConfig(t *testing.T) {
	csiCfg := utils.Config{
		ConfigMap: map[string]string{
			"fuse-ossfs": `
				image=ossfs:latest
				cpu-request=100m
				cpu-limit=1
				memory-request=500Mi
				memory-limit=2Gi
				dbglevel=info
				mime-support=false
				annotations={"anno1": "val1", "anno2": "val2"}
				labels={"label1": "val1", "label2": "val2"}
			`,
		},
	}
	config := ExtractFuseContainerConfig(csiCfg, "ossfs")
	expected := FuseContainerConfig{
		Resources: corev1.ResourceRequirements{
			Limits: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("1"),
				corev1.ResourceMemory: resource.MustParse("2Gi"),
			},
			Requests: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("100m"),
				corev1.ResourceMemory: resource.MustParse("500Mi"),
			},
		},
		Image:    "ossfs:latest",
		Dbglevel: "info",
		Extra: map[string]string{
			"mime-support": "false",
		},
		Annotations: map[string]string{
			"anno1": "val1",
			"anno2": "val2",
		},
		Labels: map[string]string{
			"label1": "val1",
			"label2": "val2",
		},
	}

	assert.Equal(t, expected, config)
}

type testFuse struct{}

func (t testFuse) Name() string {
	return "test"
}
func (t testFuse) PodTemplateSpec(c *FusePodContext, target string) (*corev1.PodTemplateSpec, error) {
	return &corev1.PodTemplateSpec{
		Spec: corev1.PodSpec{
			NodeName: c.NodeName,
		},
	}, nil
}
func (t testFuse) AddDefaultMountOptions(options []string, _ *MountOptionDefaults) []string {
	return options
}

func TestCreate(t *testing.T) {
	for _, test := range []struct {
		name, bucket, parent, path, wantTarget string
		auth                                   *AuthConfig
	}{
		{name: "non OSS"},
		{name: "delegated role chain", bucket: "bucket", wantTarget: "oss://bucket", auth: &AuthConfig{DelegatedAssumeRoleARN: "target-role", DelegatedExternalID: "external-id"}},
		{name: "ordinary bucket", bucket: "bucket", path: "/workspace", wantTarget: "oss://bucket/workspace"},
		{name: "BucketSpace root", bucket: "space-bs-apsr", parent: "parent-ab-apsr", path: "/", wantTarget: "oss://space-bs-apsr"},
		{name: "BucketSpace subpath", bucket: "space-bs-apsr", parent: "parent-ab-apsr", path: "/workspace", wantTarget: "oss://space-bs-apsr/workspace"},
	} {
		t.Run(test.name, func(t *testing.T) {
			testCreate(t, test.bucket, test.parent, test.path, test.wantTarget, test.auth)
		})
	}
}

func testCreate(t *testing.T, bucket, parent, path, wantTarget string, auth *AuthConfig) {
	t.Helper()
	_, ctx := ktesting.NewTestContext(t)
	client := fake.NewSimpleClientset()
	client.PrependReactor("create", "pods", func(action clientgotesting.Action) (bool, runtime.Object, error) {
		pod := action.(clientgotesting.CreateAction).GetObject().(*corev1.Pod)
		pod.ResourceVersion = "1"
		return false, pod, nil
	})
	fpm := NewFusePodManager(testFuse{}, client, false)

	go func() {
		// slimulate kubelet
		for {
			time.Sleep(100 * time.Millisecond)
			pods, err := client.CoreV1().Pods("test-fuse").List(ctx, metav1.ListOptions{})
			if apiserrors.IsNotFound(err) {
				continue
			}
			require.NoError(t, err)
			require.Equal(t, 1, len(pods.Items))
			assert.Equal(t, "test-node", pods.Items[0].Spec.NodeName)
			pod := pods.Items[0].DeepCopy()
			pod.Status.Phase = corev1.PodRunning
			pod.Status.Conditions = []corev1.PodCondition{
				{
					Type:   corev1.PodReady,
					Status: corev1.ConditionTrue,
				},
			}
			_, err = client.CoreV1().Pods("test-fuse").UpdateStatus(ctx, pod, metav1.UpdateOptions{})
			require.NoError(t, err)
			return
		}
	}()

	pod, err := fpm.Create(&FusePodContext{
		Context:       ctx,
		Namespace:     "test-fuse",
		VolumeId:      "test-volume",
		NodeName:      "test-node",
		Bucket:        bucket,
		AgenticBucket: parent,
		Path:          path,
		AuthConfig:    auth,
	}, "/run/test-fuse")
	require.NoError(t, err)
	assert.Equal(t, wantTarget, pod.Annotations[FuseMountTargetAnnoKey])
	if auth != nil {
		assert.Equal(t, auth.DelegatedAssumeRoleARN, pod.Annotations[FuseAssumeRoleARNAnnotation])
		assert.Equal(t, auth.DelegatedExternalID, pod.Annotations[FuseExternalIDAnnotation])
	} else {
		assert.NotContains(t, pod.Annotations, FuseAssumeRoleARNAnnotation)
		assert.NotContains(t, pod.Annotations, FuseExternalIDAnnotation)
	}
	assert.Equal(t, parent, pod.Annotations[FuseAgenticBucketAnnoKey])
	if parent == "" {
		assert.NotContains(t, pod.Annotations, FuseAgenticBucketAnnoKey)
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name        string
		constrainRV bool
	}{
		{
			name:        "Delete with constrainRV=true (K8s < 1.31)",
			constrainRV: true,
		},
		{
			name:        "Delete with constrainRV=false (K8s >= 1.31)",
			constrainRV: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ctx := ktesting.NewTestContext(t)

			client := fake.NewSimpleClientset(&corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-fuse-pod",
					Namespace: "test-fuse",
					Labels:    map[string]string{FuseVolumeIdLabelKey: "test-volume"},
				},
			})

			fpm := NewFusePodManager(testFuse{}, client, tt.constrainRV)
			err := fpm.Delete(&FusePodContext{
				Context:   ctx,
				Namespace: "test-fuse",
				VolumeId:  "test-volume",
				NodeName:  "test-node",
			})
			require.NoError(t, err)

			// Verify pod was deleted
			pods, err := client.CoreV1().Pods("test-fuse").List(ctx, metav1.ListOptions{})
			require.NoError(t, err)
			assert.Empty(t, pods.Items)
		})
	}
}

func TestShouldConstrainResourceVersion(t *testing.T) {
	tests := []struct {
		name             string
		k8sVersion       *k8sver.Version
		featureGateValue string // "true", "false", or "" (not set)
		expectedResult   bool
	}{
		{
			name:           "K8s 1.31 should not constrain RV",
			k8sVersion:     k8sver.MajorMinor(1, 31),
			expectedResult: false,
		},
		{
			name:           "K8s 1.32 should not constrain RV",
			k8sVersion:     k8sver.MajorMinor(1, 32),
			expectedResult: false,
		},
		{
			name:           "K8s 1.30 should constrain RV",
			k8sVersion:     k8sver.MajorMinor(1, 30),
			expectedResult: true,
		},
		{
			name:           "K8s 1.28 should constrain RV",
			k8sVersion:     k8sver.MajorMinor(1, 28),
			expectedResult: true,
		},
		{
			name:           "nil version should constrain RV",
			k8sVersion:     nil,
			expectedResult: true,
		},
		{
			name:             "FeatureGate=true should override K8s 1.31",
			k8sVersion:       k8sver.MajorMinor(1, 31),
			featureGateValue: "true",
			expectedResult:   true,
		},
		{
			name:             "FeatureGate=false should override K8s 1.30",
			k8sVersion:       k8sver.MajorMinor(1, 30),
			featureGateValue: "false",
			expectedResult:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.featureGateValue != "" {
				assert.NoError(t, features.FunctionalMutableFeatureGate.SetFromMap(map[string]bool{
					string(features.ConstrainFusePodDeleteRV): tt.featureGateValue == "true",
				}))
				t.Cleanup(func() {
					assert.NoError(t, features.FunctionalMutableFeatureGate.ResetFeatureValueToDefault(features.ConstrainFusePodDeleteRV))
				})
			}

			result := ShouldConstrainResourceVersion(tt.k8sVersion)
			assert.Equal(t, tt.expectedResult, result)
		})
	}
}
