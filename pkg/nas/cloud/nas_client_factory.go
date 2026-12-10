package cloud

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cloud/throttle"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cloud/wrap"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/nas/interfaces"
	"golang.org/x/time/rate"
	"k8s.io/klog/v2"
)

const (
	// defaultQps is the aggregate ceiling of every OpenAPI call the process
	// makes. NAS meters per (region, action, account), so the per-action
	// buckets are what match the quota; this cap only keeps one process from
	// fanning out across every action at once. NAS_LIMIT_PERSECOND keeps this
	// meaning.
	defaultQps = 200
	// defaultActionQps paces an action without a published quota of its own.
	// 40 is the measured operating point on the reference account: 300
	// concurrent agentic volumes ran at 40 QPS per action without a single
	// Throttling response. The published floor (120 requests/60s, 2 QPS) is far
	// below what accounts are granted and would serialize batch provisioning.
	defaultActionQps = 40

	// The throttler delays match the BMCPFS VSC throttlers.
	throttleInitDelay = time.Second
	throttleMaxDelay  = 10 * time.Second
)

// actionQps holds the actions whose published quota differs from the default.
// https://www.alibabacloud.com/help/en/nas/developer-reference/api-nas-2017-06-26-quota
var actionQps = map[string]float64{
	"CreateDir":           20,  // 1200/60s
	"DescribeFileSystems": 100, // 100/s
}

// pacedActions lists every NAS OpenAPI action the driver calls, so each gets
// its own bucket and throttler instead of competing with unrelated actions.
var pacedActions = []string{
	"CreateDir",
	"SetDirQuota",
	"CancelDirQuota",
	"GetRecycleBinAttribute",
	"CreateAccessPoint",
	"DeleteAccessPoint",
	"DescribeAccessPoint",
	"ListAccessPoints",
	"DescribeAgenticSpaces",
	"DescribeFileSystems",
	"CreateAgenticSpace",
	"GetAgenticSpace",
	"DeleteAgenticSpace",
	"SetAgenticSpaceQuota",
}

// actionPacing paces one OpenAPI action and owns its retries.
type actionPacing struct {
	// limiter spaces the attempts of this action, retries included.
	limiter *rate.Limiter
	// throttler holds every call of this action while the service reports
	// throttling, and is the only place such a call is retried.
	throttler *throttle.Throttler
}

func newActionPacing(qps float64) *actionPacing {
	return &actionPacing{
		limiter:   rate.NewLimiter(rate.Limit(qps), burstFor(qps)),
		throttler: throttle.NewThrottler(throttleInitDelay, throttleMaxDelay, classifyNAS),
	}
}

// classifyNAS is throttle.V2Classifier, except that a Throttling code on a
// 5xx response is not retried. Only a 4xx shows the request was rejected; a
// 5xx leaves its outcome unknown, and CreateAccessPoint has no ClientToken to
// make a replay safe. Such an error is returned as is and leaves the throttle
// state alone.
func classifyNAS(err error) (throttle.Class, string) {
	class, requestID := throttle.V2Classifier(err)
	if class != throttle.ClassThrottling {
		return class, requestID
	}
	if sdkErr, ok := errors.AsType[*tea.SDKError](err); ok && tea.IntValue(sdkErr.StatusCode) >= 500 {
		return throttle.ClassUnknown, requestID
	}
	return class, requestID
}

// burstFor keeps a burst within one second of quota: a larger burst would put
// more calls on the wire in that second than the service accepts, even when
// the sustained rate is within quota.
func burstFor(qps float64) int {
	if qps < 1 {
		return 1
	}
	if qps > 10 {
		return 10
	}
	return int(qps)
}

type NasClientFactory struct {
	// limiter is the aggregate bucket every call passes through.
	limiter *rate.Limiter
	// actions is shared by every client the factory builds, so throttling
	// observed by one client holds back the same action in the others.
	actions map[string]*actionPacing
}

// NewNasClientFactory reads:
//
//	NAS_LIMIT_PERSECOND          aggregate ceiling (default 200)
//	NAS_ACTION_LIMIT_PERSECOND   rate of an action without a published quota
//	                             (default 40)
func NewNasClientFactory() *NasClientFactory {
	globalQPS := envPositiveInt("NAS_LIMIT_PERSECOND", defaultQps)
	actionRate := envPositiveInt("NAS_ACTION_LIMIT_PERSECOND", defaultActionQps)
	klog.InfoS("NAS OpenAPI rate limits", "aggregateQps", globalQPS, "actionQps", actionRate)

	actions := make(map[string]*actionPacing, len(pacedActions))
	for _, action := range pacedActions {
		qps := float64(actionRate)
		if published, ok := actionQps[action]; ok {
			qps = published
		}
		actions[action] = newActionPacing(qps)
	}
	return &NasClientFactory{
		limiter: rate.NewLimiter(rate.Limit(globalQPS), burstFor(float64(globalQPS))),
		actions: actions,
	}
}

func envPositiveInt(name string, fallback int) int {
	value, ok := os.LookupEnv(name)
	if !ok {
		return fallback
	}
	v, err := strconv.Atoi(value)
	if err != nil || v <= 0 {
		klog.ErrorS(nil, "invalid value, keeping the default", "env", name, "value", value, "default", fallback)
		return fallback
	}
	return v
}

// V2 gets a NAS OpenAPI client sourced from github.com/alibabacloud-go/nas-20170626.
// As github.com/aliyun/alibaba-cloud-sdk-go/services/nas won't be updated with new NAS APIs (e.g., access points),
// we will fully migrate to github.com/alibabacloud-go/nas-20170626 in the future.
func (fac *NasClientFactory) V2(region string) (interfaces.NasClientV2Interface, error) {
	client, err := NewNasClientV2(region)
	if err != nil {
		return nil, err
	}
	return &NasClientV2{
		region:  region,
		limiter: fac.limiter,
		actions: fac.actions,
		client:  wrap.NAS(client),
	}, nil
}

// Deprecated: NAS openapi client provided by github.com/aliyun/alibaba-cloud-sdk-go/services/nas.
func (fac *NasClientFactory) V1(region string) (interfaces.NasV1Interface, error) {
	return newNasClientV1(region)
}
