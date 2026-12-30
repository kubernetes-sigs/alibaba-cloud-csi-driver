package ossfs2

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/proxy/server"
	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/util/wait"
	mount "k8s.io/mount-utils"
)

func startTestProcess(t *testing.T, script string) (*startedProcess, *exec.Cmd) {
	t.Helper()
	cmd := exec.Command("/bin/sh", "-c", script)
	err := cmd.Start()
	require.NoError(t, err)

	exited := make(chan error, 1)
	go func() {
		waitErr := cmd.Wait()
		if waitErr == nil {
			waitErr = fmt.Errorf("process exited with no error")
		}
		exited <- waitErr
	}()

	return &startedProcess{cmd: cmd, exited: exited}, cmd
}

func mountedChannel(id uint64) func(string) (uint64, error) {
	return func(string) (uint64, error) { return id, nil }
}

func TestSuperviseProcess_Unmounted(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires /proc/self/mountinfo")
	}
	driver := &Driver{pids: new(sync.Map)}
	target := t.TempDir() // directory remains, but no mount in /proc/self/mountinfo
	proc, cmd := startTestProcess(t, "exit 0")
	driver.pids.Store(cmd.Process.Pid, cmd)
	driver.activeTargets.Store(target, struct{}{})
	m := &extendedMounter{
		driver:          driver,
		recoveryBackoff: wait.Backoff{Duration: time.Millisecond, Steps: recoveryMaxAttempts},
		flushFunc: func(uint64) error {
			t.Error("must not flush a detached mount")
			return os.ErrNotExist
		},
	}
	op := &mounter.MountOperation{
		Target:           target,
		OnProcessExit:    func(error) { t.Error("unmount counted as failover") },
		OnRecoveryFailed: func(error, error, int) { t.Error("unmount reported as failure") },
	}
	done := make(chan error, 1)
	driver.wg.Add(1)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "fuse_fd"), []byte("3"), 0600))
	m.superviseProcess(proc, op, &recoverySession{chanID: 42, stateDir: dir}, done)
	assert.NoDirExists(t, dir)
	_, open := <-done
	assert.False(t, open)
	_, active := driver.activeTargets.Load(target)
	assert.False(t, active)
	_, running := driver.pids.Load(cmd.Process.Pid)
	assert.False(t, running)
}

func TestMountGone_ReusedMinor(t *testing.T) {
	// Use a pipe to produce the POLLERR reported by a disconnected FUSE FD.
	r, w, err := os.Pipe()
	require.NoError(t, err)
	defer func() { assert.NoError(t, w.Close()) }()
	m := &extendedMounter{lookupChannel: mountedChannel(42)}
	op := &mounter.MountOperation{Target: t.TempDir(), FuseFd: int(w.Fd())}
	assert.False(t, m.mountGone(op, 42))
	require.NoError(t, r.Close())
	assert.True(t, m.mountGone(op, 42))
}

func TestSuperviseProcess_CleanExitMountIdentity(t *testing.T) {
	for _, tc := range []struct {
		name                                 string
		lookup                               func(string) (uint64, error)
		detachOnAttempt                      int
		wantExits, wantFlushes, wantFailures int
	}{
		{"different connection at same path", mountedChannel(43), 0, 0, 0, 0},
		{"still mounted", mountedChannel(42), 0, 1, recoveryMaxAttempts, 1},
		{"mountinfo unreadable", func(string) (uint64, error) { return 0, os.ErrPermission }, 0, 1, recoveryMaxAttempts, 1},
		{"unmounted during recovery", mountedChannel(42), 1, 1, 1, 0},
		{"unmounted on last attempt", mountedChannel(42), recoveryMaxAttempts, 1, recoveryMaxAttempts, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			driver := &Driver{pids: new(sync.Map)}
			proc, _ := startTestProcess(t, "exit 0")
			var exits, flushes, failures int
			m := &extendedMounter{
				driver:          driver,
				lookupChannel:   tc.lookup,
				recoveryBackoff: wait.Backoff{Duration: time.Millisecond, Steps: recoveryMaxAttempts},
			}
			m.flushFunc = func(uint64) error {
				flushes++
				if flushes == tc.detachOnAttempt {
					m.lookupChannel = func(string) (uint64, error) { return 0, mounterutils.ErrMountNotFound }
				}
				// A missing flush file alone is not evidence of an unmount.
				return os.ErrNotExist
			}
			op := &mounter.MountOperation{
				Target:           t.TempDir(),
				OnProcessExit:    func(error) { exits++ },
				OnRecoveryFailed: func(error, error, int) { failures++ },
			}
			driver.wg.Add(1)
			m.superviseProcess(proc, op, &recoverySession{chanID: 42}, make(chan error, 1))
			assert.Equal(t, tc.wantExits, exits)
			assert.Equal(t, tc.wantFlushes, flushes)
			assert.Equal(t, tc.wantFailures, failures)
		})
	}
}

func TestSuperviseProcess_NoRecovery(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}
	target := "/tmp/test"

	proc, cmd := startTestProcess(t, "exit 1")
	trulyExited := make(chan error, 1)

	m := &extendedMounter{driver: driver}
	op := &mounter.MountOperation{Target: target}
	driver.pids.Store(cmd.Process.Pid, cmd)
	driver.activeTargets.Store(target, struct{}{})

	driver.wg.Add(1)
	go m.superviseProcess(proc, op, nil, trulyExited)

	select {
	case <-trulyExited:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for supervision to finish")
	}

	_, loaded := driver.pids.Load(cmd.Process.Pid)
	assert.False(t, loaded, "PID should be removed after exit")
	_, loaded = driver.activeTargets.Load(target)
	assert.False(t, loaded, "active target should be removed after exit")
}

func TestSuperviseProcess_SIGTERMNoRecovery(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}
	target := "/tmp/test"

	proc, cmd := startTestProcess(t, "sleep 100")
	trulyExited := make(chan error, 1)

	var processExitCalled atomic.Bool
	m := &extendedMounter{driver: driver}
	op := &mounter.MountOperation{
		Target: target,
		OnProcessExit: func(exitErr error) {
			processExitCalled.Store(true)
		},
	}
	driver.pids.Store(cmd.Process.Pid, cmd)
	driver.activeTargets.Store(target, struct{}{})

	driver.wg.Add(1)
	go m.superviseProcess(proc, op, &recoverySession{chanID: 0}, trulyExited)

	_ = cmd.Process.Signal(syscall.SIGTERM)

	select {
	case <-trulyExited:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for supervision to finish")
	}

	_, loaded := driver.pids.Load(cmd.Process.Pid)
	assert.False(t, loaded, "PID should be removed after exit")
	_, loaded = driver.activeTargets.Load(target)
	assert.False(t, loaded, "active target should be removed after SIGTERM exit")
	assert.False(t, processExitCalled.Load(), "OnProcessExit should not be called for SIGTERM exit")
}

func TestSuperviseProcess_TerminatingNoRecovery(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}
	driver.terminating.Store(true)

	proc, cmd := startTestProcess(t, "sleep 100")
	trulyExited := make(chan error, 1)

	m := &extendedMounter{driver: driver}
	op := &mounter.MountOperation{Target: "/tmp/test"}
	driver.pids.Store(cmd.Process.Pid, cmd)

	driver.wg.Add(1)
	go m.superviseProcess(proc, op, &recoverySession{chanID: 0}, trulyExited)

	_ = cmd.Process.Signal(os.Kill)

	select {
	case <-trulyExited:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for supervision to finish")
	}
}

func TestSuperviseProcess_PostMountExit(t *testing.T) {
	// Validates that after mount succeeds, process exit is handled cleanly
	// (no panic, trulyExited closed, PID removed).
	driver := &Driver{pids: new(sync.Map)}

	proc, cmd := startTestProcess(t, "sleep 1")
	trulyExited := make(chan error, 1)

	m := &extendedMounter{driver: driver}
	op := &mounter.MountOperation{Target: "/tmp/test-post-mount"}
	driver.pids.Store(cmd.Process.Pid, cmd)

	driver.wg.Add(1)
	go m.superviseProcess(proc, op, nil, trulyExited)

	select {
	case <-trulyExited:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for supervision to finish")
	}

	_, loaded := driver.pids.Load(cmd.Process.Pid)
	assert.False(t, loaded)
}

func TestRecoveryBackoffTiming(t *testing.T) {
	backoff := wait.Backoff{
		Duration: 1 * time.Second,
		Factor:   2.0,
		Steps:    recoveryMaxAttempts,
		Cap:      30 * time.Second,
	}

	expectedDelays := []time.Duration{
		1 * time.Second,
		2 * time.Second,
		4 * time.Second,
		8 * time.Second,
		16 * time.Second,
	}

	for i, expected := range expectedDelays {
		actual := backoff.Step()
		assert.Equal(t, expected, actual, "step %d delay mismatch", i)
	}
}

func TestRecoveryRestart_MaxAttemptsExhausted(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "mount")
	require.NoError(t, os.Mkdir(target, 0o755))

	var attemptCount atomic.Int32

	m := &extendedMounter{
		driver: driver,
		Interface: &mockMounter{
			isLikelyNotMountPointFunc: func(path string) (bool, error) {
				return false, nil
			},
		},
		recoveryBackoff: wait.Backoff{
			Duration: 10 * time.Millisecond,
			Factor:   1.0,
			Steps:    recoveryMaxAttempts,
		},
		lookupChannel: mountedChannel(0),
		flushFunc:     func(chanId uint64) error { return nil },
		statFunc: func(name string) (os.FileInfo, error) {
			time.Sleep(30 * time.Second)
			return nil, fmt.Errorf("should not reach here")
		},
		runCmdOverride: func(op *mounter.MountOperation, recovery bool, sw switchWriter) (*exec.Cmd, error) {
			attemptCount.Add(1)
			cmd := exec.Command("/bin/sh", "-c", "exit 1")
			if err := cmd.Start(); err != nil {
				return nil, err
			}
			return cmd, nil
		},
	}

	op := &mounter.MountOperation{Target: target, FuseFd: 5}
	proc, attempts, err := m.recoveryRestart(op, target, &recoverySession{chanID: 0})
	assert.Nil(t, proc)
	require.Error(t, err)
	assert.Contains(t, err.Error(), fmt.Sprintf("recovery failed after %d attempts", recoveryMaxAttempts))
	assert.Equal(t, int32(recoveryMaxAttempts), attemptCount.Load())
	assert.Equal(t, recoveryMaxAttempts, attempts)
}

func TestRecoveryRestart_SucceedsAfterRetries(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "mount")
	require.NoError(t, os.Mkdir(target, 0o755))

	var attemptCount atomic.Int32

	m := &extendedMounter{
		driver: driver,
		Interface: &mockMounter{
			isLikelyNotMountPointFunc: func(path string) (bool, error) {
				return false, nil
			},
		},
		recoveryBackoff: wait.Backoff{
			Duration: 10 * time.Millisecond,
			Factor:   1.0,
			Steps:    recoveryMaxAttempts,
		},
		lookupChannel: mountedChannel(0),
		flushFunc:     func(chanId uint64) error { return nil },
		statFunc: func(name string) (os.FileInfo, error) {
			if attemptCount.Load() <= 2 {
				time.Sleep(5 * time.Second)
				return nil, fmt.Errorf("should not reach here")
			}
			return os.Stat(name)
		},
		runCmdOverride: func(op *mounter.MountOperation, recovery bool, sw switchWriter) (*exec.Cmd, error) {
			n := attemptCount.Add(1)
			assert.True(t, recovery)
			if n <= 2 {
				cmd := exec.Command("/bin/sh", "-c", "exit 1")
				if err := cmd.Start(); err != nil {
					return nil, err
				}
				return cmd, nil
			}
			cmd := exec.Command("/bin/sh", "-c", "sleep 300")
			if err := cmd.Start(); err != nil {
				return nil, err
			}
			return cmd, nil
		},
	}

	op := &mounter.MountOperation{
		Target: target,
		FuseFd: 5,
	}
	proc, attempts, err := m.recoveryRestart(op, target, &recoverySession{chanID: 0})
	require.NoError(t, err)
	require.NotNil(t, proc)
	defer func() { _ = proc.cmd.Process.Kill() }()

	assert.Equal(t, int32(3), attemptCount.Load())
	assert.Equal(t, 3, attempts)

	_, loaded := driver.pids.Load(proc.cmd.Process.Pid)
	assert.True(t, loaded, "recovered PID should be in pids map")
}

func TestRecoveryRestart_TerminatingStopsRecovery(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}
	driver.terminating.Store(true)

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "mount")
	require.NoError(t, os.Mkdir(target, 0o755))

	m := &extendedMounter{
		driver: driver,
		Interface: &mockMounter{
			isLikelyNotMountPointFunc: func(path string) (bool, error) {
				return false, nil
			},
		},
		runCmdOverride: func(op *mounter.MountOperation, recovery bool, sw switchWriter) (*exec.Cmd, error) {
			t.Fatal("runCmd should not be called when terminating")
			return nil, nil
		},
	}

	op := &mounter.MountOperation{Target: target, FuseFd: 5}
	proc, attempts, err := m.recoveryRestart(op, target, &recoverySession{chanID: 0})
	assert.Nil(t, proc)
	assert.Equal(t, 0, attempts)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "server terminating during recovery")
}

func TestSuperviseProcess_RecoverySuccess(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}

	// Start a process that exits immediately (simulating crash)
	proc, cmd := startTestProcess(t, "exit 1")
	trulyExited := make(chan error, 1)

	var processExitCalled atomic.Bool
	var recoverySuccessPid atomic.Int32
	var recoverySuccessAttempts atomic.Int32

	m := &extendedMounter{
		driver: driver,
		Interface: &mockMounter{
			isLikelyNotMountPointFunc: func(path string) (bool, error) {
				return false, nil
			},
		},
		recoveryBackoff: wait.Backoff{Duration: time.Millisecond, Factor: 1, Steps: 5},
		lookupChannel:   mountedChannel(42),
		flushFunc: func(chanId uint64) error {
			return nil // flush always succeeds
		},
		statFunc: func(name string) (os.FileInfo, error) {
			return os.Stat(name)
		},
		runCmdOverride: func(op *mounter.MountOperation, recovery bool, sw switchWriter) (*exec.Cmd, error) {
			cmd := exec.Command("/bin/sh", "-c", "sleep 300")
			if err := cmd.Start(); err != nil {
				return nil, err
			}
			return cmd, nil
		},
	}

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "mount")
	require.NoError(t, os.Mkdir(target, 0o755))

	var pipeFds [2]int
	require.NoError(t, syscall.Pipe(pipeFds[:]))
	_ = syscall.Close(pipeFds[1])

	op := &mounter.MountOperation{
		Target: target,
		FuseFd: pipeFds[0],
		OnProcessExit: func(exitErr error) {
			processExitCalled.Store(true)
		},
		OnRecoverySuccess: func(pid int, exitErr error, attempts int) {
			recoverySuccessPid.Store(int32(pid))
			recoverySuccessAttempts.Store(int32(attempts))
		},
	}
	driver.pids.Store(cmd.Process.Pid, cmd)

	driver.wg.Add(1)
	go m.superviseProcess(proc, op, &recoverySession{chanID: 42}, trulyExited)

	// The process exits immediately (exit 1), then recovery kicks in.
	// Recovery succeeds on first attempt (sleep 300), so the goroutine blocks on new proc.exited.
	// We need to wait a bit for recovery to complete, then verify state.
	time.Sleep(500 * time.Millisecond)

	assert.True(t, processExitCalled.Load(), "OnProcessExit should be called")
	assert.NotZero(t, recoverySuccessPid.Load(), "OnRecoverySuccess should be called with new pid")
	assert.Equal(t, int32(1), recoverySuccessAttempts.Load(), "should succeed on first attempt")

	// Original PID should be removed
	_, loaded := driver.pids.Load(cmd.Process.Pid)
	assert.False(t, loaded)

	// New PID should be stored
	newPid := int(recoverySuccessPid.Load())
	_, loaded = driver.pids.Load(newPid)
	assert.True(t, loaded, "recovered PID should be in pids map")

	// trulyExited should NOT be closed yet (new process still running)
	select {
	case <-trulyExited:
		t.Fatal("trulyExited should not be closed while recovered process is running")
	default:
	}

	// Set terminating before kill so the loop doesn't attempt another recovery
	driver.terminating.Store(true)
	storedCmd, _ := driver.pids.Load(newPid)
	_ = storedCmd.(*exec.Cmd).Process.Kill()

	select {
	case <-trulyExited:
	case <-time.After(3 * time.Second):
		t.Fatal("timeout waiting for supervision to finish after killing recovered process")
	}
}

func TestSuperviseProcess_FlushFailureAbortsRecovery(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}

	proc, cmd := startTestProcess(t, "exit 1")
	trulyExited := make(chan error, 1)

	var processExitCalled atomic.Bool
	var recoveryFailedCalled atomic.Bool
	var recoveryFailedAttempts atomic.Int32
	var flushCount atomic.Int32

	m := &extendedMounter{
		driver:        driver,
		lookupChannel: mountedChannel(99),
		flushFunc: func(chanId uint64) error {
			flushCount.Add(1)
			return fmt.Errorf("no such file or directory")
		},
		recoveryBackoff: wait.Backoff{
			Duration: 1 * time.Millisecond,
			Factor:   1.0,
			Steps:    recoveryMaxAttempts,
		},
	}

	op := &mounter.MountOperation{
		Target: "/tmp/test-flush-fail",
		OnProcessExit: func(exitErr error) {
			processExitCalled.Store(true)
		},
		OnRecoveryFailed: func(exitErr error, recoveryErr error, attempts int) {
			recoveryFailedCalled.Store(true)
			recoveryFailedAttempts.Store(int32(attempts))
			assert.Contains(t, recoveryErr.Error(), "flush fuse connection")
		},
	}
	driver.pids.Store(cmd.Process.Pid, cmd)

	driver.wg.Add(1)
	go m.superviseProcess(proc, op, &recoverySession{chanID: 99}, trulyExited)

	select {
	case <-trulyExited:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for supervision to finish")
	}

	assert.True(t, processExitCalled.Load(), "OnProcessExit should be called")
	assert.True(t, recoveryFailedCalled.Load(), "OnRecoveryFailed should be called")
	assert.Equal(t, int32(recoveryMaxAttempts), recoveryFailedAttempts.Load(),
		"all attempts should be exhausted when flush keeps failing")
	assert.Equal(t, int32(recoveryMaxAttempts), flushCount.Load(),
		"flush should be called once per attempt")
}

func TestSuperviseProcess_TerminatingDuringRecovery(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}

	proc, cmd := startTestProcess(t, "exit 1")
	trulyExited := make(chan error, 1)

	m := &extendedMounter{
		driver: driver,
		Interface: &mockMounter{
			isLikelyNotMountPointFunc: func(path string) (bool, error) {
				return false, nil
			},
		},
		recoveryBackoff: wait.Backoff{Duration: time.Millisecond, Factor: 1, Steps: 5},
		lookupChannel:   mountedChannel(42),
		flushFunc: func(chanId uint64) error {
			return nil
		},
		statFunc: func(name string) (os.FileInfo, error) {
			return os.Stat(name)
		},
		runCmdOverride: func(op *mounter.MountOperation, recovery bool, sw switchWriter) (*exec.Cmd, error) {
			cmd := exec.Command("/bin/sh", "-c", "sleep 300")
			if err := cmd.Start(); err != nil {
				return nil, err
			}
			return cmd, nil
		},
	}

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "mount")
	require.NoError(t, os.Mkdir(target, 0o755))

	var pipeFds2 [2]int
	require.NoError(t, syscall.Pipe(pipeFds2[:]))
	_ = syscall.Close(pipeFds2[1])

	op := &mounter.MountOperation{
		Target: target,
		FuseFd: pipeFds2[0],
		OnProcessExit: func(exitErr error) {
			// Set terminating DURING recovery (after OnProcessExit, before recoveryRestart finishes)
			driver.terminating.Store(true)
		},
		OnRecoverySuccess: func(pid int, exitErr error, attempts int) {},
	}
	driver.pids.Store(cmd.Process.Pid, cmd)

	driver.wg.Add(1)
	go m.superviseProcess(proc, op, &recoverySession{chanID: 42}, trulyExited)

	// Recovery succeeds, then sees terminating → SIGTERMs new process → process exits → loop breaks
	select {
	case <-trulyExited:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout: supervision should finish because post-recovery terminating check kills new process")
	}
}

// Verify startAndWaitReady works with recovery mode's internal 10s context
func TestRecoveryRestart_UsesRecoveryFlag(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "mount")
	require.NoError(t, os.Mkdir(target, 0o755))

	var gotRecovery atomic.Bool
	m := &extendedMounter{
		driver: driver,
		Interface: &mockMounter{
			isLikelyNotMountPointFunc: func(path string) (bool, error) {
				return false, nil
			},
		},
		recoveryBackoff: wait.Backoff{Duration: time.Millisecond, Factor: 1, Steps: 1},
		lookupChannel:   mountedChannel(0),
		flushFunc:       func(chanId uint64) error { return nil },
		statFunc: func(name string) (os.FileInfo, error) {
			return os.Stat(name)
		},
		runCmdOverride: func(op *mounter.MountOperation, recovery bool, sw switchWriter) (*exec.Cmd, error) {
			gotRecovery.Store(recovery)
			cmd := exec.Command("/bin/sh", "-c", "sleep 300")
			if err := cmd.Start(); err != nil {
				return nil, err
			}
			return cmd, nil
		},
	}

	op := &mounter.MountOperation{Target: target, FuseFd: 5}
	proc, _, err := m.recoveryRestart(op, target, &recoverySession{chanID: 0})
	require.NoError(t, err)
	require.NotNil(t, proc)
	defer func() { _ = proc.cmd.Process.Kill() }()

	assert.True(t, gotRecovery.Load(), "recoveryRestart should pass recovery=true to startAndWaitReady")
}

// TestSuperviseProcess_FdValidDuringRecoveryAndClosedAfter verifies the full fd lifecycle:
// - op.FuseFd remains valid across multiple crash-recovery cycles
// - op.FuseFd is closed by the defer when supervision exits
func TestSuperviseProcess_FdValidDuringRecoveryAndClosedAfter(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "mount")
	require.NoError(t, os.Mkdir(target, 0o755))

	var pipeFds [2]int
	require.NoError(t, syscall.Pipe(pipeFds[:]))
	_ = syscall.Close(pipeFds[1])
	fuseFd := pipeFds[0]

	var runCmdCount atomic.Int32
	var fdValidOnEachCall atomic.Bool
	fdValidOnEachCall.Store(true)

	m := &extendedMounter{
		driver: driver,
		Interface: &mockMounter{
			isLikelyNotMountPointFunc: func(path string) (bool, error) {
				return false, nil
			},
		},
		recoveryBackoff: wait.Backoff{Duration: time.Millisecond, Factor: 1, Steps: 5},
		lookupChannel:   mountedChannel(42),
		flushFunc:       func(chanId uint64) error { return nil },
		statFunc:        func(name string) (os.FileInfo, error) { return os.Stat(name) },
		runCmdOverride: func(op *mounter.MountOperation, recovery bool, sw switchWriter) (*exec.Cmd, error) {
			var stat unix.Stat_t
			if err := unix.Fstat(op.FuseFd, &stat); err != nil {
				fdValidOnEachCall.Store(false)
			}
			runtime.GC()
			if err := unix.Fstat(op.FuseFd, &stat); err != nil {
				fdValidOnEachCall.Store(false)
			}

			n := runCmdCount.Add(1)
			if n <= 2 {
				cmd := exec.Command("/bin/sh", "-c", "exit 1")
				if err := cmd.Start(); err != nil {
					return nil, err
				}
				return cmd, nil
			}
			cmd := exec.Command("/bin/sh", "-c", "sleep 300")
			if err := cmd.Start(); err != nil {
				return nil, err
			}
			return cmd, nil
		},
	}

	proc, cmd := startTestProcess(t, "exit 1")
	trulyExited := make(chan error, 1)

	op := &mounter.MountOperation{
		Target:            target,
		FuseFd:            fuseFd,
		OnProcessExit:     func(exitErr error) {},
		OnRecoverySuccess: func(pid int, exitErr error, attempts int) {},
	}
	driver.pids.Store(cmd.Process.Pid, cmd)
	driver.activeTargets.Store(target, struct{}{})

	driver.wg.Add(1)
	go m.superviseProcess(proc, op, &recoverySession{chanID: 42}, trulyExited)

	// Wait for crashes + recoveries to settle (2 crashes, succeed on 3rd)
	require.Eventually(t, func() bool {
		return runCmdCount.Load() >= 3
	}, 5*time.Second, 50*time.Millisecond, "expected 3 runCmd calls")

	assert.True(t, fdValidOnEachCall.Load(), "FuseFd must be valid on every runCmd call (including after GC)")

	// Terminate the surviving process
	driver.terminating.Store(true)
	driver.pids.Range(func(key, value any) bool {
		_ = value.(*exec.Cmd).Process.Kill()
		return true
	})

	select {
	case <-trulyExited:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for supervision to finish")
	}

	// After supervision exits, the defer should have closed fuseFd
	var stat unix.Stat_t
	err := unix.Fstat(fuseFd, &stat)
	assert.Error(t, err, "FuseFd should be closed after supervision exits")
}

// TestSuperviseProcess_MaxAttemptsExhausted_FullCleanup drives the complete
// superviseProcess path through max-attempts exhaustion and verifies every
// resource is released: activeTargets cleared, fuseFd closed, trulyExited
// closed, pids map empty.
func TestSuperviseProcess_MaxAttemptsExhausted_FullCleanup(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "mount")
	require.NoError(t, os.Mkdir(target, 0o755))

	// Given: a real pipe fd to track close
	var pipeFds [2]int
	require.NoError(t, syscall.Pipe(pipeFds[:]))
	_ = syscall.Close(pipeFds[1])
	fuseFd := pipeFds[0]

	var recoveryFailedCalled atomic.Bool

	m := &extendedMounter{
		driver: driver,
		Interface: &mockMounter{
			isLikelyNotMountPointFunc: func(path string) (bool, error) {
				return false, nil
			},
		},
		recoveryBackoff: wait.Backoff{Duration: time.Millisecond, Factor: 1, Steps: recoveryMaxAttempts},
		lookupChannel:   mountedChannel(42),
		flushFunc:       func(chanId uint64) error { return nil },
		statFunc: func(name string) (os.FileInfo, error) {
			time.Sleep(30 * time.Second)
			return nil, fmt.Errorf("unreachable")
		},
		runCmdOverride: func(op *mounter.MountOperation, recovery bool, sw switchWriter) (*exec.Cmd, error) {
			cmd := exec.Command("/bin/sh", "-c", "exit 1")
			require.NoError(t, cmd.Start())
			return cmd, nil
		},
	}

	proc, cmd := startTestProcess(t, "exit 1")
	trulyExited := make(chan error, 1)

	op := &mounter.MountOperation{
		Target:        target,
		FuseFd:        fuseFd,
		OnProcessExit: func(exitErr error) {},
		OnRecoveryFailed: func(exitErr error, recoveryErr error, attempts int) {
			recoveryFailedCalled.Store(true)
			assert.Equal(t, recoveryMaxAttempts, attempts)
		},
	}
	driver.pids.Store(cmd.Process.Pid, cmd)
	driver.activeTargets.Store(target, struct{}{})

	// When: supervise runs with recovery=true and all restarts fail
	driver.wg.Add(1)
	go m.superviseProcess(proc, op, &recoverySession{chanID: 42}, trulyExited)

	select {
	case <-trulyExited:
	case <-time.After(10 * time.Second):
		t.Fatal("timeout waiting for supervision to finish")
	}

	// Then: everything is cleaned up
	assert.True(t, recoveryFailedCalled.Load(), "OnRecoveryFailed must be called")

	_, loaded := driver.activeTargets.Load(target)
	assert.False(t, loaded, "activeTargets must be cleared after exhaustion")

	pidCount := 0
	driver.pids.Range(func(_, _ any) bool { pidCount++; return true })
	assert.Equal(t, 0, pidCount, "pids map must be empty")

	var st unix.Stat_t
	assert.Error(t, unix.Fstat(fuseFd, &st), "fuseFd must be closed")
}

// TestSuperviseProcess_MultipleCrashRecoveryCycles verifies state consistency
// across two full crash → recovery cycles: the process crashes, recovers, runs,
// crashes again, recovers again; pids map always has exactly one entry and
// activeTargets stays populated until final termination.
func TestSuperviseProcess_MultipleCrashRecoveryCycles(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "mount")
	require.NoError(t, os.Mkdir(target, 0o755))

	var pipeFds [2]int
	require.NoError(t, syscall.Pipe(pipeFds[:]))
	_ = syscall.Close(pipeFds[1])

	// crashGate controls when the "recovered" process should crash again.
	// Send true to crash, false to stay alive.
	crashGate := make(chan bool, 10)

	var recoveryCount atomic.Int32

	m := &extendedMounter{
		driver: driver,
		Interface: &mockMounter{
			isLikelyNotMountPointFunc: func(path string) (bool, error) {
				return false, nil
			},
		},
		recoveryBackoff: wait.Backoff{Duration: time.Millisecond, Factor: 1, Steps: recoveryMaxAttempts},
		lookupChannel:   mountedChannel(42),
		flushFunc:       func(chanId uint64) error { return nil },
		statFunc:        func(name string) (os.FileInfo, error) { return os.Stat(name) },
		runCmdOverride: func(op *mounter.MountOperation, recovery bool, sw switchWriter) (*exec.Cmd, error) {
			shouldCrash := <-crashGate
			var script string
			if shouldCrash {
				script = "exit 1"
			} else {
				script = "sleep 300"
			}
			cmd := exec.Command("/bin/sh", "-c", script)
			require.NoError(t, cmd.Start())
			return cmd, nil
		},
	}

	proc, cmd := startTestProcess(t, "exit 1")
	trulyExited := make(chan error, 1)

	op := &mounter.MountOperation{
		Target:        target,
		FuseFd:        pipeFds[0],
		OnProcessExit: func(exitErr error) {},
		OnRecoverySuccess: func(pid int, exitErr error, attempts int) {
			recoveryCount.Add(1)
		},
	}
	driver.pids.Store(cmd.Process.Pid, cmd)
	driver.activeTargets.Store(target, struct{}{})

	driver.wg.Add(1)
	go m.superviseProcess(proc, op, &recoverySession{chanID: 42}, trulyExited)

	// Cycle 1: initial crash → recovery restart succeeds → stays alive
	crashGate <- false // recovery restart: succeed (sleep 300)

	require.Eventually(t, func() bool {
		return recoveryCount.Load() >= 1
	}, 5*time.Second, 50*time.Millisecond, "first recovery should complete")

	// Verify state: exactly one pid, activeTargets populated
	pidCount := 0
	var lastPid int
	driver.pids.Range(func(k, _ any) bool { pidCount++; lastPid = k.(int); return true })
	assert.Equal(t, 1, pidCount, "exactly one pid after first recovery")
	_, loaded := driver.activeTargets.Load(target)
	assert.True(t, loaded, "activeTargets should be populated")

	// Cycle 2: kill the recovered process → triggers second recovery
	storedCmd, _ := driver.pids.Load(lastPid)
	_ = storedCmd.(*exec.Cmd).Process.Kill()
	crashGate <- false // second recovery: succeed

	require.Eventually(t, func() bool {
		return recoveryCount.Load() >= 2
	}, 5*time.Second, 50*time.Millisecond, "second recovery should complete")

	// Verify state again
	pidCount = 0
	driver.pids.Range(func(k, _ any) bool { pidCount++; lastPid = k.(int); return true })
	assert.Equal(t, 1, pidCount, "exactly one pid after second recovery")
	_, loaded = driver.activeTargets.Load(target)
	assert.True(t, loaded, "activeTargets should still be populated")

	// Terminate
	driver.terminating.Store(true)
	storedCmd, _ = driver.pids.Load(lastPid)
	_ = storedCmd.(*exec.Cmd).Process.Kill()

	select {
	case <-trulyExited:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for supervision to finish")
	}
}

// TestSuperviseProcess_FdClosedDuringRecovery simulates a fuse pod deletion
// that closes the FUSE fd while recovery is in progress. The flush function
// should fail (EBADF on closed fd) and recovery should abort cleanly.
func TestSuperviseProcess_FdClosedDuringRecovery(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "mount")
	require.NoError(t, os.Mkdir(target, 0o755))

	var pipeFds [2]int
	require.NoError(t, syscall.Pipe(pipeFds[:]))
	_ = syscall.Close(pipeFds[1])
	fuseFd := pipeFds[0]

	var recoveryFailedCalled atomic.Bool

	m := &extendedMounter{
		driver:        driver,
		lookupChannel: mountedChannel(42),
		flushFunc: func(chanId uint64) error {
			return fmt.Errorf("flush failed: EBADF")
		},
		recoveryBackoff: wait.Backoff{
			Duration: 1 * time.Millisecond,
			Factor:   1.0,
			Steps:    recoveryMaxAttempts,
		},
	}

	proc, cmd := startTestProcess(t, "exit 1")
	trulyExited := make(chan error, 1)

	op := &mounter.MountOperation{
		Target: target,
		FuseFd: fuseFd,
		OnProcessExit: func(exitErr error) {
			_ = unix.Close(fuseFd)
		},
		OnRecoveryFailed: func(exitErr error, recoveryErr error, attempts int) {
			recoveryFailedCalled.Store(true)
			assert.Contains(t, recoveryErr.Error(), "EBADF")
		},
	}
	driver.pids.Store(cmd.Process.Pid, cmd)
	driver.activeTargets.Store(target, struct{}{})

	driver.wg.Add(1)
	go m.superviseProcess(proc, op, &recoverySession{chanID: 42}, trulyExited)

	select {
	case <-trulyExited:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for supervision to finish")
	}

	assert.True(t, recoveryFailedCalled.Load(), "OnRecoveryFailed should be called when fd is closed")
	_, loaded := driver.activeTargets.Load(target)
	assert.False(t, loaded, "activeTargets must be cleared")
}

// TestTerminate_OverlayBeforeTerminating exercises the Terminate() ordering:
// TerminateOverlays runs first, then terminating is set, then pids are killed.
// If a supervise loop completes recovery restart in the window between overlay
// teardown and terminating=true, the newly started process must still be killed
// by the subsequent pids.Range SIGTERM (or by the post-recovery terminating check).
func TestTerminate_OverlayBeforeTerminating(t *testing.T) {
	driver := &Driver{
		pids:           new(sync.Map),
		monitorManager: server.NewMountMonitorManager(),
		overlay:        server.NewOverlayManager(mount.NewFakeMounter(nil)),
	}

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "mount")
	require.NoError(t, os.Mkdir(target, 0o755))

	var pipeFds [2]int
	require.NoError(t, syscall.Pipe(pipeFds[:]))
	_ = syscall.Close(pipeFds[1])

	// recoveryGate blocks until we release it — simulates recovery happening
	// in the window between TerminateOverlays and terminating.Store(true).
	recoveryGate := make(chan struct{})
	var recoveryPid atomic.Int32

	m := &extendedMounter{
		driver: driver,
		Interface: &mockMounter{
			isLikelyNotMountPointFunc: func(path string) (bool, error) {
				return false, nil
			},
		},
		recoveryBackoff: wait.Backoff{Duration: time.Millisecond, Factor: 1, Steps: 5},
		lookupChannel:   mountedChannel(42),
		flushFunc:       func(chanId uint64) error { return nil },
		statFunc:        func(name string) (os.FileInfo, error) { return os.Stat(name) },
		runCmdOverride: func(op *mounter.MountOperation, recovery bool, sw switchWriter) (*exec.Cmd, error) {
			<-recoveryGate
			cmd := exec.Command("/bin/sh", "-c", "sleep 300")
			require.NoError(t, cmd.Start())
			return cmd, nil
		},
	}

	// Given: a process that crashes immediately
	proc, cmd := startTestProcess(t, "exit 1")
	trulyExited := make(chan error, 1)

	op := &mounter.MountOperation{
		Target:        target,
		FuseFd:        pipeFds[0],
		OnProcessExit: func(exitErr error) {},
		OnRecoverySuccess: func(pid int, exitErr error, attempts int) {
			recoveryPid.Store(int32(pid))
		},
	}
	driver.pids.Store(cmd.Process.Pid, cmd)
	driver.activeTargets.Store(target, struct{}{})

	driver.wg.Add(1)
	go m.superviseProcess(proc, op, &recoverySession{chanID: 42}, trulyExited)

	// When: wait for the crash to trigger recovery, then let recovery proceed
	// right as we call Terminate — simulating the race window
	time.Sleep(100 * time.Millisecond)

	terminateDone := make(chan struct{})
	go func() {
		defer close(terminateDone)
		driver.Terminate()
	}()

	// Release recovery — it runs between TerminateOverlays and terminating
	time.Sleep(50 * time.Millisecond)
	close(recoveryGate)

	// Then: Terminate must complete (wg.Wait returns) — not hang
	select {
	case <-terminateDone:
	case <-time.After(10 * time.Second):
		t.Fatal("Terminate() hung — recovery in the overlay→terminating window was not cleaned up")
	}

	// Then: trulyExited must be closed
	select {
	case <-trulyExited:
	case <-time.After(2 * time.Second):
		t.Fatal("trulyExited not closed after Terminate")
	}
}

// TestSuperviseProcess_TerminateDuringBackoffSleep verifies that when
// Terminate() sets terminating=true while recoveryRestart is in a backoff
// sleep, the loop exits at the next iteration's terminating check and
// wg.Wait() does not block longer than the sleep duration.
func TestSuperviseProcess_TerminateDuringBackoffSleep(t *testing.T) {
	driver := &Driver{
		pids:           new(sync.Map),
		monitorManager: server.NewMountMonitorManager(),
		overlay:        server.NewOverlayManager(mount.NewFakeMounter(nil)),
	}

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "mount")
	require.NoError(t, os.Mkdir(target, 0o755))

	var pipeFds [2]int
	require.NoError(t, syscall.Pipe(pipeFds[:]))
	_ = syscall.Close(pipeFds[1])

	// Given: backoff sleep of 200ms — short enough for the test, long enough
	// to prove Terminate waits for it
	backoffDuration := 200 * time.Millisecond
	var attemptCount atomic.Int32

	m := &extendedMounter{
		driver: driver,
		Interface: &mockMounter{
			isLikelyNotMountPointFunc: func(path string) (bool, error) {
				return false, nil
			},
		},
		recoveryBackoff: wait.Backoff{
			Duration: backoffDuration,
			Factor:   1.0,
			Steps:    recoveryMaxAttempts,
		},
		lookupChannel: mountedChannel(42),
		flushFunc:     func(chanId uint64) error { return nil },
		statFunc: func(name string) (os.FileInfo, error) {
			time.Sleep(30 * time.Second)
			return nil, fmt.Errorf("unreachable")
		},
		runCmdOverride: func(op *mounter.MountOperation, recovery bool, sw switchWriter) (*exec.Cmd, error) {
			attemptCount.Add(1)
			cmd := exec.Command("/bin/sh", "-c", "exit 1")
			require.NoError(t, cmd.Start())
			return cmd, nil
		},
	}

	// Given: first process crashes immediately → enters recovery loop
	proc, cmd := startTestProcess(t, "exit 1")
	trulyExited := make(chan error, 1)

	op := &mounter.MountOperation{
		Target:        target,
		FuseFd:        pipeFds[0],
		OnProcessExit: func(exitErr error) {},
		OnRecoveryFailed: func(exitErr error, recoveryErr error, attempts int) {
			assert.Contains(t, recoveryErr.Error(), "server terminating during recovery")
		},
	}
	driver.pids.Store(cmd.Process.Pid, cmd)
	driver.activeTargets.Store(target, struct{}{})

	driver.wg.Add(1)
	go m.superviseProcess(proc, op, &recoverySession{chanID: 42}, trulyExited)

	// When: wait for first failed restart attempt, then set terminating
	// during the backoff sleep before the second attempt
	require.Eventually(t, func() bool {
		return attemptCount.Load() >= 1
	}, 5*time.Second, 10*time.Millisecond)

	// Set terminating while the loop is sleeping before attempt 2
	driver.terminating.Store(true)

	// Then: supervise must exit within backoff duration + margin
	select {
	case <-trulyExited:
	case <-time.After(backoffDuration + 2*time.Second):
		t.Fatal("supervise hung during backoff sleep after terminating was set")
	}

	_, loaded := driver.activeTargets.Load(target)
	assert.False(t, loaded, "activeTargets must be cleared")
	assert.Equal(t, int32(1), attemptCount.Load(),
		"only one restart attempt should run; terminating during backoff must prevent the next attempt")
}

func TestRecoveryRestart_FlushesBeforeEachAttempt(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "mount")
	require.NoError(t, os.Mkdir(target, 0o755))

	var flushCount atomic.Int32
	var attemptCount atomic.Int32

	m := &extendedMounter{
		driver: driver,
		Interface: &mockMounter{
			isLikelyNotMountPointFunc: func(path string) (bool, error) {
				return false, nil
			},
		},
		recoveryBackoff: wait.Backoff{
			Duration: 1 * time.Millisecond,
			Factor:   1.0,
			Steps:    recoveryMaxAttempts,
		},
		lookupChannel: mountedChannel(42),
		flushFunc: func(chanId uint64) error {
			flushCount.Add(1)
			return nil
		},
		statFunc: func(name string) (os.FileInfo, error) {
			time.Sleep(30 * time.Second)
			return nil, fmt.Errorf("unreachable")
		},
		runCmdOverride: func(op *mounter.MountOperation, recovery bool, sw switchWriter) (*exec.Cmd, error) {
			attemptCount.Add(1)
			cmd := exec.Command("/bin/sh", "-c", "exit 1")
			require.NoError(t, cmd.Start())
			return cmd, nil
		},
	}

	op := &mounter.MountOperation{Target: target, FuseFd: 5}
	_, attempts, err := m.recoveryRestart(op, op.Target, &recoverySession{chanID: 42})

	require.Error(t, err)
	assert.Equal(t, recoveryMaxAttempts, attempts)
	assert.Equal(t, int32(recoveryMaxAttempts), flushCount.Load(),
		"flush should be called before every attempt, not just the first")
	assert.Equal(t, int32(recoveryMaxAttempts), attemptCount.Load())
}

func TestRecoveryRestart_TerminateDuringBackoffPreventsNextAttempt(t *testing.T) {
	driver := &Driver{pids: new(sync.Map)}

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "mount")
	require.NoError(t, os.Mkdir(target, 0o755))

	var attemptCount atomic.Int32
	firstAttemptDone := make(chan struct{}, 1)

	m := &extendedMounter{
		driver: driver,
		Interface: &mockMounter{
			isLikelyNotMountPointFunc: func(path string) (bool, error) {
				return false, nil
			},
		},
		recoveryBackoff: wait.Backoff{
			Duration: 500 * time.Millisecond,
			Factor:   1.0,
			Steps:    recoveryMaxAttempts,
		},
		lookupChannel: mountedChannel(42),
		flushFunc:     func(chanId uint64) error { return nil },
		statFunc: func(name string) (os.FileInfo, error) {
			time.Sleep(30 * time.Second)
			return nil, fmt.Errorf("unreachable")
		},
		runCmdOverride: func(op *mounter.MountOperation, recovery bool, sw switchWriter) (*exec.Cmd, error) {
			count := attemptCount.Add(1)
			if count == 1 {
				select {
				case firstAttemptDone <- struct{}{}:
				default:
				}
			}
			cmd := exec.Command("/bin/sh", "-c", "exit 1")
			require.NoError(t, cmd.Start())
			return cmd, nil
		},
	}

	op := &mounter.MountOperation{Target: target, FuseFd: 5}

	done := make(chan struct{})
	var result error
	go func() {
		_, _, result = m.recoveryRestart(op, op.Target, &recoverySession{chanID: 42})
		close(done)
	}()

	<-firstAttemptDone
	time.Sleep(50 * time.Millisecond)
	driver.terminating.Store(true)

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("recoveryRestart did not exit after terminating was set during backoff")
	}

	require.Error(t, result)
	assert.Contains(t, result.Error(), "server terminating during recovery backoff")
	assert.Equal(t, int32(1), attemptCount.Load(),
		"only one attempt should run; terminating during backoff must prevent further attempts")
}
