package oss

import (
	"crypto/rand"
	"os"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	mountutils "k8s.io/mount-utils"
)

// An open directory keeps the bind mount busy without requiring an OSS daemon.
func busyBindMount(t *testing.T, target string) *os.File {
	t.Helper()
	source := t.TempDir()
	require.NoError(t, os.MkdirAll(target, 0755))
	err := unix.Mount(source, target, "", unix.MS_BIND, "")
	if err == unix.EPERM || err == unix.EACCES {
		t.Skipf("bind mount not permitted: %v", err)
	}
	require.NoError(t, err)
	t.Cleanup(func() { _ = unix.Unmount(target, unix.MNT_DETACH) })
	dir, err := os.Open(target)
	require.NoError(t, err)
	t.Cleanup(func() { _ = dir.Close() })
	return dir
}

func TestNodeUnpublishVolumeBusy(t *testing.T) {
	ns := setupTestNodeServer(t, mountutils.NewWithoutSystemd(""), false)
	target := t.TempDir()
	dir := busyBindMount(t, target)
	req := &csi.NodeUnpublishVolumeRequest{VolumeId: "test-volume", TargetPath: target}

	_, err := ns.NodeUnpublishVolume(t.Context(), req)
	require.Equal(t, codes.Internal, status.Code(err))
	require.ErrorContains(t, err, unix.EBUSY.Error())
	_, err = mounterutils.GetFuseConnectionID(target)
	require.NoError(t, err, "busy target must remain mounted for kubelet to retry")

	require.NoError(t, dir.Close())
	for range 2 {
		_, err = ns.NodeUnpublishVolume(t.Context(), req)
		require.NoError(t, err)
		require.NoDirExists(t, target)
	}
}

func TestNodeUnstageVolumeBusy(t *testing.T) {
	ns := setupTestNodeServer(t, mountutils.NewWithoutSystemd(""), false)
	defer mounterutils.SetFuseAttachBaseDir(mounterutils.GetFuseAttachBaseDir())
	mounterutils.SetFuseAttachBaseDir(t.TempDir())
	req := &csi.NodeUnstageVolumeRequest{VolumeId: rand.Text(), StagingTargetPath: t.TempDir()}
	attach := mounterutils.GetAttachPath(req.VolumeId, mounterutils.OssFuseAttachDir)
	busyBindMount(t, attach)

	_, err := ns.NodeUnstageVolume(t.Context(), req)
	require.NoError(t, err)
	require.NoDirExists(t, attach)
}
