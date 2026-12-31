package mounter

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"

	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"k8s.io/klog/v2"
	"k8s.io/mount-utils"
)

const timeout = time.Second * 10

type OssCmdMounter struct {
	execPath string
	volumeID string
	mount.Interface
}

var _ Mounter = &OssCmdMounter{}

func NewOssCmdMounter(execPath, volumeID string, inner mount.Interface) Mounter {
	return &OssCmdMounter{
		execPath:  execPath,
		volumeID:  volumeID,
		Interface: inner,
	}
}

func (m *OssCmdMounter) ExtendedMount(ctx context.Context, op *MountOperation) error {
	if op == nil {
		return nil
	}
	if op.FdPassing || op.Recovery {
		klog.Warningf("CmdMounter: FdPassing or Recovery is not supported, fallback to default mounter")
	}

	args := []string{"--scope", "--", m.execPath}
	args = append(args, getArgs(op)...)
	cmd := exec.CommandContext(ctx, "systemd-run", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to execute ossfs: %w", err)
	}
	return nil
}

func getArgs(op *MountOperation) []string {
	if op == nil {
		return nil
	}
	launch := mounterutils.OSSLaunch{Client: op.FsType, MetricsPath: &op.MetricsPath}
	options := launch.ApplyOptionDefaults(op.Options)
	switch op.FsType {
	case mounterutils.OssFsType:
		return mount.MakeMountArgs(op.Source, op.Target, "", options)
	case mounterutils.OssFs2Type:
		args := []string{"mount", op.Target}
		args = append(args, op.Args...)
		for _, o := range options {
			args = append(args, fmt.Sprintf("--%s", o))
		}
		return args
	default:
		return nil
	}
}
