package metric

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
