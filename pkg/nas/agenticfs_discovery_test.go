//go:build !windows

package nas

import (
	"context"
	"testing"

	sdk "github.com/alibabacloud-go/nas-20170626/v4/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (f *fakeNasClientV2) DescribeAgenticSpaces(_ context.Context, req *sdk.DescribeAgenticSpacesRequest) (*sdk.DescribeAgenticSpacesResponse, error) {
	f.describeAgenticSpacesReqs = append(f.describeAgenticSpacesReqs, req)
	f.callOrder = append(f.callOrder, "DescribeAgenticSpaces")
	if f.describeAgenticSpacesErr != nil {
		return nil, f.describeAgenticSpacesErr
	}
	if len(f.describeAgenticSpacesResponses) == 0 {
		return spacePage(""), nil
	}
	idx := min(len(f.describeAgenticSpacesReqs)-1, len(f.describeAgenticSpacesResponses)-1)
	return f.describeAgenticSpacesResponses[idx], nil
}

func spaceRecord(path, id string) *sdk.DescribeAgenticSpacesResponseBodyAgenticSpacesAgenticSpace {
	return &sdk.DescribeAgenticSpacesResponseBodyAgenticSpacesAgenticSpace{
		FileSystemId:   tea.String(testAgenticFsFilesystemID),
		FileSystemPath: tea.String(path), AgenticSpaceId: tea.String(id),
	}
}

func spacePage(next string, spaces ...*sdk.DescribeAgenticSpacesResponseBodyAgenticSpacesAgenticSpace) *sdk.DescribeAgenticSpacesResponse {
	return &sdk.DescribeAgenticSpacesResponse{Body: &sdk.DescribeAgenticSpacesResponseBody{
		AgenticSpaces: &sdk.DescribeAgenticSpacesResponseBodyAgenticSpaces{AgenticSpace: spaces},
		NextToken:     tea.String(next),
	}}
}

func TestAgenticfsDiscoveryQueriesByFileSystemPath(t *testing.T) {
	fake := newFakeNasClientV2()
	fake.describeAgenticSpacesResponses = []*sdk.DescribeAgenticSpacesResponse{
		spacePage("ignored-next", spaceRecord("/unrelated/", "agentic-other"), spaceRecord("/wanted", testAgenticFsAgenticSpaceID)),
	}
	id, err := newAgenticfsCtrl(t, fake).discoverAgenticSpaceByPath(context.Background(), testAgenticFsFilesystemID, "/wanted/")
	require.NoError(t, err)
	assert.Equal(t, testAgenticFsAgenticSpaceID, id)
	require.Len(t, fake.describeAgenticSpacesReqs, 1)
	req := fake.describeAgenticSpacesReqs[0]
	assert.Equal(t, testAgenticFsFilesystemID, tea.StringValue(req.FileSystemId))
	assert.EqualValues(t, 100, tea.Int64Value(req.MaxResults))
	assert.Empty(t, tea.StringValue(req.NextToken))
	require.Len(t, req.Filters, 1)
	assert.Equal(t, "FileSystemPath", tea.StringValue(req.Filters[0].Key))
	assert.Equal(t, "/wanted/", tea.StringValue(req.Filters[0].Value))
	assert.Empty(t, fake.listAccessPointsReqs)
}

func TestAgenticfsDiscoveryRejectsMalformedResponses(t *testing.T) {
	for _, shape := range []string{"nil response", "nil body", "nil space list", "nil record"} {
		t.Run(shape, func(t *testing.T) {
			fake := newFakeNasClientV2()
			switch shape {
			case "nil response":
				fake.describeAgenticSpacesResponses = []*sdk.DescribeAgenticSpacesResponse{nil}
			case "nil body":
				fake.describeAgenticSpacesResponses = []*sdk.DescribeAgenticSpacesResponse{{}}
			case "nil space list":
				fake.describeAgenticSpacesResponses = []*sdk.DescribeAgenticSpacesResponse{{Body: &sdk.DescribeAgenticSpacesResponseBody{}}}
			case "nil record":
				fake.describeAgenticSpacesResponses = []*sdk.DescribeAgenticSpacesResponse{spacePage("", nil)}
			}
			require.NotPanics(t, func() {
				id, err := newAgenticfsCtrl(t, fake).discoverAgenticSpaceByPath(context.Background(), testAgenticFsFilesystemID, "/wanted/")
				assert.Empty(t, id)
				assert.Equal(t, codes.Aborted, status.Code(err))
			})
		})
	}
}

func TestAgenticfsDiscoveryHonorsCancellation(t *testing.T) {
	fake := newFakeNasClientV2()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	id, err := newAgenticfsCtrl(t, fake).discoverAgenticSpaceByPath(ctx, testAgenticFsFilesystemID, "/wanted/")
	assert.Empty(t, id)
	assert.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, fake.listAccessPointsReqs)
	assert.Empty(t, fake.describeAgenticSpacesReqs)
}

func TestAgenticfsDiscoveryRejectsForeignFilesystem(t *testing.T) {
	fake := newFakeNasClientV2()
	foreign := spaceRecord("/wanted/", testAgenticFsAgenticSpaceID)
	foreign.FileSystemId = tea.String("another-filesystem")
	fake.describeAgenticSpacesResponses = []*sdk.DescribeAgenticSpacesResponse{spacePage("", foreign)}
	id, err := newAgenticfsCtrl(t, fake).discoverAgenticSpaceByPath(context.Background(), testAgenticFsFilesystemID, "/wanted/")
	assert.Empty(t, id)
	assert.Equal(t, codes.Aborted, status.Code(err))
}

func TestAgenticfsCreateVolumeRecoversSpaceWithoutAccessPoint(t *testing.T) {
	fake := newFakeNasClientV2()
	fake.createAgenticSpaceErr = status.Error(codes.InvalidArgument, "Path already used")
	fake.describeAgenticSpacesResponses = []*sdk.DescribeAgenticSpacesResponse{
		spacePage("", spaceRecord("/"+testAgenticFsPVName+"/", testAgenticFsAgenticSpaceID)),
	}
	resp, err := newAgenticfsCtrl(t, fake).CreateVolume(context.Background(), agenticfsCreateReq(testAgenticFsPVName, 20*GiB, nil))
	require.NoError(t, err)
	assert.Equal(t, testAgenticFsAgenticSpaceID, resp.Volume.VolumeContext[vcKeyAgenticSpaceId])
	require.Len(t, fake.createAccessPointReqs, 1)
	assert.Equal(t, testAgenticFsAgenticSpaceID, tea.StringValue(fake.createAccessPointReqs[0].AgenticSpaceId))
	assert.Equal(t, []string{"CreateAgenticSpace", "DescribeAgenticSpaces", "ListAccesspoints", "CreateAccesspoint", "DescribeAccesspoint"}, fake.callOrder)
	assert.Empty(t, fake.deleteAgenticSpaceReqs)
	assert.Empty(t, fake.deleteAccessPointIDs)
}

func TestAgenticfsCreateVolumeDoesNotDiscoverWithoutPathConflict(t *testing.T) {
	for _, createErr := range []error{nil, status.Error(codes.Internal, "temporary creation failure")} {
		fake := newFakeNasClientV2()
		fake.createAgenticSpaceErr = createErr
		_, err := newAgenticfsCtrl(t, fake).CreateVolume(context.Background(), agenticfsCreateReq(testAgenticFsPVName, 20*GiB, nil))
		if createErr == nil {
			require.NoError(t, err)
		} else {
			require.Error(t, err)
			assert.Empty(t, fake.listAccessPointsReqs)
		}
		assert.Empty(t, fake.describeAgenticSpacesReqs)
	}
}
