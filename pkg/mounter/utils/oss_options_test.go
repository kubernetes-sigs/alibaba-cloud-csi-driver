package utils

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOSSLaunchApplyOptionDefaults(t *testing.T) {
	ca := filepath.Join(t.TempDir(), "ca.crt")
	require.NoError(t, os.WriteFile(ca, nil, 0600))
	t.Setenv("AGENT_IDENTITY_CERT_FILE", ca)
	path, empty := "/metrics", ""
	input := []string{"ro", "metrics_dir=/user", "use_metrics=false", "ro", "metrics_dir=/other"}
	base := []string{"ro", "use_metrics=false", "ro"}
	for _, client := range []string{OssFsType, OssFs2Type} {
		t.Run(client, func(t *testing.T) {
			options := slices.Clone(input)
			launch := OSSLaunch{Client: client, MetricsPath: &path}
			require.Equal(t, append(base, "metrics_dir="+path), launch.ApplyOptionDefaults(options))

			launch.Proxy = true
			want := append(base, "metrics_dir="+path, "agent_identity_ca_file="+ca)
			if client == OssFs2Type {
				want[3], want[4] = want[4], want[3]
			}
			resolved := launch.ApplyOptionDefaults(options)
			require.Equal(t, want, resolved)
			require.Equal(t, resolved, launch.ApplyOptionDefaults(options))

			// An existing CA keeps its position. Only metrics_dir is replaced.
			userCA := []string{"agent_identity_ca_file=/custom", "ro", "metrics_dir=/user"}
			require.Equal(t, []string{"agent_identity_ca_file=/custom", "ro", "metrics_dir=" + path}, launch.ApplyOptionDefaults(userCA))

			launch.MetricsPath = &empty
			require.Equal(t, append(base, "agent_identity_ca_file="+ca), launch.ApplyOptionDefaults(options))
			launch.MetricsPath = nil
			require.Equal(t, append(input, "agent_identity_ca_file="+ca), launch.ApplyOptionDefaults(options))
			require.Equal(t, input, options)
		})
	}
}
