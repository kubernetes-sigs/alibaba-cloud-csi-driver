package metric

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOSSMetricsFileContract(t *testing.T) {
	for _, name := range []string{"shared", "pod", "sandbox"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			req := &csi.NodePublishVolumeRequest{
				VolumeId:   "pv-test",
				TargetPath: "/var/lib/kubelet/pods/pod-uid/volumes/kubernetes.io~csi/pv-test/mount",
				VolumeContext: map[string]string{
					"csi.storage.k8s.io/pod.namespace": "ns-test",
					"csi.storage.k8s.io/pod.name":      "pod-test",
					utils.PodUIDKey:                    "pod-uid",
				},
			}
			var metricsDir string
			switch name {
			case "shared":
				metricsDir = utils.WriteSharedMetricsInfo(root, req, "ossfs2", "oss", "bucket", req.TargetPath)
			case "pod":
				metricsDir = utils.WriteMetricsInfo(root+"/", req, "", "ossfs2", "oss", "bucket")
				podInfo, err := os.ReadFile(filepath.Join(root, "pod-uid", utils.PodInfoFile))
				require.NoError(t, err)
				require.Equal(t, "ns-test pod-test pod-uid 10", string(podInfo))
			case "sandbox":
				req.VolumeContext = nil
				req.TargetPath = "/run/csi/mount-root/oss/target-id"
				metricsDir = utils.WriteMetricsInfo(root+"/", req, "", "ossfs2", "oss", "bucket")
				require.Equal(t, utils.GetFuseMetricsMountDir(root, req.VolumeId), metricsDir)
				require.NoFileExists(t, filepath.Join(root, utils.PodInfoFile))
			}
			op := mounter.MountOperation{FsType: "ossfs2", Options: []string{"use_metrics=true"}, MetricsPath: metricsDir}
			options := op.OSSMountOptions()
			writerDir, ok := strings.CutPrefix(options[len(options)-1], "metrics_dir=")
			require.True(t, ok)
			require.FileExists(t, filepath.Join(writerDir, utils.MountPointInfoFile))
			require.NoError(t, os.WriteFile(filepath.Join(writerDir, utils.MetricsThroughputCounter), []byte("42 17"), 0644))

			oldDirs := fuseMetricDirs
			t.Cleanup(func() { fuseMetricDirs = oldDirs })
			fuseMetricDirs = map[string][]string{"ossfs": {root}}
			collector, err := NewFuseStatCollector()
			require.NoError(t, err)
			ch := make(chan prometheus.Metric, 2)
			require.NoError(t, collector.Update(t.Context(), nil, ch))
			require.Len(t, ch, 2)
			var metric dto.Metric
			require.NoError(t, (<-ch).Write(&metric))
			require.Equal(t, float64(42), metric.GetCounter().GetValue())
			labels := map[string]string{}
			for _, label := range metric.GetLabel() {
				labels[label.GetName()] = label.GetValue()
			}
			require.Contains(t, labels, "mount_point")
			require.Equal(t, req.TargetPath, labels["mount_point"])
			if name == "pod" {
				require.Equal(t, "pod-test", labels["pod"])
			} else {
				require.Empty(t, labels["pod"])
			}
			if name != "shared" {
				require.NoError(t, utils.RemovePublishedMetrics(root, req.VolumeId, req.TargetPath))
				require.NoDirExists(t, writerDir)
				if name == "pod" {
					require.FileExists(t, filepath.Join(root, "pod-uid", utils.PodInfoFile))
				}
				require.NoError(t, collector.Update(t.Context(), nil, ch))
				require.Len(t, ch, 1)
			}
		})
	}
}

func TestHandler_ServeHTTP(t *testing.T) {
	// Use empty temp directory to avoid reading real kubelet data
	podsRootPath = t.TempDir()

	handler := NewMetricHandler([]string{diskDriverName}, utils.Node)

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	body := rec.Body.String()
	// Should contain version collector metrics
	assert.Contains(t, body, "alibaba_cloud_csi_driver_build_info")
	// Should contain scrape duration metrics (from CSICollector)
	assert.Contains(t, body, "cluster_scrape_collector_duration_seconds")
}

func TestHandler_ServeHTTP_InvalidQuery(t *testing.T) {
	handler := NewMetricHandler(nil, utils.Node)

	// %ZZ is invalid percent-encoding, will cause url.ParseQuery to fail
	req := httptest.NewRequest(http.MethodGet, "/metrics?multipvc=%ZZ", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), "Failed to parse query")
}

func TestHandler_ServeHTTP_ConcurrencyLimit(t *testing.T) {
	handler := NewMetricHandler(nil, utils.Node)

	// Fill the semaphore to simulate max concurrent requests
	for range maxRequestsInFlight {
		handler.inFlightSem <- struct{}{}
	}

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
	assert.Contains(t, rec.Body.String(), "Limit of concurrent requests reached")
}

func TestRegisteredCollectorsDisableEnv(t *testing.T) {
	tokenFile := filepath.Join(t.TempDir(), "token")
	require.NoError(t, os.WriteFile(tokenFile, []byte("test-token"), 0o600))
	origTokenFile := saTokenFile
	saTokenFile = tokenFile
	t.Cleanup(func() { saTokenFile = origTokenFile })

	t.Run("enabledByDefault", func(t *testing.T) {
		t.Setenv("ENABLE_KUBELET_STATS_SUMMARY", "")
		collectors := registeredCollectors(nil, utils.Node)
		assert.Contains(t, collectors, "kubelet_stats_summary")
	})

	t.Run("disabledByEnvFalse", func(t *testing.T) {
		t.Setenv("ENABLE_KUBELET_STATS_SUMMARY", "false")
		collectors := registeredCollectors(nil, utils.Node)
		assert.NotContains(t, collectors, "kubelet_stats_summary")
	})

	t.Run("otherValuesKeepEnabled", func(t *testing.T) {
		t.Setenv("ENABLE_KUBELET_STATS_SUMMARY", "true")
		collectors := registeredCollectors(nil, utils.Node)
		assert.Contains(t, collectors, "kubelet_stats_summary")
	})
}
