package options

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

func TestGetRestConfig(t *testing.T) {
	kubeconfig := clientcmdapi.NewConfig()
	kubeconfig.Clusters["cluster"] = &clientcmdapi.Cluster{Server: "https://explicit.example.com"}
	kubeconfig.AuthInfos["user"] = &clientcmdapi.AuthInfo{Token: "test-token"}
	kubeconfig.Contexts["context"] = &clientcmdapi.Context{Cluster: "cluster", AuthInfo: "user"}
	kubeconfig.CurrentContext = "context"
	explicitPath := filepath.Join(t.TempDir(), "config")
	require.NoError(t, clientcmd.WriteToFile(*kubeconfig, explicitPath))
	for _, scenario := range []struct {
		name       string
		kubeconfig string
		masterURL  string
		wantHost   string
	}{
		{name: "explicit path", kubeconfig: explicitPath, wantHost: "https://explicit.example.com"},
		{name: "master URL", masterURL: "https://master.example.com", wantHost: "https://master.example.com"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			origKubeconfig, origMasterURL := Kubeconfig, MasterURL
			t.Cleanup(func() {
				Kubeconfig, MasterURL = origKubeconfig, origMasterURL
			})
			Kubeconfig, MasterURL = scenario.kubeconfig, scenario.masterURL
			cfg, err := GetRestConfig()
			require.NoError(t, err)
			require.Equal(t, scenario.wantHost, cfg.Host)
			require.Empty(t, cfg.ContentType)
			require.Empty(t, cfg.AcceptContentTypes)
		})
	}
}
