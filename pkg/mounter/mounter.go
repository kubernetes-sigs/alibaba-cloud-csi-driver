package mounter

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"

	mountutils "k8s.io/mount-utils"

	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
)

// ErrSkipMount is a special error that indicates the mount operation should be skipped.
// When an interceptor returns this error, the mount workflow will stop executing
// subsequent interceptors and the final mount operation, and return nil (success)
// to the caller. This is useful when an interceptor determines that the mount
// is already complete or unnecessary (e.g., mount point already exists).
var ErrSkipMount = errors.New("mount operation skipped")

type Mounter interface {
	mountutils.Interface
	ExtendedMount(ctx context.Context, op *MountOperation) error
}

// OssMetricsOptions supplies the volume metrics directory to the OSS daemon.
func OssMetricsOptions(fsType string, options []string, metricsPath string) []string {
	isMetricsDir := func(option string) bool {
		return option == "metrics_dir" || strings.HasPrefix(option, "metrics_dir=")
	}
	if slices.ContainsFunc(options, isMetricsDir) {
		options = slices.DeleteFunc(slices.Clone(options), isMetricsDir)
	}
	if metricsPath == "" {
		return options
	}
	enabled := false
	for _, option := range options {
		switch fsType {
		case mounterutils.OssFsType:
			if option == "use_metrics" || strings.HasPrefix(option, "metrics_top=") {
				enabled = true
			}
		case mounterutils.OssFs2Type:
			switch strings.ToLower(option) {
			case "use_metrics", "use_metrics=true", "use_metrics=1", "use_metrics=t", "use_metrics=y", "use_metrics=yes":
				enabled = true
			case "nouse_metrics", "use_metrics=false", "use_metrics=0", "use_metrics=f", "use_metrics=n", "use_metrics=no":
				enabled = false
			}
		}
	}
	if !enabled {
		return options
	}
	return append(append([]string(nil), options...), "metrics_dir="+metricsPath)
}

// ProxyUnmounter is implemented by mounters that can unmount through the mount
// broker (mount-proxy-server) instead of unmounting locally. This is required
// for NAS AccessPoint mounts: the broker runs in cgroup 0, the only cgroup
// allowed to reach the mount broker port (tcp 12049) under the csi_mount_proxy
// nftables rule. A local umount from a container cgroup would be dropped.
//
// fstype, when supplied, is the type used for Mount, not the kernel fstype.
// It selects the driver even after the broker loses its target map on restart.
// Without it, ownership is decided by the broker's target map.
type ProxyUnmounter interface {
	ExtendedUnmount(ctx context.Context, target, fstype string) error
}

// RefreshOperation identifies a mount whose cloud credential is being replaced.
type RefreshOperation struct {
	Target string
	// FsType names the driver that mounted Target, the same value MountOperation
	// carried. The broker routes on it instead of on what it remembers mounting,
	// so a rotation survives a mount-proxy-server restart.
	FsType  string
	Secrets map[string]string
}

// ProxyRefresher installs a rotated cloud credential on an existing
// mount. Only the mount broker can; see proxy.RefreshRequest.
type ProxyRefresher interface {
	// CanRefresh reports whether the peer implements the refresh RPC.
	//
	// It is an RPC rather than a type assertion because mount-proxy-server ships
	// in its own image: this process being built with the client half says
	// nothing about the server behind the socket. false must fail a volume that
	// will need rotation, while an error means the question could not be asked.
	CanRefresh(ctx context.Context) (bool, error)

	Refresh(ctx context.Context, op *RefreshOperation) error
}

// ErrTargetNotManagedByBroker is returned when the mount broker reports it does
// not own the target (proxy.ErrTargetNotManaged), and by
// ProxyUnmounter.ExtendedUnmount also when the broker predates the unmount RPC.
// An unmount falls back to a local unmount; a refresh cannot fall back to
// anything, since only the broker can reach a live mount's credential.
var ErrTargetNotManagedByBroker = errors.New("target not managed by mount broker")

type MountOperation struct {
	Source      string
	Target      string
	FsType      string
	Options     []string
	Args        []string
	Secrets     map[string]string
	MetricsPath string
	VolumeID    string
	Overlay     bool
	// SensitiveOptions are mount options that carry secrets (e.g. STS
	// credentials). They are passed to the mount via MountSensitive so they
	// are masked in logs and error messages, and must never be logged.
	SensitiveOptions []string
	Stdin            io.Reader // data piped to the entrypoint's stdin (e.g. credential for agent-identity)
	FuseFd           int       // FUSE file descriptor from client; 0 means not available; valid fd > 0
	FdPassing        bool      // whether to use fd-passing mode (client does kernel mount, passes fd to server)
	Recovery         bool      // whether to enable recovery loop on process exit
	HasActiveDaemon  bool      // server-side: true when a FUSE daemon is already running for this target (token rotation)

	MountResult any

	// Callbacks for lifecycle events (registered by interceptors, invoked by driver)
	OnProcessExit     func(exitErr error)                                  // Called when process exits unexpectedly
	OnRecoverySuccess func(pid int, exitErr error, attempts int)           // Called after recovery restart succeeds
	OnRecoveryFailed  func(exitErr error, recoveryErr error, attempts int) // Called after recovery exhausts all retries
}

type MountHandler func(ctx context.Context, op *MountOperation) error

// MountInterceptor is a function that wraps the actual mount operation,
// executing custom logic both before and after the mount.
//
//   - If any essential pre-mount operation fails, the interceptor must return an error,
//     causing the entire mount process to abort immediately.
//
//   - To skip the mount operation (e.g., when the mount point already exists),
//     return ErrSkipMount. This will stop the execution of subsequent interceptors
//     and the final mount operation, and return nil (success) to the caller.
//
//   - In the post-mount phase, interceptors must preserve the original mount error.
//     They should either:
//     1. Log internal errors without returning them (to avoid masking the mount error), or
//     2. Combine their own errors with the mount error (e.g., using errors.Join) and return the aggregate.
//
// This ensures the caller always receives the true mount result, while allowing interceptors
// to perform side effects or enrich error context safely.
type MountInterceptor func(ctx context.Context, op *MountOperation, handler MountHandler) error

type MountWorkflow struct {
	Mounter
	chainedHandler MountHandler
}

var _ Mounter = &MountWorkflow{}

func (w *MountWorkflow) ExtendedMount(ctx context.Context, op *MountOperation) error {
	return w.chainedHandler(ctx, op)
}

// chainInterceptors creates a chain of interceptors similar to gRPC
func chainInterceptors(interceptors []MountInterceptor, finalHandler MountHandler) MountHandler {
	if len(interceptors) == 0 {
		return finalHandler
	}

	return func(ctx context.Context, op *MountOperation) error {
		err := interceptors[0](ctx, op, getChainHandler(interceptors, 0, finalHandler))
		// If interceptor returns ErrSkipMount, treat it as success and stop execution
		if errors.Is(err, ErrSkipMount) {
			return nil
		}
		return err
	}
}

// getChainHandler creates a handler that chains interceptors recursively
func getChainHandler(interceptors []MountInterceptor, curr int, finalHandler MountHandler) MountHandler {
	if curr >= len(interceptors)-1 {
		return finalHandler
	}

	return func(ctx context.Context, op *MountOperation) error {
		err := interceptors[curr+1](ctx, op, getChainHandler(interceptors, curr+1, finalHandler))
		// If interceptor returns ErrSkipMount, treat it as success and stop execution
		if errors.Is(err, ErrSkipMount) {
			return nil
		}
		return err
	}
}

// NewForMounter creates a new MountWorkflow that wraps the given Mounter with the provided interceptors.
//
// The interceptors are executed in the order they are provided. For example, if called as:
//
//	NewForMounter(m, interceptor1, interceptor2)
//
// The execution order will be:
//  1. interceptor1 (first interceptor in the slice)
//  2. interceptor2 (second interceptor in the slice)
//  3. m.ExtendedMount (final mount operation)
//
// Each interceptor wraps the next interceptor (or the final mount operation), similar to gRPC interceptors.
// If any interceptor returns ErrSkipMount, subsequent interceptors and the mount operation will be skipped,
// and the function will return nil (success) to the caller.
func NewForMounter(m Mounter, interceptors ...MountInterceptor) Mounter {
	return &MountWorkflow{
		Mounter:        m,
		chainedHandler: chainInterceptors(interceptors, m.ExtendedMount),
	}
}
