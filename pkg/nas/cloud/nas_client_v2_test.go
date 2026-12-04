package cloud

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	nas "github.com/alibabacloud-go/nas-20170626/v4/client"
	"github.com/alibabacloud-go/tea/dara"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/golang/mock/gomock"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cloud"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cloud/throttle"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cloud/wrap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

const nasV2Region = "cn-hangzhou"

func TestNewNasClientV2(t *testing.T) {
	actual, err := NewNasClientV2(nasV2Region)
	require.NoError(t, err)
	require.NotNil(t, actual)

	// This bounds the HTTP exchange, not credential resolution or the whole RPC.
	assert.Equal(t, 10*time.Second, time.Duration(tea.IntValue(actual.ConnectTimeout))*time.Millisecond)
	assert.Zero(t, tea.IntValue(actual.ReadTimeout))
	assert.Nil(t, actual.RetryOptions)
}

func TestCreateDirSuccess(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().CreateDirWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.CreateDirResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(201),
				Body:       &nas.CreateDirResponseBody{RequestId: new("")},
			}, nil)
	})
	err := client.CreateDir(t.Context(), &nas.CreateDirRequest{})
	assert.NoError(t, err)
}

func newNasClientV2ForTest(t *testing.T, mockExpects func(*cloud.MockNasInterface)) *NasClientV2 {
	ctrl := gomock.NewController(t)
	mockNas := cloud.NewMockNasInterface(ctrl)
	mockExpects(mockNas)
	return &NasClientV2{
		region:  nasV2Region,
		limiter: rate.NewLimiter(2, 10),
		client:  mockNas,
	}
}

func TestCreateDirError(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().CreateDirWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.CreateDirResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(403),
				Body:       &nas.CreateDirResponseBody{RequestId: new("")},
			}, &tea.SDKError{
				Code:       new("InvalidProtocolType.NotSupported"),
				StatusCode: new(403),
				Message:    new("The specified protocol type does not supported."),
			})
	})
	err := client.CreateDir(t.Context(), &nas.CreateDirRequest{})
	assert.Error(t, err)
}

func TestSetDirQuotaSuccess(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().SetDirQuotaWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.SetDirQuotaResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(201),
				Body: &nas.SetDirQuotaResponseBody{
					RequestId: new(""),
					Success:   new(true),
				}}, nil)
	})
	err := client.SetDirQuota(t.Context(), &nas.SetDirQuotaRequest{})
	assert.NoError(t, err)
}

func TestSetDirQuotaFailure(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().SetDirQuotaWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.SetDirQuotaResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(404),
				Body: &nas.SetDirQuotaResponseBody{
					RequestId: new(""),
					Success:   new(false),
				}}, nil)
	})
	err := client.SetDirQuota(t.Context(), &nas.SetDirQuotaRequest{})
	assert.Error(t, err)
}

func TestSetDirQuotaError(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().SetDirQuotaWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.SetDirQuotaResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(404),
				Body: &nas.SetDirQuotaResponseBody{
					RequestId: new(""),
					Success:   new(false),
				},
			}, &tea.SDKError{
				Code:       new("InvalidParameter.DirPathNotExist"),
				StatusCode: new(404),
				Message:    new("The Dir Path does not exist"),
			})
	})
	err := client.SetDirQuota(t.Context(), &nas.SetDirQuotaRequest{})
	assert.Error(t, err)
}

func TestCancelDirQuotaSuccess(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().CancelDirQuotaWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.CancelDirQuotaResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(201),
				Body: &nas.CancelDirQuotaResponseBody{
					RequestId: new(""),
					Success:   new(true),
				},
			}, nil)
	})
	err := client.CancelDirQuota(t.Context(), &nas.CancelDirQuotaRequest{})
	assert.NoError(t, err)
}

func TestCancelDirQuotaFailure(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().CancelDirQuotaWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.CancelDirQuotaResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(201),
				Body: &nas.CancelDirQuotaResponseBody{
					RequestId: new(""),
					Success:   new(false),
				},
			}, nil)
	})
	err := client.CancelDirQuota(t.Context(), &nas.CancelDirQuotaRequest{})
	assert.Error(t, err)
}

func TestCancelDirQuotaError(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().CancelDirQuotaWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.CancelDirQuotaResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(404),
				Body: &nas.CancelDirQuotaResponseBody{
					RequestId: new(""),
					Success:   new(false),
				},
			}, &tea.SDKError{
				Code:       new("InvalidParameter.DirPathNotExist"),
				StatusCode: new(404),
				Message:    new("The Dir Path does not exist"),
			})
	})
	err := client.CancelDirQuota(t.Context(), &nas.CancelDirQuotaRequest{})
	assert.Error(t, err)
}

func TestCancelDirQuotaIgnoreQuotaNotExistsError(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().CancelDirQuotaWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.CancelDirQuotaResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(404),
				Body: &nas.CancelDirQuotaResponseBody{
					RequestId: new(""),
					Success:   new(false),
				},
			}, &tea.SDKError{
				Code:       new("InvalidParameter.QuotaNotExistOnPath"),
				StatusCode: new(404),
				Message:    new("The specified path does not have quota."),
			})
	})
	err := client.CancelDirQuota(t.Context(), &nas.CancelDirQuotaRequest{})
	assert.NoError(t, err)
}

func TestGetRecycleBinAttributeSuccess(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().GetRecycleBinAttributeWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.GetRecycleBinAttributeResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(201),
				Body:       &nas.GetRecycleBinAttributeResponseBody{RequestId: new("")},
			}, nil)
	})
	_, err := client.GetRecycleBinAttribute(t.Context(), "")
	assert.NoError(t, err)
}

func TestGetRecycleBinAttributeError(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().GetRecycleBinAttributeWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.GetRecycleBinAttributeResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(400),
				Body:       &nas.GetRecycleBinAttributeResponseBody{RequestId: new("")},
			}, &tea.SDKError{
				Code:       new("MissingFileSystemId"),
				StatusCode: new(400),
				Message:    new("FileSystemId is mandatory for this action.\t"),
			})
	})
	_, err := client.GetRecycleBinAttribute(t.Context(), "")
	assert.Error(t, err)
}

func TestCreateAccessPointSuccess(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().CreateAccessPointWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.CreateAccessPointResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(201),
				Body:       &nas.CreateAccessPointResponseBody{RequestId: new("")},
			}, nil)
	})
	_, err := client.CreateAccesspoint(t.Context(), &nas.CreateAccessPointRequest{})
	assert.NoError(t, err)
}

func TestCreateAccessPointError(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().CreateAccessPointWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.CreateAccessPointResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(403),
				Body:       &nas.CreateAccessPointResponseBody{RequestId: new("")},
			}, &tea.SDKError{
				Code:       new("OperationDenied.AccessPointCountsExceeded\n"),
				StatusCode: new(403),
				Message:    new("The maximum number of access point has reached its limits.\t"),
			})
	})
	_, err := client.CreateAccesspoint(t.Context(), &nas.CreateAccessPointRequest{})
	assert.Error(t, err)
}

func TestDeleteAccessPointSuccess(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().DeleteAccessPointWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.DeleteAccessPointResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(201),
				Body:       &nas.DeleteAccessPointResponseBody{RequestId: new("")},
			}, nil)
	})
	err := client.DeleteAccesspoint(t.Context(), "", "")
	assert.NoError(t, err)
}

func TestDeleteAccessPointError(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().DeleteAccessPointWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.DeleteAccessPointResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(404),
				Body:       &nas.DeleteAccessPointResponseBody{RequestId: new("")},
			}, &tea.SDKError{
				Code:       new("InvalidFileSystem.NotFound"),
				StatusCode: new(404),
				Message:    new("The specified file system does not exist."),
			})
	})
	err := client.DeleteAccesspoint(t.Context(), "", "")
	assert.Error(t, err)
}

func TestDescribeAccessPointSuccess(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().DescribeAccessPointWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.DescribeAccessPointResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(201),
				Body:       &nas.DescribeAccessPointResponseBody{RequestId: new("")},
			}, nil)
	})
	_, err := client.DescribeAccesspoint(t.Context(), "", "")
	assert.NoError(t, err)
}

func TestDescribeAccessPointError(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().DescribeAccessPointWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.DescribeAccessPointResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(404),
				Body:       &nas.DescribeAccessPointResponseBody{RequestId: new("")},
			}, &tea.SDKError{
				Code:       new("InvalidAccessPointId.NotFound"),
				StatusCode: new(404),
				Message:    new("The access point id does not exist."),
			})
	})
	_, err := client.DescribeAccesspoint(t.Context(), "", "")
	assert.Error(t, err)
}

func TestListAccessPointsSuccess(t *testing.T) {
	t.Parallel()
	var gotReq *nas.ListAccessPointsRequest
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().ListAccessPointsWithContext(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
			func(_ context.Context, request *nas.ListAccessPointsRequest, _ *dara.RuntimeOptions) (*nas.ListAccessPointsResponse, error) {
				gotReq = request
				return &nas.ListAccessPointsResponse{
					Headers:    make(map[string]*string),
					StatusCode: tea.Int32(200),
					Body: &nas.ListAccessPointsResponseBody{
						RequestId: new(""),
						AccessPoints: []*nas.ListAccessPointsResponseBodyAccessPoints{{
							AccessPointId:  new("ap-test"),
							AgenticSpaceId: new("as-test"),
							DomainName:     new("ap-test.cn-hangzhou.nas.aliyuncs.com"),
							Status:         new("Active"),
						}},
					},
				}, nil
			})
	})
	req := &nas.ListAccessPointsRequest{
		FileSystemId: new("0025g9v3dzw1ozfl3w0"),
		Filters: []*nas.ListAccessPointsRequestFilters{{
			Name:  new("AgenticSpaceId"),
			Value: new("as-test"),
		}},
		MaxResults: tea.Int32(100),
	}
	resp, err := client.ListAccesspoints(t.Context(), req)
	assert.NoError(t, err)
	// The server-side AgenticSpaceId filter is what makes a hit authoritative, so the
	// request must reach the SDK untouched.
	assert.Equal(t, req, gotReq)
	assert.Len(t, resp.Body.AccessPoints, 1)
	assert.Equal(t, "as-test", tea.StringValue(resp.Body.AccessPoints[0].AgenticSpaceId))
}

func TestListAccessPointsError(t *testing.T) {
	t.Parallel()
	client := newNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().ListAccessPointsWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.ListAccessPointsResponse{
				Headers:    make(map[string]*string),
				StatusCode: tea.Int32(404),
				Body:       &nas.ListAccessPointsResponseBody{RequestId: new("")},
			}, &tea.SDKError{
				Code:       new("InvalidAccessPoint.NotFound"),
				StatusCode: new(404),
				Message:    new("The specified access point does not exist."),
			})
	})
	_, err := client.ListAccesspoints(t.Context(), &nas.ListAccessPointsRequest{})
	assert.Error(t, err)
}

// newPacedNasClientV2ForTest wires pacing like the factory does, with throttler
// delays short enough for a unit test. The SDK is wrapped as in production, so
// the classifier sees the same error chain wrap.NAS returns there.
func newPacedNasClientV2ForTest(t *testing.T, mockExpects func(*cloud.MockNasInterface)) *NasClientV2 {
	client := newNasClientV2ForTest(t, mockExpects)
	client.client = wrap.NAS(client.client)
	client.limiter = rate.NewLimiter(rate.Inf, 1)
	pacing := func() *actionPacing {
		return &actionPacing{
			limiter:   rate.NewLimiter(rate.Inf, 1),
			throttler: throttle.NewThrottler(time.Millisecond, 4*time.Millisecond, throttle.V2Classifier),
		}
	}
	client.actions = map[string]*actionPacing{
		"CreateDir":           pacing(),
		"DescribeAccessPoint": pacing(),
	}
	return client
}

func throttlingError() error {
	// HTTP 400/403 + Code Throttling.*: the request was rejected, so a retry
	// cannot duplicate it.
	return &tea.SDKError{
		Code:       new("Throttling.Api"),
		StatusCode: new(403),
		Message:    new("Request was denied due to api flow control."),
	}
}

func TestCreateDirRetriesThrottling(t *testing.T) {
	t.Parallel()
	calls := 0
	client := newPacedNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().CreateDirWithContext(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
			func(context.Context, *nas.CreateDirRequest, *dara.RuntimeOptions) (*nas.CreateDirResponse, error) {
				calls++
				if calls <= 2 {
					return nil, throttlingError()
				}
				return &nas.CreateDirResponse{
					Headers:    make(map[string]*string),
					StatusCode: tea.Int32(201),
					Body:       &nas.CreateDirResponseBody{RequestId: new("")},
				}, nil
			}).Times(3)
	})
	err := client.CreateDir(t.Context(), &nas.CreateDirRequest{})
	assert.NoError(t, err)
	assert.Equal(t, 3, calls, "a throttled call is retried until the service accepts it")
}

// The request context is the retry budget: persistent throttling ends the
// call when the context does, not after a fixed number of attempts.
func TestCreateDirThrottlingBoundedByContext(t *testing.T) {
	t.Parallel()
	client := newPacedNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().CreateDirWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			nil, throttlingError()).MinTimes(2)
	})
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := client.CreateDir(ctx, &nas.CreateDirRequest{})
	require.Error(t, err)
	// Either the throttler saw the deadline, or a limiter refused a wait that
	// would cross it; both mean the call stopped within the CSI deadline.
	if !errors.Is(err, context.DeadlineExceeded) {
		assert.ErrorIs(t, err, ErrRateLimiterWait)
	}
	assert.Less(t, time.Since(start), time.Second)
}

func TestCreateDirDoesNotRetryOtherErrors(t *testing.T) {
	t.Parallel()
	for name, failure := range map[string]error{
		"parameter error": &tea.SDKError{
			Code:       new("InvalidParameter"),
			StatusCode: new(400),
			Message:    new("bad request"),
		},
		// The outcome of a timed-out call is unknown, so replaying it could
		// create a resource twice.
		"timeout": context.DeadlineExceeded,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client := newPacedNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
				mockNas.EXPECT().CreateDirWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
					nil, failure).Times(1)
			})
			err := client.CreateDir(t.Context(), &nas.CreateDirRequest{})
			assert.ErrorIs(t, err, failure, "only throttled calls are retried")
		})
	}
}

// Throttling is tracked per action: a throttled CreateDir must not hold back
// DescribeAccessPoint, whose quota the service keeps separately.
func TestThrottlingIsPerAction(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	throttled := make(chan struct{})
	var once sync.Once
	client := newPacedNasClientV2ForTest(t, func(mockNas *cloud.MockNasInterface) {
		mockNas.EXPECT().CreateDirWithContext(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(
			func(context.Context, *nas.CreateDirRequest, *dara.RuntimeOptions) (*nas.CreateDirResponse, error) {
				select {
				case <-release:
					return &nas.CreateDirResponse{Body: &nas.CreateDirResponseBody{RequestId: new("")}}, nil
				default:
					once.Do(func() { close(throttled) })
					return nil, throttlingError()
				}
			}).MinTimes(2)
		mockNas.EXPECT().DescribeAccessPointWithContext(gomock.Any(), gomock.Any(), gomock.Any()).Return(
			&nas.DescribeAccessPointResponse{Body: &nas.DescribeAccessPointResponseBody{}}, nil)
	})
	done := make(chan error, 1)
	go func() { done <- client.CreateDir(t.Context(), &nas.CreateDirRequest{}) }()
	<-throttled

	_, err := client.DescribeAccesspoint(t.Context(), "fs", "ap")
	require.NoError(t, err)
	select {
	case err := <-done:
		t.Fatalf("CreateDir returned while still throttled: %v", err)
	default:
	}
	close(release)
	require.NoError(t, <-done)
}

func TestCanceledContextIsNeverSent(t *testing.T) {
	t.Parallel()
	client := newPacedNasClientV2ForTest(t, func(*cloud.MockNasInterface) {})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := client.CreateDir(ctx, &nas.CreateDirRequest{})
	assert.ErrorIs(t, err, ErrRateLimiterWait)
	assert.ErrorIs(t, err, context.Canceled)
}
