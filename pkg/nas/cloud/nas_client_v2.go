package cloud

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	sdk "github.com/alibabacloud-go/nas-20170626/v4/client"
	"github.com/alibabacloud-go/tea/dara"
	"github.com/alibabacloud-go/tea/tea"
	alicred_old "github.com/aliyun/credentials-go/credentials"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cloud"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/credentials"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/nas/interfaces"
	utilshttp "github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils/http"
	"golang.org/x/time/rate"
	"k8s.io/klog/v2"
)

const (
	// connTimeout is the SDK ConnectTimeout, in milliseconds per the darabonba convention. The
	// runtime uses it as the deadline of the whole HTTP call rather than only the dial, so this
	// bounds the HTTP exchange at 10s, not credential resolution before it.
	// ReadTimeout is deliberately left unset: it is added to that deadline,
	// and leaving it at 0 keeps the 10s HTTP bound authoritative.
	connTimeout = 10000
)

func NewNasClientV2(region string) (*sdk.Client, error) {
	headers := utilshttp.MustParseHeaderEnv("NAS_HEADERS")
	var headersV2 map[string]*string
	if headers != nil {
		headersV2 = utilshttp.MustToV2SDKHeaders(headers)
	}
	config := new(openapi.Config).
		SetUserAgent(KubernetesAlicloudIdentity).
		SetRegionId(region).
		SetConnectTimeout(connTimeout).
		SetGlobalParameters(&openapi.GlobalParameters{
			Queries: map[string]*string{
				"RegionId": &region,
			},
			Headers: headersV2,
		})
	// set credential
	provider, err := credentials.NewProvider()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch credential: %w", err)
	}
	config = config.SetCredential(alicred_old.FromCredentialsProvider(provider.GetProviderName(), provider))
	// set endpoint
	ep := os.Getenv("NAS_ENDPOINT")
	if ep == "" {
		ep = GetEndpointForRegion(region)
	}
	config = config.SetEndpoint(ep)
	// set protocol
	scheme := "HTTPS"
	if e := os.Getenv("ALICLOUD_CLIENT_SCHEME"); e != "" {
		scheme = e
	}
	config = config.SetProtocol(scheme)
	// init client
	return sdk.NewClient(config)
}

type NasClientV2 struct {
	region string
	// limiter is the aggregate bucket every call passes through.
	limiter *rate.Limiter
	// actions paces each OpenAPI action on its own. The NAS quota is enforced
	// per (region, API, account), so sharing a single bucket across different
	// actions serializes quotas the service keeps separate.
	actions map[string]*actionPacing
	client  cloud.NasInterface
}

// Reported here rather than at the factory's return statement when the two drift apart.
var _ interfaces.NasClientV2Interface = (*NasClientV2)(nil)

var (
	// longThrottleLatency defines threshold for logging requests. All requests being
	// throttled (via the provided rateLimiter) for more than longThrottleLatency will
	// be logged.
	longThrottleLatency = 250 * time.Millisecond
)

// ErrRateLimiterWait means the request never passed the rate limiter and was not sent.
var ErrRateLimiterWait = errors.New("error while waiting for rate limiter")

func waitLimiter(ctx context.Context, logger klog.Logger, l *rate.Limiter, action, scope string) error {
	t0 := time.Now()
	if err := l.Wait(ctx); err != nil {
		return fmt.Errorf("%w: %w", ErrRateLimiterWait, err)
	}
	if t := time.Since(t0); t > longThrottleLatency {
		logger.V(3).Info("throttled NAS request", "action", action, "scope", scope, "elapsed", t)
	}
	return nil
}

// doCall sends one OpenAPI call. Every attempt passes the aggregate bucket
// and then the action's own bucket, so a retry spends the same budget as the
// first attempt.
//
// The action's throttler is the only owner of retries: on a Throttling
// response it holds this and every later call of the action, probes until
// the service accepts one, and then releases them. A throttled call is
// therefore retried until it succeeds, fails with any other error, or its
// context ends; the context carries the CSI deadline, which is the retry
// budget. Other errors, including timeouts and 5xx whose outcome is unknown,
// are returned without a retry.
func doCall[T any](ctx context.Context, c *NasClientV2, action string, call func() (T, error)) (T, error) {
	var resp T
	logger := klog.FromContext(ctx)
	pacing := c.actions[action]
	attempt := func() error {
		if err := waitLimiter(ctx, logger, c.limiter, action, "aggregate"); err != nil {
			return err
		}
		if pacing != nil {
			if err := waitLimiter(ctx, logger, pacing.limiter, action, "action"); err != nil {
				return err
			}
		}
		var err error
		resp, err = call()
		return err
	}
	if pacing == nil {
		return resp, attempt()
	}
	// The throttler returns a bare ctx.Err() for a context that is already
	// done; report it as never sent, like the limiters do.
	if err := ctx.Err(); err != nil {
		return resp, fmt.Errorf("%w: %w", ErrRateLimiterWait, err)
	}
	return resp, pacing.throttler.Throttle(ctx, attempt)
}

func doCallErr(ctx context.Context, c *NasClientV2, action string, call func() error) error {
	_, err := doCall(ctx, c, action, func() (struct{}, error) {
		return struct{}{}, call()
	})
	return err
}

func (c *NasClientV2) CreateDir(ctx context.Context, req *sdk.CreateDirRequest) error {
	return doCallErr(ctx, c, "CreateDir", func() error {
		_, err := c.client.CreateDirWithContext(ctx, req, &dara.RuntimeOptions{})
		return err
	})
}

var ErrNotSuccess = errors.New("response indicates a failure")

func (c *NasClientV2) SetDirQuota(ctx context.Context, req *sdk.SetDirQuotaRequest) error {
	return doCallErr(ctx, c, "SetDirQuota", func() error {
		resp, err := c.client.SetDirQuotaWithContext(ctx, req, &dara.RuntimeOptions{})
		if err == nil && resp.Body != nil && !tea.BoolValue(resp.Body.Success) {
			err = ErrNotSuccess
		}
		return err
	})
}

func (c *NasClientV2) CancelDirQuota(ctx context.Context, req *sdk.CancelDirQuotaRequest) error {
	return doCallErr(ctx, c, "CancelDirQuota", func() error {
		resp, err := c.client.CancelDirQuotaWithContext(ctx, req, &dara.RuntimeOptions{})
		if err == nil {
			if resp.Body != nil && !tea.BoolValue(resp.Body.Success) {
				err = ErrNotSuccess
			}
		} else if cloud.ErrorCodeV2(err) == "InvalidParameter.QuotaNotExistOnPath" {
			// ignore err if quota not exists
			err = nil
		}
		return err
	})
}

func (c *NasClientV2) GetRecycleBinAttribute(ctx context.Context, filesystemId string) (*sdk.GetRecycleBinAttributeResponse, error) {
	req := &sdk.GetRecycleBinAttributeRequest{FileSystemId: &filesystemId}
	return doCall(ctx, c, "GetRecycleBinAttribute", func() (*sdk.GetRecycleBinAttributeResponse, error) {
		return c.client.GetRecycleBinAttributeWithContext(ctx, req, &dara.RuntimeOptions{})
	})
}

func (c *NasClientV2) CreateAccesspoint(ctx context.Context, req *sdk.CreateAccessPointRequest) (*sdk.CreateAccessPointResponse, error) {
	return doCall(ctx, c, "CreateAccessPoint", func() (*sdk.CreateAccessPointResponse, error) {
		return c.client.CreateAccessPointWithContext(ctx, req, &dara.RuntimeOptions{})
	})
}

func (c *NasClientV2) DeleteAccesspoint(ctx context.Context, filesystemId, accessPointId string) error {
	req := &sdk.DeleteAccessPointRequest{
		AccessPointId: &accessPointId,
		FileSystemId:  &filesystemId,
	}
	return doCallErr(ctx, c, "DeleteAccessPoint", func() error {
		_, err := c.client.DeleteAccessPointWithContext(ctx, req, &dara.RuntimeOptions{})
		return err
	})
}

func (c *NasClientV2) DescribeAccesspoint(ctx context.Context, filesystemId, accessPointId string) (*sdk.DescribeAccessPointResponse, error) {
	req := &sdk.DescribeAccessPointRequest{
		AccessPointId: &accessPointId,
		FileSystemId:  &filesystemId,
	}
	return doCall(ctx, c, "DescribeAccessPoint", func() (*sdk.DescribeAccessPointResponse, error) {
		return c.client.DescribeAccessPointWithContext(ctx, req, &dara.RuntimeOptions{})
	})
}

func (c *NasClientV2) ListAccesspoints(ctx context.Context, req *sdk.ListAccessPointsRequest) (*sdk.ListAccessPointsResponse, error) {
	return doCall(ctx, c, "ListAccessPoints", func() (*sdk.ListAccessPointsResponse, error) {
		return c.client.ListAccessPointsWithContext(ctx, req, &dara.RuntimeOptions{})
	})
}

func (c *NasClientV2) DescribeFileSystems(ctx context.Context, filesystemID string) (*sdk.DescribeFileSystemsResponse, error) {
	req := &sdk.DescribeFileSystemsRequest{FileSystemId: &filesystemID}
	return doCall(ctx, c, "DescribeFileSystems", func() (*sdk.DescribeFileSystemsResponse, error) {
		return c.client.DescribeFileSystemsWithContext(ctx, req, &dara.RuntimeOptions{})
	})
}

func (c *NasClientV2) CreateAgenticSpace(ctx context.Context, req *sdk.CreateAgenticSpaceRequest) (*sdk.CreateAgenticSpaceResponse, error) {
	return doCall(ctx, c, "CreateAgenticSpace", func() (*sdk.CreateAgenticSpaceResponse, error) {
		return c.client.CreateAgenticSpaceWithContext(ctx, req, &dara.RuntimeOptions{})
	})
}

func (c *NasClientV2) GetAgenticSpace(ctx context.Context, req *sdk.GetAgenticSpaceRequest) (*sdk.GetAgenticSpaceResponse, error) {
	return doCall(ctx, c, "GetAgenticSpace", func() (*sdk.GetAgenticSpaceResponse, error) {
		return c.client.GetAgenticSpaceWithContext(ctx, req, &dara.RuntimeOptions{})
	})
}

func (c *NasClientV2) DescribeAgenticSpaces(ctx context.Context, req *sdk.DescribeAgenticSpacesRequest) (*sdk.DescribeAgenticSpacesResponse, error) {
	return doCall(ctx, c, "DescribeAgenticSpaces", func() (*sdk.DescribeAgenticSpacesResponse, error) {
		return c.client.DescribeAgenticSpacesWithContext(ctx, req, &dara.RuntimeOptions{})
	})
}

func (c *NasClientV2) DeleteAgenticSpace(ctx context.Context, req *sdk.DeleteAgenticSpaceRequest) (*sdk.DeleteAgenticSpaceResponse, error) {
	return doCall(ctx, c, "DeleteAgenticSpace", func() (*sdk.DeleteAgenticSpaceResponse, error) {
		return c.client.DeleteAgenticSpaceWithContext(ctx, req, &dara.RuntimeOptions{})
	})
}

func (c *NasClientV2) SetAgenticSpaceQuota(ctx context.Context, req *sdk.SetAgenticSpaceQuotaRequest) (*sdk.SetAgenticSpaceQuotaResponse, error) {
	return doCall(ctx, c, "SetAgenticSpaceQuota", func() (*sdk.SetAgenticSpaceQuotaResponse, error) {
		return c.client.SetAgenticSpaceQuotaWithContext(ctx, req, &dara.RuntimeOptions{})
	})
}
