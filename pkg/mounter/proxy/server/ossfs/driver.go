package ossfs

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/interceptors"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/proxy"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/proxy/server"
	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils/agentidentity"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/klog/v2"
	"k8s.io/mount-utils"
)

func init() {
	server.RegisterDriver(NewDriver())
}

// Driver manages ossfs mounts and their monitoring
type Driver struct {
	mounter.Mounter
	pids           sync.Map
	monitorManager *server.MountMonitorManager
	wg             sync.WaitGroup
	overlay        *server.OverlayManager
}

func NewDriver() *Driver {
	rawMounter := mount.NewWithoutSystemd("")
	driver := &Driver{
		monitorManager: server.NewMountMonitorManager(),
		overlay:        server.NewOverlayManager(rawMounter),
	}
	m := &extendedMounter{
		driver:    driver,
		Interface: rawMounter,
	}
	driver.Mounter = mounter.NewForMounter(
		m,
		interceptors.NewOverlayInterceptor(driver.overlay),
		interceptors.OssfsSecretInterceptor,
		interceptors.FuseMonitorInterceptor,
	)
	return driver
}

func (h *Driver) Name() string {
	return "ossfs"
}

func (h *Driver) Fstypes() []string {
	return []string{"ossfs"}
}

func (h *Driver) Mount(ctx context.Context, req *proxy.MountRequest, fuseFd int) error {
	if fuseFd > 0 {
		// ossfs (libfuse2) does not support fd-passing; close the received fd to prevent leak
		// and fall back to normal mount.
		_ = unix.Close(fuseFd)
		klog.FromContext(ctx).V(0).Info("ossfs (libfuse2) does not support fd-passing, falling back to normal mount", "target", req.Target)
	}
	return h.ExtendedMount(ctx, &mounter.MountOperation{
		Source:      req.Source,
		Target:      req.Target,
		FsType:      req.Fstype,
		Options:     req.Options,
		Secrets:     req.Secrets,
		MetricsPath: req.MetricsPath,
		VolumeID:    req.VolumeID,
		Overlay:     req.Overlay,
	})
}

func (h *Driver) Init() {}

// ApplyOptionDefaults applies driver-specific option defaults to mount options.
// Rules are divided into:
//   - Append: add option only if not already present (user options take precedence)
//   - Override: force option value regardless of existing (system requirements take precedence)
func (h *Driver) ApplyOptionDefaults(options []string) []string {
	// --- Append rules: existing user options take precedence ---
	var appends []string

	// agent_identity_ca_file: only appended if configured and the file is readable.
	// An unreadable path is left out so ossfs falls back to its own default of an
	// empty value, which skips verification for the AgentIdentity endpoint alone.
	if caPath := agentidentity.GetCAFilePath(); caPath != "" {
		if unix.Access(caPath, unix.R_OK) == nil {
			appends = append(appends, fmt.Sprintf("agent_identity_ca_file=%s", caPath))
		} else {
			klog.Warningf("agent identity CA file %q is not readable, ossfs will skip TLS verification for the AgentIdentity endpoint", caPath)
		}
	}

	if len(appends) > 0 {
		options = mounterutils.MergeMountOptions(options, appends)
	}

	// --- Override rules: system-detected values take precedence ---
	// (add future override rules here)

	return options
}

func (h *Driver) Terminate() {
	// First unmount all overlay mounts (must happen before FUSE cleanup)
	h.overlay.TerminateOverlays()

	// Stop all mount monitoring
	h.monitorManager.StopAllMonitoring()

	// terminate all running ossfs
	h.pids.Range(func(key, value any) bool {
		err := value.(*exec.Cmd).Process.Signal(syscall.SIGTERM)
		if err != nil {
			klog.ErrorS(err, "Failed to terminate ossfs", "pid", key)
		}
		klog.V(4).InfoS("Sent sigterm", "pid", key)
		return true
	})

	// wait all ossfs processes and monitoring goroutines to exit
	h.monitorManager.WaitForAllMonitoring()
	h.wg.Wait()
	klog.InfoS("All ossfs processes and monitoring goroutines exited")
}

type extendedMounter struct {
	driver *Driver
	mount.Interface
}

var _ mounter.Mounter = &extendedMounter{}

// newMountCmd builds the ossfs command. It is a package variable so tests can
// drive ExtendedMount with a stand-in process instead of a real ossfs binary.
var newMountCmd = func(args ...string) *exec.Cmd {
	return exec.Command("ossfs", args...)
}

func (m *extendedMounter) ExtendedMount(ctx context.Context, op *mounter.MountOperation) error {
	startTime := time.Now()
	logger := klog.FromContext(ctx)
	options := m.driver.ApplyOptionDefaults(op.Options)
	options = mounter.OssMetricsOptions(op.FsType, options, op.MetricsPath)
	target := op.Target

	args := mount.MakeMountArgs(op.Source, op.Target, "", options)
	args = append(args, op.Args...)
	args = append(args, "-f")

	var stderrBuf bytes.Buffer
	multiWriter := io.MultiWriter(os.Stderr, &stderrBuf)
	sw := server.NewSwitchableWriter(multiWriter)
	cmd := newMountCmd(args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = sw
	defer func() {
		sw.SwitchTarget(os.Stderr)
	}()

	err := cmd.Start()
	if err != nil {
		return fmt.Errorf("start ossfs failed: %w", err)
	}

	pid := cmd.Process.Pid
	logger.Info("Started ossfs", "pid", pid, "args", args)

	if dumpable := os.Getenv("SET_DUMPABLE"); dumpable == "true" {
		err = unix.Prctl(unix.PR_SET_DUMPABLE, 1, 0, 0, 0)
		if err != nil {
			logger.Error(err, "Failed to set process as dumpable")
		}
	}

	// Wait for mount to complete
	ossfsExited := make(chan error, 1)
	m.driver.wg.Add(1)
	m.driver.pids.Store(pid, cmd)
	go func() {
		defer m.driver.wg.Done()
		defer m.driver.pids.Delete(pid)

		err := cmd.Wait()
		if err != nil {
			stderrContent := stderrBuf.String()
			if stderrContent != "" {
				err = fmt.Errorf("%w, with stderr: %s", err, stderrContent)
			}
			logger.Error(err, "ossfs exited with error",
				"mountpoint", target,
				"pid", pid)
		} else {
			logger.Info("ossfs exited", "mountpoint", target, "pid", pid)
		}
		// Notify poll loop after metrics are updated
		ossfsExited <- err
		close(ossfsExited)
	}()

	err = wait.PollUntilContextCancel(ctx, 100*time.Millisecond, true, func(ctx context.Context) (done bool, err error) {
		select {
		case err := <-ossfsExited:
			if err != nil {
				return false, fmt.Errorf("ossfs exited: %w", err)
			}
			return false, fmt.Errorf("ossfs exited")
		default:
			notMnt, err := m.IsLikelyNotMountPoint(target)
			if err != nil {
				logger.Error(err, "check mountpoint", "mountpoint", target)
				return false, nil
			}
			if !notMnt {
				logger.Info("Successfully mounted", "mountpoint", target)
				return true, nil
			}
			return false, nil
		}
	})

	if err == nil {
		op.MountResult = server.FuseMountResult{
			PID:      pid,
			ExitChan: ossfsExited,
		}
		return nil
	}

	if wait.Interrupted(err) {
		err = fmt.Errorf("ossfs mount timeout after %s, pid=%d, mountpoint=%s, process terminated with SIGTERM, check network connectivity",
			time.Since(startTime).Round(time.Second), pid, target)
		// terminate ossfs process when timeout
		terr := cmd.Process.Signal(syscall.SIGTERM)
		if terr != nil {
			logger.Error(err, "Failed to terminate ossfs", "pid", pid, "signalErr", terr)
		}
		select {
		case <-ossfsExited:
		case <-time.After(proxy.MountShutdownGrace):
			kerr := cmd.Process.Kill()
			if kerr != nil && !errors.Is(kerr, os.ErrProcessDone) {
				logger.Error(err, "Failed to kill ossfs", "pid", pid, "killErr", kerr)
			}
		}
	}
	// Process exit handling (including metrics) is done in the Wait goroutine.
	// Just return the error to caller to avoid double counting.
	return err
}
