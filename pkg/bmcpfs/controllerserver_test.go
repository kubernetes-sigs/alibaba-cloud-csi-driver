//go:build !windows

/*
Copyright 2019 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package bmcpfs

import (
	"fmt"
	"testing"
	"testing/synctest"

	"context"
	"errors"

	nasclient "github.com/alibabacloud-go/nas-20170626/v4/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/golang/mock/gomock"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/bmcpfs/internal"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/cloud/metadata"
	"github.com/kubernetes-sigs/alibaba-cloud-csi-driver/pkg/utils"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestParseVolumeHandle tests the parseVolumeHandle function with various inputs
func TestParseVolumeHandle(t *testing.T) {
	tests := []struct {
		name           string
		volumeHandle   string
		expectedFsID   string
		expectedFsetID string
	}{
		{
			name:           "single part",
			volumeHandle:   "fs-12345",
			expectedFsID:   "fs-12345",
			expectedFsetID: "",
		},
		{
			name:           "two parts",
			volumeHandle:   "fs-12345+fset-67890",
			expectedFsID:   "fs-12345",
			expectedFsetID: "fset-67890",
		},
		{
			name:           "multiple delimiters",
			volumeHandle:   "fs-12345+fset-67890+extra",
			expectedFsID:   "fs-12345",
			expectedFsetID: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsID, fsetID := parseVolumeHandle(tt.volumeHandle)
			assert.Equal(t, tt.expectedFsID, fsID)
			assert.Equal(t, tt.expectedFsetID, fsetID)
		})
	}
}

func TestControllerServer_CreateVolume(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockNas := internal.NewGoMockNasClient(ctrl)

	// Mock the CreateFileset method
	mockNas.EXPECT().
		CreateFileset(gomock.Any()).
		DoAndReturn(func(req *nasclient.CreateFilesetRequest) (*nasclient.CreateFilesetResponse, error) {
			if *req.FileSystemId == "" {
				return nil, errors.New("file system ID is required")
			}
			if *req.FileSystemPath == "" {
				return nil, errors.New("file system path is required")
			}
			if *req.FileSystemId == "valid_fs" {
				return &nasclient.CreateFilesetResponse{
					Body: &nasclient.CreateFilesetResponseBody{
						FsetId: req.ClientToken,
					},
				}, nil
			}
			if *req.FileSystemId == "create_failed" {
				return nil, errors.New("create failed")
			}
			return nil, nil
		}).AnyTimes()

	// Mock the DescribeFilesets method for checking if fileset exists
	mockNas.EXPECT().
		DescribeFilesets(gomock.Any()).
		DoAndReturn(func(req *nasclient.DescribeFilesetsRequest) (*nasclient.DescribeFilesetsResponse, error) {
			// Check if we're filtering for a specific fileset
			isSpecificFileset := false
			for _, filter := range req.Filters {
				if *filter.Key == "FsetIds" {
					isSpecificFileset = true
					break
				}
			}

			// Check if we're filtering by filesystem path
			isPathFilter := false
			for _, filter := range req.Filters {
				if *filter.Key == "FileSystemPath" {
					isPathFilter = true
					break
				}
			}

			if *req.FileSystemId == "valid_fs" && isSpecificFileset {
				// Return the specific fileset as CREATED
				status := "CREATED"
				return &nasclient.DescribeFilesetsResponse{
					Body: &nasclient.DescribeFilesetsResponseBody{
						Entries: &nasclient.DescribeFilesetsResponseBodyEntries{
							Entrie: []*nasclient.DescribeFilesetsResponseBodyEntriesEntrie{
								{
									FsetId: req.Filters[0].Value,
									Status: &status,
								},
							},
						},
					},
				}, nil
			} else if *req.FileSystemId == "valid_fs" && isPathFilter {
				// Simulate fileset not found by path (for CreateVolume flow)
				// Return empty entries to simulate fileset doesn't exist yet
				return &nasclient.DescribeFilesetsResponse{
					Body: &nasclient.DescribeFilesetsResponseBody{
						Entries: &nasclient.DescribeFilesetsResponseBodyEntries{
							Entrie: []*nasclient.DescribeFilesetsResponseBodyEntriesEntrie{},
						},
					},
				}, nil
			} else if *req.FileSystemId == "valid_fs" {
				// Return empty entries to simulate fileset doesn't exist yet
				return &nasclient.DescribeFilesetsResponse{
					Body: &nasclient.DescribeFilesetsResponseBody{
						Entries: &nasclient.DescribeFilesetsResponseBodyEntries{
							Entrie: []*nasclient.DescribeFilesetsResponseBodyEntriesEntrie{},
						},
					},
				}, nil
			}
			return nil, errors.New("unexpected call")
		}).AnyTimes()

	// Create fileset manager
	fsm := internal.NewCPFSFileSetManager(mockNas)
	ctx := context.Background()

	// Test cases for fileset manager
	tests := []struct {
		name           string
		fsID           string
		pvName         string
		fileSystemPath string
		expectError    string
	}{
		{
			name:           "filesystem empty",
			fsID:           "",
			pvName:         "test-pv",
			fileSystemPath: "/test-path",
			expectError:    fmt.Sprintf("create fileset %s/%s failed: %s", "", "test-pv", "file system ID is required"),
		},
		{
			name:           "normal create",
			fsID:           "valid_fs",
			pvName:         "test-pv",
			fileSystemPath: "/test-path",
			expectError:    "",
		},
		{
			name:           "create failed",
			fsID:           "create_failed",
			pvName:         "test-pv",
			fileSystemPath: "/test-path",
			expectError:    fmt.Sprintf("create fileset %s/%s failed: %s", "create_failed", "test-pv", "create failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := fsm.CreateFileSet(ctx, tt.fsID, tt.pvName, tt.fileSystemPath, 1000000, 1024*1024*1024, false)
			if err != nil {
				assert.Equal(t, tt.expectError, err.Error())
			}
		})
	}

	// Test cases for controller server CreateVolume
	controllerTests := []struct {
		name        string
		request     *csi.CreateVolumeRequest
		expectError string
	}{
		{
			name: "missing bmcpfsId parameter",
			request: &csi.CreateVolumeRequest{
				Name: "test-volume",
				Parameters: map[string]string{
					"path": "/test",
				},
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessType: &csi.VolumeCapability_Mount{
							Mount: &csi.VolumeCapability_MountVolume{
								FsType: "bmcpfs",
							},
						},
					},
				},
			},
			expectError: "Invalid parameters from input: test-volume, with error: bmcpfsId parameter is required",
		},
		{
			name: "valid request",
			request: &csi.CreateVolumeRequest{
				Name: "test-volume",
				Parameters: map[string]string{
					"bmcpfsId": "valid_fs",
					"path":     "/test",
				},
				VolumeCapabilities: []*csi.VolumeCapability{
					{
						AccessType: &csi.VolumeCapability_Mount{
							Mount: &csi.VolumeCapability_MountVolume{
								FsType: "bmcpfs",
							},
						},
					},
				},
				CapacityRange: &csi.CapacityRange{
					RequiredBytes: 1024 * 1024 * 1024,
				},
			},
			expectError: "",
		},
	}

	// Create a mock controller server
	cs := &controllerServer{
		filesetManager: fsm,
		locks:          utils.NewVolumeLocks(),
	}

	for _, tt := range controllerTests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := cs.CreateVolume(ctx, tt.request)
			if tt.expectError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectError)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, tt.request.Parameters["bmcpfsId"], resp.Volume.VolumeId)
			}
		})
	}
}

func TestControllerServer_DeleteVolume(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockNas := internal.NewGoMockNasClient(ctrl)

	mockNas.EXPECT().
		DeleteFileset(gomock.Any()).AnyTimes().
		DoAndReturn(func(req *nasclient.DeleteFilesetRequest) (*nasclient.DeleteFilesetResponse, error) {
			if *req.FileSystemId == "" {
				return nil, errors.New("file system ID is required")
			}
			if *req.FsetId == "" {
				return nil, errors.New("file set ID is required")
			}
			if *req.FileSystemId == "normal_delete" {
				return &nasclient.DeleteFilesetResponse{
					Body: &nasclient.DeleteFilesetResponseBody{},
				}, nil
			}
			if *req.FileSystemId == "delete_failed" {
				return nil, errors.New("delete failed")
			}
			// Return a valid response for the successful case
			return &nasclient.DeleteFilesetResponse{
				Body: &nasclient.DeleteFilesetResponseBody{},
			}, nil
		})

	fsm := internal.NewCPFSFileSetManager(mockNas)
	ctx := context.Background()

	tests := []struct {
		name        string
		fsID        string
		filesetID   string
		expectError string
	}{
		{
			name:        "filesystem empty",
			fsID:        "",
			filesetID:   "",
			expectError: fmt.Sprintf("delete fileset %s/%s failed: %s", "", "", "file system ID is required"),
		},
		{
			name:        "fileset empty",
			fsID:        "xxx",
			filesetID:   "",
			expectError: fmt.Sprintf("delete fileset %s/%s failed: %s", "xxx", "", "file set ID is required"),
		},
		{
			name:        "normal delete",
			fsID:        "normal_delete",
			filesetID:   "fset-123",
			expectError: "",
		},
		{
			name:        "delete failed",
			fsID:        "delete_failed",
			filesetID:   "fset-123",
			expectError: "delete fileset delete_failed/fset-123 failed: delete failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := fsm.DeleteFileSet(ctx, tt.fsID, tt.filesetID)
			if tt.expectError != "" {
				assert.Error(t, err)
				assert.Equal(t, tt.expectError, err.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}

	// Test controller server DeleteVolume
	controllerTests := []struct {
		name        string
		volumeId    string
		expectError string
	}{
		{
			name:        "valid volume id",
			volumeId:    "fs-123+fset-456",
			expectError: "",
		},
		{
			name:        "invalid volume id format",
			volumeId:    "invalid-volume-id",
			expectError: "rpc error: code = InvalidArgument desc = invalid volume ID format: invalid-volume-id, expected format: filesystemId+filesetId",
		},
		{
			name:        "empty volume id",
			volumeId:    "",
			expectError: "rpc error: code = InvalidArgument desc = invalid volume ID format: , expected format: filesystemId+filesetId",
		},
	}

	cs := &controllerServer{
		filesetManager: fsm,
	}

	for _, tt := range controllerTests {
		t.Run(tt.name, func(t *testing.T) {
			req := &csi.DeleteVolumeRequest{
				VolumeId: tt.volumeId,
			}
			_, err := cs.DeleteVolume(ctx, req)
			if tt.expectError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// A DeleteVolume against a filesystem that no longer exists must succeed: the
// fileset is gone with the filesystem, so the delete is idempotent.
func TestControllerServer_DeleteVolume_FileSystemNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockNas := internal.NewGoMockNasClient(ctrl)
	mockNas.EXPECT().
		DeleteFileset(gomock.Any()).
		Return(nil, &tea.SDKError{
			Code:    tea.String(internal.ErrCodeFileSystemNotFound),
			Message: tea.String("The specified FileSystem does not exist."),
		})

	cs := &controllerServer{filesetManager: internal.NewCPFSFileSetManager(mockNas)}
	resp, err := cs.DeleteVolume(context.Background(), &csi.DeleteVolumeRequest{VolumeId: "fs-gone+fset-1"})
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestControllerServer_ControllerGetCapabilities(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	cs := &controllerServer{}

	req := &csi.ControllerGetCapabilitiesRequest{}
	resp, err := cs.ControllerGetCapabilities(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotEmpty(t, resp.Capabilities)
}

type unpublishVscBackend struct {
	internal.Backend
	vsc        *internal.Vsc
	err        error
	instanceID string
}

func (m *unpublishVscBackend) GetPrimaryVsc(_ context.Context, instanceID string) (*internal.Vsc, error) {
	m.instanceID = instanceID
	return m.vsc, m.err
}

type unpublishAttachDetacher struct {
	internal.CPFSAttachDetacher
	fsID  string
	vscID string
	calls int
	err   error
}

func (d *unpublishAttachDetacher) Detach(_ context.Context, fsID, vscID string) error {
	d.fsID, d.vscID = fsID, vscID
	d.calls++
	return d.err
}

func TestControllerUnpublishVolume_DetachesFilesystem(t *testing.T) {
	for _, nodeID := range []string{LingjunNodeIDPrefix + "i-1", VSCNodeIDPrefix + "i-1"} {
		t.Run(nodeID, func(t *testing.T) {
			ecsBackend := &unpublishVscBackend{vsc: &internal.Vsc{VscID: "vsc-ecs"}}
			lingjunBackend := &unpublishVscBackend{vsc: &internal.Vsc{VscID: "vsc-lingjun"}}
			cachedManager := internal.NewPrimaryVscManagerWithCache()
			detacher := &unpublishAttachDetacher{}
			cs := &controllerServer{
				vscManager: cachedManager, ecsBackend: ecsBackend,
				lingjunBackend: lingjunBackend, attachDetacher: detacher,
			}
			req := &csi.ControllerUnpublishVolumeRequest{VolumeId: "cpfs-123", NodeId: nodeID}
			resp, err := cs.ControllerUnpublishVolume(context.Background(), req)
			assert.NoError(t, err)
			assert.NotNil(t, resp)
			if nodeID == LingjunNodeIDPrefix+"i-1" {
				assert.Equal(t, "i-1", lingjunBackend.instanceID)
				assert.Empty(t, ecsBackend.instanceID)
				assert.Equal(t, "vsc-lingjun", detacher.vscID)
			} else {
				assert.Equal(t, "i-1", ecsBackend.instanceID)
				assert.Empty(t, lingjunBackend.instanceID)
				assert.Equal(t, "vsc-ecs", detacher.vscID)
			}
			assert.Equal(t, "cpfs-123", detacher.fsID)
			assert.Equal(t, 1, detacher.calls)
		})
	}
}

// Suffixed handles (access point and fileset volumes) share a filesystem-level
// CPFS<->VSC attach, so their unpublish must never detach: it fails with
// InvalidArgument instead, keeping the VolumeAttachment and the shared attach
// intact. The controllerServer is left with nil managers on purpose: reaching
// them would mean the refusal was bypassed, which would panic and fail the test.
func TestControllerUnpublishVolume_SuffixedHandleRefusesDetach(t *testing.T) {
	cs := &controllerServer{}
	tests := []struct {
		name     string
		volumeID string
	}{
		{name: "access point volume", volumeID: "cpfs-123+ap-abc"},
		{name: "fileset volume", volumeID: "cpfs-123+fset-456"},
		{name: "cache volume", volumeID: "cpfs-123+efc-cache-cache-id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &csi.ControllerUnpublishVolumeRequest{VolumeId: tt.volumeID, NodeId: LingjunNodeIDPrefix + "i-1"}
			resp, err := cs.ControllerUnpublishVolume(context.Background(), req)
			assert.Error(t, err)
			assert.Nil(t, resp)
			assert.Equal(t, codes.InvalidArgument, status.Code(err))
		})
	}
}

func TestControllerUnpublishVolume_VSCAndDetachFailures(t *testing.T) {
	for _, tt := range []struct {
		name        string
		vsc         *internal.Vsc
		lookupErr   error
		detachErr   error
		wantCalls   int
		wantCode    codes.Code
		wantMessage string
	}{
		{name: "missing VSC", wantCode: codes.OK},
		{name: "lookup error", lookupErr: errors.New("lookup failed"), wantCode: codes.Internal, wantMessage: "lookup failed"},
		{name: "detach error", vsc: &internal.Vsc{VscID: "vsc-1"}, detachErr: errors.New("detach failed"), wantCalls: 1, wantCode: codes.Internal, wantMessage: "detach failed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			manager := &unpublishVscBackend{vsc: tt.vsc, err: tt.lookupErr}
			cachedManager := internal.NewPrimaryVscManagerWithCache()
			detacher := &unpublishAttachDetacher{err: tt.detachErr}
			cs := &controllerServer{vscManager: cachedManager, lingjunBackend: manager, attachDetacher: detacher}
			req := &csi.ControllerUnpublishVolumeRequest{VolumeId: "cpfs-123", NodeId: LingjunNodeIDPrefix + "i-1"}
			resp, err := cs.ControllerUnpublishVolume(context.Background(), req)
			assert.Equal(t, tt.wantCode, status.Code(err))
			assert.Equal(t, tt.wantCalls, detacher.calls)
			if tt.wantCode == codes.OK {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
			} else {
				assert.ErrorContains(t, err, tt.wantMessage)
				assert.Nil(t, resp)
			}
		})
	}
}

func TestNewControllerServer_SkipDetach(t *testing.T) {
	t.Setenv("REGION_ID", "cn-hangzhou")
	t.Setenv("USE_OIDC_AUTH_INNER", "false")
	t.Setenv("ALIBABA_CLOUD_ACCESS_KEY_ID", "test-id")
	t.Setenv("ALIBABA_CLOUD_ACCESS_KEY_SECRET", "test-secret")
	for _, test := range []struct {
		value string
		want  bool
	}{
		{value: ""},
		{value: "false"},
		{value: "invalid"},
		{value: "true", want: true},
		{value: "1", want: true},
	} {
		t.Run(test.value, func(t *testing.T) {
			t.Setenv("SKIP_BMCPFS_DETACH", test.value)
			cs, err := newControllerServer(metadata.NewMetadata())
			if assert.NoError(t, err) {
				assert.Equal(t, test.want, cs.skipDetach)
			}
		})
	}
}

func TestControllerUnpublishVolume_NonVSCNodeSkips(t *testing.T) {
	cs := &controllerServer{}
	req := &csi.ControllerUnpublishVolumeRequest{VolumeId: "cpfs-123", NodeId: CommonNodeIDPrefix + "node-1"}
	resp, err := cs.ControllerUnpublishVolume(context.Background(), req)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestControllerUnpublishVolume_SkipDetachFlag(t *testing.T) {
	cs := &controllerServer{skipDetach: true}
	for _, volumeID := range []string{"cpfs-123", "cpfs-123+ap-abc", "cpfs-123+fset-456", "cpfs-123+efc-cache-cache-id"} {
		t.Run(volumeID, func(t *testing.T) {
			req := &csi.ControllerUnpublishVolumeRequest{VolumeId: volumeID, NodeId: LingjunNodeIDPrefix + "i-1"}
			resp, err := cs.ControllerUnpublishVolume(context.Background(), req)
			assert.NoError(t, err)
			assert.NotNil(t, resp)
		})
	}
}

// fakeVscBackend serves one already-ready VSC, so EnsurePrimaryVsc never polls
// and the only source of failure in these tests is the attach step.
type fakeVscBackend struct{}

func (fakeVscBackend) CreatePrimaryVsc(context.Context, string) (string, error) {
	return "vsc-1", nil
}

func (fakeVscBackend) GetPrimaryVsc(context.Context, string) (*internal.Vsc, error) {
	return nil, nil
}

func (fakeVscBackend) GetVsc(context.Context, string) (*internal.Vsc, error) {
	return &internal.Vsc{VscID: "vsc-1"}, nil
}

func (fakeVscBackend) Ready(*internal.Vsc) bool { return true }

type fakeAttachDetacher struct{ attachErr error }

func (f fakeAttachDetacher) Attach(context.Context, string, string) error { return f.attachErr }
func (fakeAttachDetacher) Detach(context.Context, string, string) error   { return nil }

func newPublishTestController(attachErr error) *controllerServer {
	return &controllerServer{
		vscManager:     internal.NewPrimaryVscManagerWithCache(),
		ecsBackend:     fakeVscBackend{},
		lingjunBackend: fakeVscBackend{},
		attachDetacher: fakeAttachDetacher{attachErr: attachErr},
	}
}

// sdkErr mirrors the wrapping the NAS client does on OpenAPI errors, so the code
// has to be read through the wrapper, not off the top-level error.
func sdkErr(code string) error {
	return fmt.Errorf("nas:AttachVscToFilesystems failed: %w", &tea.SDKError{Code: new(code)})
}

// A region without VSC support reports it as an OpenAPI error code. With
// mountpointAutoSwitch the publish falls back to the VPC mount target instead of
// failing the volume.
func TestControllerPublishVolume_MountpointAutoSwitch(t *testing.T) {
	notSupported := sdkErr(internal.ErrCodeVscAttachNotSupported)

	tests := []struct {
		name          string
		attachErr     error
		volumeContext map[string]string
		wantErr       codes.Code
		wantContext   map[string]string
	}{
		{
			name:      "switch to vpc mount target",
			attachErr: notSupported,
			volumeContext: map[string]string{
				_mpAutoSwitch:   "true",
				_vscMountTarget: "mt-vsc",
				_vpcMountTarget: "10.0.0.2",
			},
			wantContext: map[string]string{
				_networkType:    networkTypeVPC,
				_vpcMountTarget: "10.0.0.2",
			},
		},
		{
			name:      "switch without vpc mount target configured",
			attachErr: notSupported,
			volumeContext: map[string]string{
				_mpAutoSwitch:   "true",
				_vscMountTarget: "mt-vsc",
			},
			wantErr: codes.InvalidArgument,
		},
		{
			name:      "auto switch disabled",
			attachErr: notSupported,
			volumeContext: map[string]string{
				_vscMountTarget: "mt-vsc",
				_vpcMountTarget: "10.0.0.2",
			},
			wantErr: codes.Internal,
		},
		{
			name:      "unrelated attach failure",
			attachErr: sdkErr("SomeOtherError"),
			volumeContext: map[string]string{
				_mpAutoSwitch:   "true",
				_vscMountTarget: "mt-vsc",
				_vpcMountTarget: "10.0.0.2",
			},
			wantErr: codes.Internal,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// synctest advances the VSC manager's post-create readiness poll instantly.
			synctest.Test(t, func(t *testing.T) {
				cs := newPublishTestController(tt.attachErr)
				req := &csi.ControllerPublishVolumeRequest{
					VolumeId:      "cpfs-123",
					NodeId:        LingjunNodeIDPrefix + "i-1",
					VolumeContext: tt.volumeContext,
				}
				resp, err := cs.ControllerPublishVolume(t.Context(), req)
				assert.Equal(t, tt.wantErr, status.Code(err))
				if tt.wantErr != codes.OK {
					assert.Nil(t, resp)
					return
				}
				assert.Equal(t, tt.wantContext, resp.PublishContext)
			})
		})
	}
}
