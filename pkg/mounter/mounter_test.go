package mounter

import (
	"context"
	"errors"
	"testing"

	mounterutils "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/mounter/utils"
	"github.com/stretchr/testify/assert"
)

func TestOssCmdMetricsArgs(t *testing.T) {
	const dir = "/var/run/ossfs/pod/volume"
	op := &MountOperation{
		Target:      "/direct-mount",
		FsType:      mounterutils.OssFsType,
		Options:     []string{"use_metrics", "metrics_dir=/invalid"},
		MetricsPath: dir,
	}
	args := getArgs(op)
	assert.Contains(t, args, "use_metrics,metrics_dir="+dir)
	op.FsType = mounterutils.OssFs2Type
	op.Options = []string{"use_metrics=true"}
	assert.Contains(t, getArgs(op), "--metrics_dir="+dir)
	op.MetricsPath = ""
	assert.NotContains(t, getArgs(op), "--metrics_dir="+dir)
}

func TestOssCmdMetricsDirOverride(t *testing.T) {
	// A direct mount must not pick up the proxy's CA from the environment.
	t.Setenv("AGENT_IDENTITY_CERT_FILE", "/etc/hosts")
	op := &MountOperation{
		FsType:      mounterutils.OssFs2Type,
		Target:      "/target",
		Options:     []string{"ro", "metrics_dir=/user", "use_metrics=false", "metrics_dir", "ro"},
		MetricsPath: "/var/run/ossfs/volume",
	}
	base := []string{"mount", "/target", "--ro", "--use_metrics=false", "--ro"}
	want := append(base, "--metrics_dir="+op.MetricsPath)
	assert.Equal(t, want, getArgs(op))
	assert.Equal(t, want, getArgs(op))
	op.MetricsPath = ""
	assert.Equal(t, base, getArgs(op))
	assert.Equal(t, []string{"ro", "metrics_dir=/user", "use_metrics=false", "metrics_dir", "ro"}, op.Options)
}

var successHandler = func(context.Context, *MountOperation) error {
	return nil
}
var failureHandler = func(context.Context, *MountOperation) error {
	return errors.New("mount failed")
}

func Test_chainInterceptors(t *testing.T) {
	count := 0
	interceptor := func(ctx context.Context, op *MountOperation, handler MountHandler) error {
		count++
		return handler(ctx, op)
	}
	interceptors := []MountInterceptor{interceptor, interceptor}

	handler := chainInterceptors(interceptors, successHandler)
	err := handler(context.Background(), &MountOperation{})
	assert.NoError(t, err)
	assert.Equal(t, 2, count)

	count = 0
	handler = chainInterceptors(nil, successHandler)
	err = handler(context.Background(), &MountOperation{})
	assert.NoError(t, err)
	assert.Equal(t, 0, count)

	count = 0
	handler = chainInterceptors(interceptors, failureHandler)
	err = handler(context.Background(), &MountOperation{})
	assert.Error(t, err)
	assert.Equal(t, 2, count)
}

func TestGetChainHandler(t *testing.T) {
	count := 0
	interceptor := func(ctx context.Context, op *MountOperation, handler MountHandler) error {
		count++
		return handler(ctx, op)
	}
	interceptors := []MountInterceptor{interceptor, interceptor}

	handler := getChainHandler(interceptors, 0, successHandler)
	err := handler(context.Background(), &MountOperation{})
	assert.NoError(t, err)
	assert.Equal(t, 1, count)

	count = 0
	handler = getChainHandler(interceptors, 1, successHandler)
	err = handler(context.Background(), &MountOperation{})
	assert.NoError(t, err)
	assert.Equal(t, 0, count)

	count = 0
	handler = getChainHandler(interceptors, 0, failureHandler)
	err = handler(context.Background(), &MountOperation{})
	assert.Error(t, err)
	assert.Equal(t, 1, count)
}

func TestChainInterceptors_SkipMount(t *testing.T) {
	executionOrder := []string{}

	interceptor1 := func(ctx context.Context, op *MountOperation, handler MountHandler) error {
		executionOrder = append(executionOrder, "interceptor1")
		return handler(ctx, op)
	}

	interceptor2 := func(ctx context.Context, op *MountOperation, handler MountHandler) error {
		executionOrder = append(executionOrder, "interceptor2")
		// Skip mount by returning ErrSkipMount
		return ErrSkipMount
	}

	interceptor3 := func(ctx context.Context, op *MountOperation, handler MountHandler) error {
		executionOrder = append(executionOrder, "interceptor3")
		return handler(ctx, op)
	}

	finalHandler := func(ctx context.Context, op *MountOperation) error {
		executionOrder = append(executionOrder, "finalHandler")
		return nil
	}

	interceptors := []MountInterceptor{interceptor1, interceptor2, interceptor3}
	handler := chainInterceptors(interceptors, finalHandler)

	err := handler(context.Background(), &MountOperation{})

	// Should return nil (success) when ErrSkipMount is returned
	assert.NoError(t, err)
	// Should execute interceptor1 and interceptor2, but not interceptor3 or finalHandler
	assert.Equal(t, []string{"interceptor1", "interceptor2"}, executionOrder)
}

func TestChainInterceptors_SkipMountInMiddle(t *testing.T) {
	executionOrder := []string{}

	interceptor1 := func(ctx context.Context, op *MountOperation, handler MountHandler) error {
		executionOrder = append(executionOrder, "interceptor1")
		return handler(ctx, op)
	}

	interceptor2 := func(ctx context.Context, op *MountOperation, handler MountHandler) error {
		executionOrder = append(executionOrder, "interceptor2")
		// Skip mount by returning ErrSkipMount without calling handler
		return ErrSkipMount
	}

	finalHandler := func(ctx context.Context, op *MountOperation) error {
		executionOrder = append(executionOrder, "finalHandler")
		return nil
	}

	interceptors := []MountInterceptor{interceptor1, interceptor2}
	handler := chainInterceptors(interceptors, finalHandler)

	err := handler(context.Background(), &MountOperation{})

	// Should return nil (success) when ErrSkipMount is returned
	assert.NoError(t, err)
	// Should execute interceptor1 and interceptor2, but not finalHandler
	assert.Equal(t, []string{"interceptor1", "interceptor2"}, executionOrder)
}

// TestChainInterceptors_SkipMountInFirstInterceptor tests the scenario where
// the first interceptor directly returns ErrSkipMount without calling handler.
// In this case, chainInterceptors needs to handle ErrSkipMount because
// getChainHandler is never called.
func TestChainInterceptors_SkipMountInFirstInterceptor(t *testing.T) {
	executionOrder := []string{}

	interceptor1 := func(ctx context.Context, op *MountOperation, handler MountHandler) error {
		executionOrder = append(executionOrder, "interceptor1")
		// Directly return ErrSkipMount without calling handler
		return ErrSkipMount
	}

	interceptor2 := func(ctx context.Context, op *MountOperation, handler MountHandler) error {
		executionOrder = append(executionOrder, "interceptor2")
		return handler(ctx, op)
	}

	finalHandler := func(ctx context.Context, op *MountOperation) error {
		executionOrder = append(executionOrder, "finalHandler")
		return nil
	}

	interceptors := []MountInterceptor{interceptor1, interceptor2}
	handler := chainInterceptors(interceptors, finalHandler)

	err := handler(context.Background(), &MountOperation{})

	// Should return nil (success) when ErrSkipMount is returned
	assert.NoError(t, err)
	// Should only execute interceptor1, not interceptor2 or finalHandler
	// This proves that chainInterceptors handles ErrSkipMount from the first interceptor
	assert.Equal(t, []string{"interceptor1"}, executionOrder)
}

// TestNewForMounter_ExecutionOrder tests that interceptors are executed in the order they are provided.
// This test verifies that when NewForMounter(m, interceptor1, interceptor2) is called,
// the execution order is: interceptor1 -> interceptor2 -> m.ExtendedMount
func TestNewForMounter_ExecutionOrder(t *testing.T) {
	executionOrder := []string{}

	interceptor1 := func(ctx context.Context, op *MountOperation, handler MountHandler) error {
		executionOrder = append(executionOrder, "interceptor1")
		return handler(ctx, op)
	}

	interceptor2 := func(ctx context.Context, op *MountOperation, handler MountHandler) error {
		executionOrder = append(executionOrder, "interceptor2")
		return handler(ctx, op)
	}

	finalHandler := func(ctx context.Context, op *MountOperation) error {
		executionOrder = append(executionOrder, "m.ExtendedMount")
		return nil
	}

	// Test chainInterceptors directly, which is what NewForMounter uses internally
	interceptors := []MountInterceptor{interceptor1, interceptor2}
	handler := chainInterceptors(interceptors, finalHandler)
	err := handler(context.Background(), &MountOperation{})

	assert.NoError(t, err)
	// Verify execution order: interceptor1 -> interceptor2 -> m.ExtendedMount
	assert.Equal(t, []string{"interceptor1", "interceptor2", "m.ExtendedMount"}, executionOrder)
}
