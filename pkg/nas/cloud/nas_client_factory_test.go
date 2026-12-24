package cloud

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

func TestNasClientFactoryDefaults(t *testing.T) {
	t.Parallel()
	fac := NewNasClientFactory()
	require.NotNil(t, fac.limiter)
	assert.Equal(t, rate.Limit(defaultQps), fac.limiter.Limit(), "the aggregate cap keeps NAS_LIMIT_PERSECOND's meaning")
	p, ok := fac.actions["ListAccessPoints"]
	require.True(t, ok, "every known action gets its own pacing")
	assert.Equal(t, rate.Limit(defaultActionQps), p.limiter.Limit())
	assert.NotNil(t, p.throttler)
	assert.Equal(t, rate.Limit(20), fac.actions["CreateDir"].limiter.Limit(), "CreateDir has its own published quota")
	assert.Equal(t, rate.Limit(100), fac.actions["DescribeFileSystems"].limiter.Limit())
}

func TestNasClientFactoryGlobalEnv(t *testing.T) {
	t.Setenv("NAS_LIMIT_PERSECOND", "3")
	fac := NewNasClientFactory()
	assert.Equal(t, rate.Limit(3), fac.limiter.Limit(), "NAS_LIMIT_PERSECOND still caps the aggregate only")
	assert.Equal(t, rate.Limit(defaultActionQps), fac.actions["CreateAccessPoint"].limiter.Limit())
}

func TestNasClientFactoryActionEnv(t *testing.T) {
	t.Setenv("NAS_ACTION_LIMIT_PERSECOND", "7")
	fac := NewNasClientFactory()
	assert.Equal(t, rate.Limit(7), fac.actions["CreateAccessPoint"].limiter.Limit())
	assert.Equal(t, rate.Limit(20), fac.actions["CreateDir"].limiter.Limit(), "a published quota is kept")
}

func TestNasClientFactoryInvalidEnv(t *testing.T) {
	t.Setenv("NAS_LIMIT_PERSECOND", "3i")
	fac := NewNasClientFactory()
	assert.Equal(t, rate.Limit(defaultQps), fac.limiter.Limit())
}

func TestNasClientFactoryV1(t *testing.T) {
	t.Setenv("ACCESS_KEY_ID", "ID")
	t.Setenv("ACCESS_KEY_SECRET", "SECRET")
	actual, _ := NewNasClientFactory().V1("cn-hangzhou")
	assert.NotNil(t, actual)
}

func TestNasClientFactoryV2(t *testing.T) {
	t.Parallel()
	actual, _ := NewNasClientFactory().V2("cn-hangzhou")
	assert.NotNil(t, actual)
}

// The pacing is not specific to agentic volumes: subpath, accesspoint and
// sharepath controllers call these actions through the same V2 client.
func TestNasClientFactoryCoversNonAgenticActions(t *testing.T) {
	t.Parallel()
	fac := NewNasClientFactory()
	for _, action := range []string{
		"CreateDir", "SetDirQuota", "CancelDirQuota", "GetRecycleBinAttribute", // subpath
		"CreateAccessPoint", "DeleteAccessPoint", "DescribeAccessPoint", // accesspoint
		"DescribeFileSystems", // sharepath
	} {
		_, ok := fac.actions[action]
		assert.True(t, ok, "%s must have its own pacing", action)
	}
}

// Every client built by one factory shares the aggregate bucket and the
// per-action pacing, so NAS_LIMIT_PERSECOND still caps the process as a whole
// and throttling seen by one client holds back the others.
func TestNasClientFactoryClientsSharePacing(t *testing.T) {
	t.Setenv("NAS_LIMIT_PERSECOND", "6")
	fac := NewNasClientFactory()
	a, err := fac.V2("cn-hangzhou")
	require.NoError(t, err)
	b, err := fac.V2("cn-shanghai")
	require.NoError(t, err)
	ca, cb := a.(*NasClientV2), b.(*NasClientV2)
	assert.Same(t, fac.limiter, ca.limiter)
	assert.Same(t, ca.limiter, cb.limiter)
	assert.Same(t, ca.actions["CreateDir"], cb.actions["CreateDir"])
	assert.Equal(t, rate.Limit(6), ca.limiter.Limit())
}
