//go:build !windows

package nas

import (
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Check successful parsing against invariants independently of error wording.
// Seed cases run in the regular suite; fuzzing exercises rounding edges.
func FuzzComputeAgenticSpaceSizeLimit(f *testing.F) {
	f.Add(int64(10*GiB), int64(0))
	f.Add(int64(10*GiB+1), int64(0))
	f.Add(int64(0), int64(20*GiB))
	f.Add(int64(-1), int64(0))
	f.Add(int64(maxAgenticSpaceSizeLimit), int64(0))
	f.Fuzz(func(t *testing.T, required, limit int64) {
		got, err := computeAgenticSpaceSizeLimit(&csi.CapacityRange{RequiredBytes: required, LimitBytes: limit})
		if err != nil {
			return
		}
		require.Positive(t, got)
		assert.Zero(t, got%GiB)
		assert.LessOrEqual(t, got, maxAgenticSpaceSizeLimit)
		assert.GreaterOrEqual(t, got, required)
		if limit > 0 {
			assert.LessOrEqual(t, got, limit)
		}
	})
}
