package ossfs2

import (
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildOssfs2Args(t *testing.T) {
	target := "/mnt/ossfs2-bucket"
	session := &recoverySession{stateDir: t.TempDir()}

	tests := []struct {
		name     string
		op       *mounter.MountOperation
		fuseFd   int
		session  *recoverySession
		wantArgs []string
	}{
		{
			name: "legacy mode without fd-passing",
			op: &mounter.MountOperation{
				Target:  target,
				Args:    []string{"-ourl=oss-cn-hangzhou.aliyuncs.com"},
				Options: []string{"ro"},
			},
			fuseFd: 0,
			wantArgs: []string{
				"mount", target,
				"-ourl=oss-cn-hangzhou.aliyuncs.com",
				"--ro",
				"-f",
			},
		},
		{
			name: "fd-passing mode without recovery",
			op: &mounter.MountOperation{
				Target: target,
			},
			fuseFd: 5,
			wantArgs: []string{
				"mount", target,
				"-f",
				"--fuse_device_fd=3",
			},
		},
		{
			name: "fd-passing mode with recovery",
			op: &mounter.MountOperation{
				Target: target,
			},
			fuseFd:  5,
			session: session,
			wantArgs: []string{
				"mount", target,
				"-f",
				"--runtime_state_dir=" + session.stateDir,
				"--fuse_device_fd=3",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.op.FuseFd = tt.fuseFd
			assert.Equal(t, tt.wantArgs, buildOssfs2Args(tt.op, tt.session))
		})
	}
}

// TestFuseFdSurvivesDupAndGC verifies that the unix.Dup pattern used in runCmd
// keeps the original fd alive across multiple child process lifecycles and GC cycles.
// This is the core test for the fix: without Dup, os.NewFile's GC finalizer would
// close the original fd after the first recovery transition.
func TestFuseFdSurvivesDupAndGC(t *testing.T) {
	var pipeFds [2]int
	require.NoError(t, syscall.Pipe(pipeFds[:]))
	_ = syscall.Close(pipeFds[1])
	originalFd := pipeFds[0]

	for i := 0; i < 3; i++ {
		dupFd, err := unix.Dup(originalFd)
		require.NoError(t, err, "Dup should succeed on iteration %d", i)

		fuseFile := os.NewFile(uintptr(dupFd), "/dev/fuse")
		cmd := exec.Command("/bin/sh", "-c", "exit 0")
		cmd.ExtraFiles = []*os.File{fuseFile}
		require.NoError(t, cmd.Start())
		_ = fuseFile.Close()
		_ = cmd.Wait()

		runtime.GC()
		runtime.GC()

		var stat unix.Stat_t
		err = unix.Fstat(originalFd, &stat)
		require.NoError(t, err, "original fd must survive iteration %d", i)
	}

	_ = unix.Close(originalFd)

	var stat unix.Stat_t
	err := unix.Fstat(originalFd, &stat)
	assert.Error(t, err, "fd should be invalid after explicit Close")
}
