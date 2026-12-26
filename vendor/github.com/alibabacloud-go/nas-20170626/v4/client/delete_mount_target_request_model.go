// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMountTargetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDryRun(v bool) *DeleteMountTargetRequest
	GetDryRun() *bool
	SetFileSystemId(v string) *DeleteMountTargetRequest
	GetFileSystemId() *string
	SetMountTargetDomain(v string) *DeleteMountTargetRequest
	GetMountTargetDomain() *string
}

type DeleteMountTargetRequest struct {
	// Specifies whether to perform a dry run on the request.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the file system.
	//
	// - General-purpose NAS: 31a8e4\*\*\*\*.
	//
	// - Extreme NAS: must start with `extreme-`, such as extreme-0015\*\*\*\*.
	//
	// - CPFS: must start with `cpfs-`, such as cpfs-125487\*\*\*\*.
	//
	// This parameter is required.
	//
	// example:
	//
	// 174494****
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
	// The mount target.
	//
	// This parameter is required.
	//
	// example:
	//
	// 174494b666-x****.cn-hangzhou.nas.aliyuncs.com
	MountTargetDomain *string `json:"MountTargetDomain,omitempty" xml:"MountTargetDomain,omitempty"`
}

func (s DeleteMountTargetRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteMountTargetRequest) GoString() string {
	return s.String()
}

func (s *DeleteMountTargetRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DeleteMountTargetRequest) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *DeleteMountTargetRequest) GetMountTargetDomain() *string {
	return s.MountTargetDomain
}

func (s *DeleteMountTargetRequest) SetDryRun(v bool) *DeleteMountTargetRequest {
	s.DryRun = &v
	return s
}

func (s *DeleteMountTargetRequest) SetFileSystemId(v string) *DeleteMountTargetRequest {
	s.FileSystemId = &v
	return s
}

func (s *DeleteMountTargetRequest) SetMountTargetDomain(v string) *DeleteMountTargetRequest {
	s.MountTargetDomain = &v
	return s
}

func (s *DeleteMountTargetRequest) Validate() error {
	return dara.Validate(s)
}
