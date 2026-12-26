// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAccessPointRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessGroup(v string) *ModifyAccessPointRequest
	GetAccessGroup() *string
	SetAccessPointId(v string) *ModifyAccessPointRequest
	GetAccessPointId() *string
	SetAccessPointName(v string) *ModifyAccessPointRequest
	GetAccessPointName() *string
	SetEnabledRam(v bool) *ModifyAccessPointRequest
	GetEnabledRam() *bool
	SetFileSystemId(v string) *ModifyAccessPointRequest
	GetFileSystemId() *string
}

type ModifyAccessPointRequest struct {
	// The name of the permission group.
	//
	// This parameter is required when the target file system is a General-purpose NAS file system.
	//
	// Default permission group: DEFAULT_VPC_GROUP_NAME (the default permission group for VPCs).
	//
	// > Not supported by Agentic file systems.
	//
	// example:
	//
	// DEFAULT_VPC_GROUP_NAME
	AccessGroup *string `json:"AccessGroup,omitempty" xml:"AccessGroup,omitempty"`
	// The access point ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ap-ie15yd****
	AccessPointId *string `json:"AccessPointId,omitempty" xml:"AccessPointId,omitempty"`
	// The access point name.
	//
	// example:
	//
	// test
	AccessPointName *string `json:"AccessPointName,omitempty" xml:"AccessPointName,omitempty"`
	// Specifies whether to enable the RAM policy. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled. This is the default value.
	//
	// > After you enable the RAM policy for the access point, all Resource Access Management (RAM) users are denied from using the access point to mount and access data by default. You must grant authorization to the accounts to enable the corresponding access permissions, and mount the file system through the access point. If this feature is disabled, the access point allows anonymous mounting.
	//
	// > Not supported by Agentic file systems.
	//
	// example:
	//
	// false
	EnabledRam *bool `json:"EnabledRam,omitempty" xml:"EnabledRam,omitempty"`
	// The file system ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1ca404****
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
}

func (s ModifyAccessPointRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyAccessPointRequest) GoString() string {
	return s.String()
}

func (s *ModifyAccessPointRequest) GetAccessGroup() *string {
	return s.AccessGroup
}

func (s *ModifyAccessPointRequest) GetAccessPointId() *string {
	return s.AccessPointId
}

func (s *ModifyAccessPointRequest) GetAccessPointName() *string {
	return s.AccessPointName
}

func (s *ModifyAccessPointRequest) GetEnabledRam() *bool {
	return s.EnabledRam
}

func (s *ModifyAccessPointRequest) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *ModifyAccessPointRequest) SetAccessGroup(v string) *ModifyAccessPointRequest {
	s.AccessGroup = &v
	return s
}

func (s *ModifyAccessPointRequest) SetAccessPointId(v string) *ModifyAccessPointRequest {
	s.AccessPointId = &v
	return s
}

func (s *ModifyAccessPointRequest) SetAccessPointName(v string) *ModifyAccessPointRequest {
	s.AccessPointName = &v
	return s
}

func (s *ModifyAccessPointRequest) SetEnabledRam(v bool) *ModifyAccessPointRequest {
	s.EnabledRam = &v
	return s
}

func (s *ModifyAccessPointRequest) SetFileSystemId(v string) *ModifyAccessPointRequest {
	s.FileSystemId = &v
	return s
}

func (s *ModifyAccessPointRequest) Validate() error {
	return dara.Validate(s)
}
