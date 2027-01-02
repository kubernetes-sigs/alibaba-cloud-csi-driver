package utils

import (
	"strings"

	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils/agentidentity"
	"golang.org/x/sys/unix"
	"k8s.io/klog/v2"
)

// OSSLaunch identifies the client and execution context after volume options
// and flags have been resolved. A nil MetricsPath means no mount request
// (Driver.ApplyOptionDefaults). An empty path requests legacy discovery.
type OSSLaunch struct {
	Client      string
	Proxy       bool
	MetricsPath *string
}

// ApplyOptionDefaults resolves OSS daemon options before argv rendering.
// The launcher ships with the client, so older proxies never receive a new
// daemon option from CSI. Recovery reuses the resolved options.
func (l OSSLaunch) ApplyOptionDefaults(options []string) []string {
	var ca string
	if l.Proxy {
		ca = agentidentity.GetCAFilePath()
		if ca != "" && unix.Access(ca, unix.R_OK) != nil {
			klog.Warningf("agent identity CA file %q is not readable, skipping the proxy CA default", ca)
			ca = ""
		}
	}

	// Keep explicit CA options in place. Only the launcher that ships with
	// ossfs may set metrics_dir, independently of the use_metrics switch.
	var out []string
	if len(options) > 0 {
		out = make([]string, 0, len(options)+2)
	}
	for _, option := range options {
		key, _, _ := strings.Cut(option, "=")
		switch strings.TrimSpace(key) {
		case "agent_identity_ca_file":
			ca = ""
		case "metrics_dir":
			if l.MetricsPath != nil {
				continue
			}
		}
		out = append(out, option)
	}
	// Keep the existing launch order for both clients.
	if ca != "" && l.Client == OssFs2Type {
		out = append(out, "agent_identity_ca_file="+ca)
	}
	if l.MetricsPath != nil && *l.MetricsPath != "" {
		out = append(out, "metrics_dir="+*l.MetricsPath)
	}
	if ca != "" && l.Client == OssFsType {
		out = append(out, "agent_identity_ca_file="+ca)
	}
	return out
}
