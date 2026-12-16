//go:build !windows

package metric

import (
	"math"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	dto "github.com/prometheus/client_model/go"
)

var tierCounterMetricNames = []string{
	"tier_read_completed_total_counter",
	"tier_read_bytes_total_counter",
	"tier_read_hit_completed_total_counter",
	"tier_read_hit_bytes_total_counter",
	"tier_read_miss_completed_total_counter",
	"tier_read_miss_bytes_total_counter",
	"tier_direct_read_completed_total_counter",
	"tier_direct_read_bytes_total_counter",
	"tier_root_read_source_completed_total_counter",
	"tier_root_read_source_bytes_total_counter",
	"tier_read_prefetch_hit_completed_total_counter",
	"tier_read_prefetch_hit_bytes_total_counter",
	"tier_read_prefetch_miss_completed_total_counter",
	"tier_read_prefetch_miss_bytes_total_counter",
	"tier_read_time_milliseconds_total_counter",
	"tier_read_hit_time_milliseconds_total_counter",
	"tier_read_miss_time_milliseconds_total_counter",
	"tier_direct_read_time_milliseconds_total_counter",
	"tier_read_prefetch_hit_time_milliseconds_total_counter",
	"tier_read_prefetch_miss_time_milliseconds_total_counter",
}

const tierCounterSample = "100 1048576 90 943718 10 104858 2 2097152 3 3145728 4 4194304 5 5242880 864.415 743.125 120.250 240.375 15.500 19.625"

type fuseVolumeTestCollector struct {
	collector *usFsStatCollector
	path      string
}

func (c *fuseVolumeTestCollector) Describe(ch chan<- *prometheus.Desc) {
	prometheus.DescribeByCollect(c, ch)
}

func (c *fuseVolumeTestCollector) Collect(ch chan<- prometheus.Metric) {
	info := &fuseInfo{Namespace: "team-a", PodName: "consumer", PodUID: "pod-uid"}
	c.collector.postVolMetrics(c.path, info, ch)
}

func gatherFuseVolumeMetrics(t *testing.T, files map[string]string) (map[string]*dto.MetricFamily, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mount_point_info"), []byte("efc cpfs cpfs-123 pv-123 /mnt/test"), 0600); err != nil {
		t.Fatal(err)
	}
	for name, contents := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	collector, err := NewFuseStatCollector()
	if err != nil {
		t.Fatal(err)
	}
	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(&fuseVolumeTestCollector{collector: collector.(*usFsStatCollector), path: dir})
	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	result := make(map[string]*dto.MetricFamily, len(families))
	for _, family := range families {
		result[family.GetName()] = family
	}
	recorder := httptest.NewRecorder()
	promhttp.HandlerFor(registry, promhttp.HandlerOpts{}).ServeHTTP(recorder, httptest.NewRequest("GET", "/metrics", nil))
	if recorder.Code != 200 {
		t.Fatalf("metrics HTTP status = %d: %s", recorder.Code, recorder.Body.String())
	}
	for _, name := range []string{"compute_pool_quota_bytes", "compute_pool_used_bytes"} {
		if _, found := result["node_volume_"+name]; found {
			t.Errorf("removed compute capacity metric was exported: %s", name)
		}
		if strings.Contains(recorder.Body.String(), "node_volume_"+name) {
			t.Errorf("removed compute capacity metric was exported over HTTP: %s", name)
		}
	}
	return result, recorder.Body.String()
}

func assertFuseMetric(t *testing.T, metrics map[string]*dto.MetricFamily, suffix string, metricType dto.MetricType, value float64) {
	t.Helper()
	name := "node_volume_" + suffix
	family, found := metrics[name]
	if !found || family.GetType() != metricType || len(family.Metric) != 1 {
		t.Fatalf("metric %s = %v, want one %s series", name, family, metricType)
	}
	metric := family.Metric[0]
	actual := metric.GetCounter().GetValue()
	if metricType == dto.MetricType_GAUGE {
		actual = metric.GetGauge().GetValue()
	}
	if actual != value {
		t.Errorf("%s = %g, want %g", name, actual, value)
	}
	labels := map[string]string{}
	for _, label := range metric.Label {
		labels[label.GetName()] = label.GetValue()
	}
	if len(labels) != len(usFsStatLabelNames) {
		t.Errorf("%s label count = %d, want %d", name, len(labels), len(usFsStatLabelNames))
	}
	for key, expected := range map[string]string{
		"client_name": "efc", "backend_storage": "cpfs", "bucket_name": "cpfs-123",
		"namespace": "team-a", "pod": "consumer", "pv": "pv-123", "mount_point": "/mnt/test",
		"file_name": "", "exit_reason": "",
	} {
		if actual, exists := labels[key]; !exists || actual != expected {
			t.Errorf("%s label %s = %q, want %q", name, key, actual, expected)
		}
	}
}

func TestFuseTierCounterLayouts(t *testing.T) {
	for _, test := range []struct {
		name       string
		tail       string
		tailNames  []string
		absentName string
	}{
		{
			name: "22 columns",
			tail: "2.750 9.500",
			tailNames: []string{
				"tier_cache_io_latency_avg_milliseconds", "tier_cache_io_latency_p99_milliseconds",
			},
			absentName: "tier_read_hit_latency_avg_milliseconds",
		},
		{
			name: "29 columns",
			tail: "1.125 2.250 3.375 4.500 5.625 6.750 7.875 9.000 10.125",
			tailNames: []string{
				"tier_read_hit_latency_avg_milliseconds", "tier_read_hit_latency_p90_milliseconds", "tier_read_hit_latency_p99_milliseconds",
				"tier_read_miss_latency_avg_milliseconds", "tier_read_miss_latency_p90_milliseconds", "tier_read_miss_latency_p99_milliseconds",
				"tier_direct_read_latency_avg_milliseconds", "tier_direct_read_latency_p90_milliseconds", "tier_direct_read_latency_p99_milliseconds",
			},
			absentName: "tier_cache_io_latency_avg_milliseconds",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			metrics, exposition := gatherFuseVolumeMetrics(t, map[string]string{
				"tier_counter":                       tierCounterSample + " " + test.tail,
				"backend_tiering_throughput_counter": "33554432 16777216",
				"throughput_counter":                 "8388608 4194304",
			})
			for i, value := range strings.Fields(tierCounterSample) {
				parsed, err := strconv.ParseFloat(value, 64)
				if err != nil {
					t.Fatal(err)
				}
				assertFuseMetric(t, metrics, tierCounterMetricNames[i], dto.MetricType_COUNTER, parsed)
			}
			for i, value := range strings.Fields(test.tail) {
				parsed, err := strconv.ParseFloat(value, 64)
				if err != nil {
					t.Fatal(err)
				}
				assertFuseMetric(t, metrics, test.tailNames[i], dto.MetricType_GAUGE, parsed)
			}
			if _, found := metrics["node_volume_"+test.absentName]; found {
				t.Errorf("wrong tier tail interpretation: %s", test.absentName)
			}
			assertFuseMetric(t, metrics, "backend_tiering_read_bytes_total_counter", dto.MetricType_COUNTER, 33554432)
			assertFuseMetric(t, metrics, "backend_tiering_write_bytes_total_counter", dto.MetricType_COUNTER, 16777216)
			assertFuseMetric(t, metrics, "read_bytes_total_counter", dto.MetricType_COUNTER, 8388608)
			assertFuseMetric(t, metrics, "write_bytes_total_counter", dto.MetricType_COUNTER, 4194304)
			if len(metrics) != 20+len(test.tailNames)+4 {
				t.Errorf("metric families = %d, want %d", len(metrics), 20+len(test.tailNames)+4)
			}
			if !strings.Contains(exposition, "# TYPE node_volume_tier_read_time_milliseconds_total_counter counter") ||
				!strings.Contains(exposition, "# TYPE node_volume_"+test.tailNames[0]+" gauge") {
				t.Errorf("metric types missing from HTTP exposition: %s", exposition)
			}
		})
	}
}

func TestFuseTierMissingAndTruncatedFiles(t *testing.T) {
	for _, test := range []struct {
		name  string
		files map[string]string
	}{
		{name: "missing", files: map[string]string{}},
		{name: "empty", files: map[string]string{"tier_counter": "", "backend_tiering_throughput_counter": ""}},
		{name: "truncated tier", files: map[string]string{"tier_counter": "1 2 3"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.files["throughput_counter"] = "128 256"
			metrics, _ := gatherFuseVolumeMetrics(t, test.files)
			if len(metrics) != 2 {
				t.Fatalf("missing/truncated tier files affected legacy metrics: %v", metrics)
			}
			assertFuseMetric(t, metrics, "read_bytes_total_counter", dto.MetricType_COUNTER, 128)
			assertFuseMetric(t, metrics, "write_bytes_total_counter", dto.MetricType_COUNTER, 256)
		})
	}
}

func TestFuseTierUnknownTail(t *testing.T) {
	metrics, _ := gatherFuseVolumeMetrics(t, map[string]string{"tier_counter": tierCounterSample + " 1 2 3 4 5"})
	if len(metrics) != 20 {
		t.Fatalf("unknown tail must not be interpreted: metric count = %d", len(metrics))
	}
	assertFuseMetric(t, metrics, "tier_read_completed_total_counter", dto.MetricType_COUNTER, 100)
	assertFuseMetric(t, metrics, "tier_read_time_milliseconds_total_counter", dto.MetricType_COUNTER, 864.415)
}

func TestFuseTierInvalidValuesKeepColumnPositions(t *testing.T) {
	values := strings.Fields(tierCounterSample + " NaN 9.5")
	for i, value := range map[int]string{0: "NaN", 1: "+Inf", 2: "-1", 3: "invalid", 14: "invalid"} {
		values[i] = value
	}
	metrics, _ := gatherFuseVolumeMetrics(t, map[string]string{
		"tier_counter":                       strings.Join(values, " "),
		"backend_tiering_throughput_counter": "NaN 2048 4096",
	})
	for _, name := range []string{
		"tier_read_completed_total_counter", "tier_read_bytes_total_counter", "tier_read_hit_completed_total_counter",
		"tier_read_hit_bytes_total_counter", "tier_read_time_milliseconds_total_counter",
		"tier_cache_io_latency_avg_milliseconds", "backend_tiering_read_bytes_total_counter",
	} {
		if _, found := metrics["node_volume_"+name]; found {
			t.Errorf("invalid field was exported: %s", name)
		}
	}
	assertFuseMetric(t, metrics, "tier_read_miss_completed_total_counter", dto.MetricType_COUNTER, 10)
	assertFuseMetric(t, metrics, "tier_read_hit_time_milliseconds_total_counter", dto.MetricType_COUNTER, 743.125)
	assertFuseMetric(t, metrics, "tier_cache_io_latency_p99_milliseconds", dto.MetricType_GAUGE, 9.5)
	assertFuseMetric(t, metrics, "backend_tiering_write_bytes_total_counter", dto.MetricType_COUNTER, 2048)
}

func TestFuseTierWhitespace(t *testing.T) {
	metrics, _ := gatherFuseVolumeMetrics(t, map[string]string{
		"tier_counter":                       "\t " + strings.ReplaceAll(tierCounterSample+" 2.75 9.5", " ", " \t  ") + " \n",
		"backend_tiering_throughput_counter": "\t 1024\t  2048 \n",
	})
	assertFuseMetric(t, metrics, "tier_read_time_milliseconds_total_counter", dto.MetricType_COUNTER, 864.415)
	assertFuseMetric(t, metrics, "tier_cache_io_latency_avg_milliseconds", dto.MetricType_GAUGE, 2.75)
	assertFuseMetric(t, metrics, "backend_tiering_read_bytes_total_counter", dto.MetricType_COUNTER, 1024)
	assertFuseMetric(t, metrics, "backend_tiering_write_bytes_total_counter", dto.MetricType_COUNTER, 2048)
}

var cachePoolMetricNames = []string{
	"cache_pool_enabled",
	"backend_pool_quota_bytes",
	"backend_pool_used_bytes",
	"compute_pool_read_completed_total_counter",
	"compute_pool_read_bytes_total_counter",
	"compute_pool_read_time_milliseconds_total_counter",
	"backend_pool_read_completed_total_counter",
	"backend_pool_read_bytes_total_counter",
	"backend_pool_read_time_milliseconds_total_counter",
	"backend_direct_read_completed_total_counter",
	"backend_direct_read_bytes_total_counter",
	"backend_direct_read_time_milliseconds_total_counter",
}

const cachePoolCounterSample = "1 3 1.5 5 6291456 7.125 8 9437184 10.250 11 12582912 13.375"

func assertFuseCachePoolMetrics(t *testing.T, metrics map[string]*dto.MetricFamily, exposition string, values []string, skipped map[int]bool) {
	t.Helper()
	for i, name := range cachePoolMetricNames {
		if skipped[i] {
			if _, found := metrics["node_volume_"+name]; found {
				t.Errorf("invalid field was exported: %s", name)
			}
			if strings.Contains(exposition, "node_volume_"+name) {
				t.Errorf("invalid field was exported over HTTP: %s", name)
			}
			continue
		}
		value, err := strconv.ParseFloat(values[i], 64)
		if err != nil {
			t.Fatal(err)
		}
		metricType := dto.MetricType_COUNTER
		if i < 3 {
			metricType = dto.MetricType_GAUGE
		}
		if i == 1 && values[i] == strconv.FormatInt(math.MaxInt64, 10) {
			value = float64(math.MaxInt64)
		} else if i == 1 || i == 2 {
			value *= 1048576
		}
		assertFuseMetric(t, metrics, name, metricType, value)
		assertFuseHTTPMetric(t, exposition, name, metricType, value)
	}
}

func assertFuseHTTPMetric(t *testing.T, exposition, suffix string, metricType dto.MetricType, value float64) {
	t.Helper()
	name := "node_volume_" + suffix
	if !strings.Contains(exposition, "# TYPE "+name+" "+strings.ToLower(metricType.String())+"\n") {
		t.Errorf("HTTP metric type missing for %s", name)
	}
	prefix := name + `{backend_storage="cpfs",bucket_name="cpfs-123",client_name="efc",exit_reason="",file_name="",mount_point="/mnt/test",namespace="team-a",pod="consumer",pv="pv-123"} `
	for _, line := range strings.Split(exposition, "\n") {
		if strings.HasPrefix(line, prefix) {
			actual, err := strconv.ParseFloat(strings.TrimPrefix(line, prefix), 64)
			if err != nil || actual != value {
				t.Errorf("HTTP %s = %q, want %g", name, line, value)
			}
			return
		}
	}
	t.Errorf("HTTP sample with common labels missing for %s", name)
}

func TestFuseCachePoolCounterMetrics(t *testing.T) {
	metrics, exposition := gatherFuseVolumeMetrics(t, map[string]string{
		"cache_pool_counter":                 cachePoolCounterSample,
		"tier_counter":                       tierCounterSample + " 2.75 9.5",
		"backend_tiering_throughput_counter": "33554432 16777216",
		"throughput_counter":                 "8388608 4194304",
		"latency_counter":                    "123000 456000",
		"capacity_counter":                   "10 20 30",
	})
	values := strings.Fields(cachePoolCounterSample)
	assertFuseCachePoolMetrics(t, metrics, exposition, values, nil)
	assertFuseMetric(t, metrics, "backend_pool_quota_bytes", dto.MetricType_GAUGE, 3145728)
	assertFuseMetric(t, metrics, "backend_pool_used_bytes", dto.MetricType_GAUGE, 1572864)
	assertFuseMetric(t, metrics, "compute_pool_read_completed_total_counter", dto.MetricType_COUNTER, 5)
	assertFuseMetric(t, metrics, "compute_pool_read_bytes_total_counter", dto.MetricType_COUNTER, 6291456)
	assertFuseMetric(t, metrics, "compute_pool_read_time_milliseconds_total_counter", dto.MetricType_COUNTER, 7.125)
	for i, token := range strings.Fields(tierCounterSample) {
		value, err := strconv.ParseFloat(token, 64)
		if err != nil {
			t.Fatal(err)
		}
		assertFuseMetric(t, metrics, tierCounterMetricNames[i], dto.MetricType_COUNTER, value)
	}
	assertFuseMetric(t, metrics, "tier_cache_io_latency_avg_milliseconds", dto.MetricType_GAUGE, 2.75)
	assertFuseMetric(t, metrics, "tier_cache_io_latency_p99_milliseconds", dto.MetricType_GAUGE, 9.5)
	assertFuseMetric(t, metrics, "backend_tiering_read_bytes_total_counter", dto.MetricType_COUNTER, 33554432)
	assertFuseMetric(t, metrics, "backend_tiering_write_bytes_total_counter", dto.MetricType_COUNTER, 16777216)
	assertFuseMetric(t, metrics, "read_bytes_total_counter", dto.MetricType_COUNTER, 8388608)
	assertFuseMetric(t, metrics, "write_bytes_total_counter", dto.MetricType_COUNTER, 4194304)
	assertFuseMetric(t, metrics, "read_time_milliseconds_total_counter", dto.MetricType_COUNTER, 123)
	assertFuseMetric(t, metrics, "write_time_milliseconds_total_counter", dto.MetricType_COUNTER, 456)
	assertFuseMetric(t, metrics, "capacity_bytes_used_counter", dto.MetricType_COUNTER, 10)
	assertFuseMetric(t, metrics, "capacity_bytes_available_counter", dto.MetricType_COUNTER, 20)
	assertFuseMetric(t, metrics, "capacity_bytes_total_counter", dto.MetricType_COUNTER, 30)
	if len(metrics) != 43 {
		t.Errorf("metric families = %d, want 43", len(metrics))
	}
}

func TestFuseCachePoolQuotaUnlimitedAndZero(t *testing.T) {
	maxQuota := strconv.FormatInt(math.MaxInt64, 10)
	for _, test := range []struct {
		name string
		row  string
	}{
		{name: "backend unlimited usage zero", row: "1 " + maxQuota + " 0 0 0 0 0 0 0 0 0 0"},
		{name: "backend unlimited usage finite", row: "1 " + maxQuota + " 1.5 5 6291456 7.125 8 9437184 10.250 11 12582912 13.375"},
		{name: "backend zero usage finite", row: "1 0 1.5 5 6291456 7.125 8 9437184 10.250 11 12582912 13.375"},
		{name: "backend finite usage zero", row: "1 3 0 0 0 0 0 0 0 0 0 0"},
		{name: "all zero", row: "0 0 0 0 0 0 0 0 0 0 0 0"},
		{name: "disabled still exports counters", row: "0" + cachePoolCounterSample[1:]},
	} {
		t.Run(test.name, func(t *testing.T) {
			values := strings.Fields(test.row)
			metrics, exposition := gatherFuseVolumeMetrics(t, map[string]string{"cache_pool_counter": test.row})
			assertFuseCachePoolMetrics(t, metrics, exposition, values, nil)
			if values[1] == maxQuota {
				assertFuseMetric(t, metrics, "backend_pool_quota_bytes", dto.MetricType_GAUGE, float64(math.MaxInt64))
				assertFuseHTTPMetric(t, exposition, "backend_pool_quota_bytes", dto.MetricType_GAUGE, float64(math.MaxInt64))
			}
			if len(metrics) != 12 {
				t.Errorf("metric families = %d, want 12", len(metrics))
			}
		})
	}
}

func TestFuseCachePoolMaximumFiniteQuota(t *testing.T) {
	row := "1 9223372036854775806 0 0 0 0 0 0 0 0 0 0"
	metrics, exposition := gatherFuseVolumeMetrics(t, map[string]string{"cache_pool_counter": row})
	assertFuseCachePoolMetrics(t, metrics, exposition, strings.Fields(row), nil)
	assertFuseMetric(t, metrics, "backend_pool_quota_bytes", dto.MetricType_GAUGE, float64(math.MaxInt64-1)*1048576)
	assertFuseHTTPMetric(t, exposition, "backend_pool_quota_bytes", dto.MetricType_GAUGE, float64(math.MaxInt64-1)*1048576)
	if len(metrics) != 12 {
		t.Errorf("metric families = %d, want 12", len(metrics))
	}
}

func TestFuseCachePoolQuotaSentinelTokenAndUsage(t *testing.T) {
	maxQuota := strconv.FormatInt(math.MaxInt64, 10)
	for _, token := range []string{maxQuota, "+" + maxQuota, "0" + maxQuota, "9.223372036854775807e18"} {
		t.Run(token, func(t *testing.T) {
			values := strings.Fields(cachePoolCounterSample)
			values[1] = token
			for i := 2; i < len(values); i++ {
				values[i] = maxQuota
			}
			metrics, exposition := gatherFuseVolumeMetrics(t, map[string]string{"cache_pool_counter": strings.Join(values, " ")})
			assertFuseCachePoolMetrics(t, metrics, exposition, values, nil)
			quotaValue := float64(math.MaxInt64) * 1048576
			if token == maxQuota {
				quotaValue = float64(math.MaxInt64)
			}
			assertFuseMetric(t, metrics, "backend_pool_quota_bytes", dto.MetricType_GAUGE, quotaValue)
			assertFuseHTTPMetric(t, exposition, "backend_pool_quota_bytes", dto.MetricType_GAUGE, quotaValue)
			assertFuseMetric(t, metrics, "backend_pool_used_bytes", dto.MetricType_GAUGE, float64(math.MaxInt64)*1048576)
			assertFuseHTTPMetric(t, exposition, "backend_pool_used_bytes", dto.MetricType_GAUGE, float64(math.MaxInt64)*1048576)
			if len(metrics) != 12 {
				t.Errorf("metric families = %d, want 12", len(metrics))
			}
		})
	}
}

func TestFuseCachePoolMissingAndTruncatedFiles(t *testing.T) {
	rows := map[string]string{
		"missing": "", "empty": "", "whitespace": " \t \n",
		"truncated first line": "1 2 3\n" + cachePoolCounterSample,
	}
	values := strings.Fields(cachePoolCounterSample)
	for count := 1; count < len(values); count++ {
		rows["columns-"+strconv.Itoa(count)] = strings.Join(values[:count], " ")
	}
	for name, row := range rows {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"throughput_counter": "128 256",
				"tier_counter":       tierCounterSample,
			}
			if name != "missing" {
				files["cache_pool_counter"] = row
			}
			metrics, exposition := gatherFuseVolumeMetrics(t, files)
			if len(metrics) != 22 {
				t.Fatalf("missing/truncated cache pool affected other metrics: %v", metrics)
			}
			assertFuseMetric(t, metrics, "read_bytes_total_counter", dto.MetricType_COUNTER, 128)
			assertFuseMetric(t, metrics, "write_bytes_total_counter", dto.MetricType_COUNTER, 256)
			assertFuseMetric(t, metrics, "tier_read_time_milliseconds_total_counter", dto.MetricType_COUNTER, 864.415)
			for _, metricName := range cachePoolMetricNames {
				if _, found := metrics["node_volume_"+metricName]; found {
					t.Errorf("truncated row exported metric: %s", metricName)
				}
				if strings.Contains(exposition, "node_volume_"+metricName) {
					t.Errorf("truncated row exported over HTTP: %s", metricName)
				}
			}
		})
	}
}

func TestFuseCachePoolExtraFieldsAndWhitespace(t *testing.T) {
	for name, row := range map[string]string{
		"extra fields": cachePoolCounterSample + " invalid NaN unlimited -1 999",
		"whitespace":   "\t " + strings.ReplaceAll(cachePoolCounterSample, " ", " \t  ") + " \n",
		"first line":   cachePoolCounterSample + "\n0 0 0 0 0 0 0 0 0 0 0 0",
	} {
		t.Run(name, func(t *testing.T) {
			metrics, exposition := gatherFuseVolumeMetrics(t, map[string]string{"cache_pool_counter": row})
			assertFuseCachePoolMetrics(t, metrics, exposition, strings.Fields(cachePoolCounterSample), nil)
			if len(metrics) != 12 {
				t.Errorf("metric families = %d, want 12", len(metrics))
			}
		})
	}
}

func TestFuseCachePoolInvalidValuesKeepColumnPositions(t *testing.T) {
	for i, name := range cachePoolMetricNames {
		invalidValues := []string{"NaN", "+Inf", "-Inf", "Inf", "-1", "invalid", "1e309", "unlimited"}
		if i == 0 {
			invalidValues = append(invalidValues, "2", "0.5")
		}
		if i == 1 || i == 2 {
			invalidValues = append(invalidValues, "1e308")
		}
		for _, invalid := range invalidValues {
			t.Run(name+"/"+invalid, func(t *testing.T) {
				values := strings.Fields(cachePoolCounterSample)
				values[i] = invalid
				metrics, exposition := gatherFuseVolumeMetrics(t, map[string]string{"cache_pool_counter": strings.Join(values, " ")})
				assertFuseCachePoolMetrics(t, metrics, exposition, values, map[int]bool{i: true})
				if len(metrics) != 11 {
					t.Errorf("metric families = %d, want 11", len(metrics))
				}
			})
		}
	}
}

func TestFuseCachePoolMetricsUnmountPreservesCounter(t *testing.T) {
	root := t.TempDir()
	req := &csi.NodeUnstageVolumeRequest{VolumeId: "cache-pool-volume"}
	dir := utils.GetFuseMetricsMountDir(root, req.VolumeId)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	legacyFiles := []string{utils.MountPointInfoFile}
	legacyFiles = append(legacyFiles, utils.MountpointMetricsArray...)
	legacyFiles = append(legacyFiles, utils.CounterTypeMetricsArray...)
	legacyFiles = append(legacyFiles, utils.HotSpotMetricsArray...)
	for _, name := range legacyFiles {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(cachePoolCounterSample), 0600); err != nil {
			t.Fatal(err)
		}
	}
	counterPath := filepath.Join(dir, "cache_pool_counter")
	if err := os.WriteFile(counterPath, []byte(cachePoolCounterSample), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range utils.CounterTypeMetricsArray {
		if name == "cache_pool_counter" {
			t.Fatal("cache pool must not use legacy positional counter parsing")
		}
	}
	utils.RemoveMetrics(root, req)
	for _, name := range legacyFiles {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Fatalf("legacy metrics file %s remains after unmount: %v", name, err)
		}
	}
	contents, err := os.ReadFile(counterPath)
	if err != nil || string(contents) != cachePoolCounterSample {
		t.Fatalf("cache pool counter changed after unmount: contents=%q, err=%v", contents, err)
	}
}
