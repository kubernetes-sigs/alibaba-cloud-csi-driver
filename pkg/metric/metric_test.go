package metric

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	"github.com/prometheus/client_golang/prometheus"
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
				require.Equal(t, "ns-test pod-test pod-uid ", string(podInfo))
			case "sandbox":
				req.TargetPath = "/custom/root/oss/target-id"
				metricsDir = filepath.Join(root, "pod-uid", "target-hash")
				utils.WritePodMetricsInfo(metricsDir, req, "", "ossfs2", "oss", "bucket")
			}
			launch := mounterutils.OSSLaunch{Client: mounterutils.OssFs2Type, MetricsPath: &metricsDir}
			options := launch.ApplyOptionDefaults([]string{"use_metrics=true"})
			writerDir, ok := strings.CutPrefix(options[len(options)-1], "metrics_dir=")
			require.True(t, ok)
			require.FileExists(t, filepath.Join(writerDir, utils.MountPointInfoFile))
			require.NoError(t, os.WriteFile(filepath.Join(writerDir, utils.MetricsThroughputCounter), []byte("42 17"), 0644))

			oldDirs := fuseMetricDirs
			t.Cleanup(func() { fuseMetricDirs = oldDirs })
			fuseMetricDirs = map[string][]string{"ossfs": {root}}
			collector, err := NewFuseStatCollector()
			require.NoError(t, err)
			reg := prometheus.NewRegistry()
			reg.MustRegister(&CSICollector{
				Collectors: map[string]Collector{"fuse_stat": collector},
				ctx:        t.Context(),
			})
			scrape := func() map[string]float64 {
				t.Helper()
				families, err := reg.Gather()
				require.NoError(t, err)
				values := map[string]float64{}
				for _, family := range families {
					if family.GetName() != "node_volume_read_bytes_total_counter" && family.GetName() != "node_volume_write_bytes_total_counter" {
						continue
					}
					require.Len(t, family.Metric, 1)
					metric := family.Metric[0]
					labels := map[string]string{}
					for _, label := range metric.GetLabel() {
						labels[label.GetName()] = label.GetValue()
					}
					require.Equal(t, req.TargetPath, labels["mount_point"])
					require.Equal(t, req.VolumeId, labels["pv"])
					if name == "shared" {
						require.Empty(t, labels["pod"])
					} else {
						require.Equal(t, "pod-test", labels["pod"])
					}
					values[family.GetName()] = metric.GetCounter().GetValue()
				}
				return values
			}
			require.Equal(t, map[string]float64{
				"node_volume_read_bytes_total_counter":  42,
				"node_volume_write_bytes_total_counter": 17,
			}, scrape())
			if name != "shared" {
				// In a guest the client removes its counters on exit. Metadata can
				// outlive the mount and must not keep the throughput series alive.
				require.NoError(t, os.Remove(filepath.Join(writerDir, utils.MetricsThroughputCounter)))
				require.FileExists(t, filepath.Join(writerDir, utils.MountPointInfoFile))
				if name == "pod" {
					require.FileExists(t, filepath.Join(root, "pod-uid", utils.PodInfoFile))
				}
				require.Empty(t, scrape())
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
