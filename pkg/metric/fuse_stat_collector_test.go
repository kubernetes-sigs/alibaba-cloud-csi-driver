//go:build !windows

package metric

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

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
