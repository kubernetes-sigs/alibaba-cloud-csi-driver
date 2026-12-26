// Copyright 2026 The Kubernetes Authors.
// SPDX-License-Identifier: Apache-2.0

package chart_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"

	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/features"
)

func aioDeployment(t *testing.T, options ...string) appsv1.DeploymentSpec {
	t.Helper()
	resources := renderChart(t, options...)
	var deployment appsv1.DeploymentSpec
	if err := json.Unmarshal(findResource(t, resources, "Deployment", "csi-provisioner").Spec, &deployment); err != nil {
		t.Fatal(err)
	}
	return deployment
}

func TestAIODisabledKeepsStandaloneSidecars(t *testing.T) {
	deployment := aioDeployment(t)
	for _, name := range []string{"external-disk-provisioner", "external-disk-attacher", "external-disk-resizer", "external-csi-snapshotter", "external-nas-provisioner", "external-oss-provisioner"} {
		container(t, deployment.Template.Spec, name)
	}
	for _, c := range deployment.Template.Spec.Containers {
		if strings.HasPrefix(c.Name, "csi-sidecars-") {
			t.Fatalf("unexpected AIO container %s with default values", c.Name)
		}
	}
}

func TestAIOEnabledReplacesStandaloneSidecars(t *testing.T) {
	deployment := aioDeployment(t, "--set", "deploy.sidecars.aio.enabled=true",
		"--set", "csi.local.enabled=true", "--set", "csi.bmcpfs.enabled=true", "--set", "csi.ens.enabled=true")
	// local and ens keep their standalone sidecars even with AIO enabled.
	keep := []string{"external-snapshot-controller",
		"external-local-provisioner", "external-local-resizer",
		"external-ens-provisioner", "external-ens-attacher"}
	for _, c := range deployment.Template.Spec.Containers {
		if strings.HasPrefix(c.Name, "external-") && !slices.Contains(keep, c.Name) {
			t.Fatalf("standalone sidecar %s must be replaced by AIO", c.Name)
		}
	}
	// The csi-plugin controller and cluster-wide snapshot-controller stay.
	container(t, deployment.Template.Spec, "csi-provisioner")
	for _, name := range keep {
		container(t, deployment.Template.Spec, name)
	}

	want := map[string]struct {
		controllers string
		port        string
		fstype      string
	}{
		"disk":   {"attacher,provisioner,resizer,snapshotter", ":8080", "ext4"},
		"nas":    {"provisioner,resizer", ":8090", "nfs"},
		"oss":    {"attacher,provisioner", ":8100", "ossfs"},
		"bmcpfs": {"attacher,provisioner,resizer", ":8120", "bmcpfs"},
	}
	for driver, w := range want {
		c := container(t, deployment.Template.Spec, "csi-sidecars-"+driver)
		if !strings.Contains(c.Image, "acs/kubernetes-csi:") {
			t.Errorf("%s: unexpected image %s", driver, c.Image)
		}
		for _, arg := range []string{
			"--controllers=" + w.controllers,
			"--http-endpoint=" + w.port,
			"--csi-address=/csi/csi.sock",
			"--leader-election=true",
			"--provisioner-volume-name-prefix=" + driver,
			"--provisioner-default-fstype=" + w.fstype,
			"--resizer-handle-volume-inuse-error=false",
		} {
			if !slices.Contains(c.Args, arg) {
				t.Errorf("%s: missing arg %s", driver, arg)
			}
		}
		if len(c.Ports) != 1 || c.Ports[0].Name != driver+"-aio-http" {
			t.Errorf("%s: unexpected ports %v", driver, c.Ports)
		}
		if c.LivenessProbe != nil || c.ReadinessProbe != nil {
			t.Errorf("%s: standby replicas never bind the HTTP port; HTTP probes must be absent, got liveness=%+v readiness=%+v", driver, c.LivenessProbe, c.ReadinessProbe)
		}
		if len(c.VolumeMounts) != 1 || c.VolumeMounts[0].Name != driver+"-provisioner-dir" || c.VolumeMounts[0].MountPath != "/csi" {
			t.Errorf("%s: unexpected mounts %v", driver, c.VolumeMounts)
		}
	}

	snapctl := container(t, deployment.Template.Spec, "external-snapshot-controller")
	if !strings.Contains(snapctl.Image, "acs/aio-snapshot-controller:") {
		t.Errorf("unexpected snapshot-controller image %s", snapctl.Image)
	}

	disk := container(t, deployment.Template.Spec, "csi-sidecars-disk")
	for _, arg := range []string{
		"--attacher-worker-threads=1200", "--attacher-timeout=150s",
		"--provisioner-strict-topology=true", "--resizer-extra-modify-metadata",
		"--snapshotter-snapshot-name-prefix=alibabacloud-disk",
		"--snapshotter-groupsnapshot-name-prefix=alibabacloud-disk",
	} {
		if !slices.Contains(disk.Args, arg) {
			t.Errorf("disk: missing arg %s", arg)
		}
	}
}

func TestAIODiskGroupSnapshotMatchesDriver(t *testing.T) {
	for _, gates := range []string{
		"",
		"EnableVolumeGroupSnapshots=true",
		"EnableVolumeGroupSnapshots=false",
		"DiskParallelAttach=true, EnableVolumeGroupSnapshots = true",
		"AllAlpha=true",
		"EnableVolumeGroupSnapshots=false,AllAlpha=true",
		"EnableVolumeGroupSnapshots=true,EnableVolumeGroupSnapshots=false",
	} {
		t.Run("featureGates="+gates, func(t *testing.T) {
			driver := features.FunctionalMutableFeatureGate.DeepCopy()
			if err := driver.Set(gates); err != nil {
				t.Fatal(err)
			}
			deployment := aioDeployment(t, "--set", "deploy.sidecars.aio.enabled=true",
				"--set-string", "deploy.featureGates="+strings.ReplaceAll(gates, ",", "\\,"))
			disk := container(t, deployment.Template.Spec, "csi-sidecars-disk")
			want := "--feature-gates=CSIVolumeGroupSnapshot=" + strconv.FormatBool(driver.Enabled(features.EnableVolumeGroupSnapshots))
			if !slices.Contains(disk.Args, want) {
				t.Errorf("expected %s in disk AIO args, got %v", want, disk.Args)
			}
		})
	}
}

func TestAIOEnabledGrantsCSIDriverRBAC(t *testing.T) {
	for _, enabled := range []string{"false", "true"} {
		// renderedResource does not decode ClusterRole rules, so assert on
		// the raw rendered manifest.
		raw := renderChartRaw(t, "--set", "deploy.sidecars.aio.enabled="+enabled)
		has := strings.Contains(raw, `resources: ["csidrivers"]`)
		if has != (enabled == "true") {
			t.Errorf("aio=%v: csidrivers rule present=%v", enabled, has)
		}
	}
}

func renderChartRaw(t *testing.T, options ...string) string {
	t.Helper()
	if _, err := exec.LookPath("helm"); err != nil {
		t.Skip("helm is required")
	}
	args := append([]string{"template", "test", ".", "--namespace", "csi-test"}, options...)
	cmd := exec.CommandContext(t.Context(), "helm", args...)
	cmd.Env = append(os.Environ(), "KUBECONFIG=/dev/null")
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("helm template: %v", err)
	}
	return string(output)
}
