package metric

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"
)

func TestSharedMetricsDoNotInheritPodLabels(t *testing.T) {
	root := t.TempDir()
	old := fuseMetricDirs
	t.Cleanup(func() { fuseMetricDirs = old })
	fuseMetricDirs = map[string][]string{"fuse": {root}}

	// ReadDir visits the per-pod directory before the shared mount.
	write := func(dir, name, content string) {
		require.NoError(t, os.MkdirAll(filepath.Join(root, dir), 0755))
		require.NoError(t, os.WriteFile(filepath.Join(root, dir, name), []byte(content), 0644))
	}
	write("0000", utils.PodInfoFile, "tenant-a first 0000 10")
	for _, dir := range []string{"0000/volume", "ffff"} {
		write(dir, utils.MountPointInfoFile, "efc nas fs pv /"+dir)
		write(dir, utils.MetricsThroughputCounter, "42 17")
	}

	collector, err := NewFuseStatCollector()
	require.NoError(t, err)
	reg := prometheus.NewRegistry()
	reg.MustRegister(&CSICollector{
		Collectors: map[string]Collector{"fuse_stat": collector},
		ctx:        t.Context(),
	})
	families, err := reg.Gather()
	require.NoError(t, err)
	seen := map[string]int{}
	for _, family := range families {
		for _, metric := range family.GetMetric() {
			labels := map[string]string{}
			for _, label := range metric.GetLabel() {
				labels[label.GetName()] = label.GetValue()
			}
			target := labels["mount_point"]
			if target == "" {
				continue // Collector scrape duration and success metrics.
			}
			seen[target]++
			if target == "/0000/volume" {
				require.Equal(t, "tenant-a", labels["namespace"])
				require.Equal(t, "first", labels["pod"])
			} else {
				require.Empty(t, labels["namespace"])
				require.Empty(t, labels["pod"])
			}
		}
	}
	require.Equal(t, map[string]int{"/0000/volume": 2, "/ffff": 2}, seen)
}
