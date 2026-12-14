// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateProtocolMountTargetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessGroupName(v string) *CreateProtocolMountTargetRequest
	GetAccessGroupName() *string
	SetClientToken(v string) *CreateProtocolMountTargetRequest
	GetClientToken() *string
	SetDescription(v string) *CreateProtocolMountTargetRequest
	GetDescription() *string
	SetDryRun(v bool) *CreateProtocolMountTargetRequest
	GetDryRun() *bool
	SetFileSystemId(v string) *CreateProtocolMountTargetRequest
	GetFileSystemId() *string
	SetFsetId(v string) *CreateProtocolMountTargetRequest
	GetFsetId() *string
	SetPath(v string) *CreateProtocolMountTargetRequest
	GetPath() *string
	SetProtocolServiceId(v string) *CreateProtocolMountTargetRequest
	GetProtocolServiceId() *string
	SetVSwitchId(v string) *CreateProtocolMountTargetRequest
	GetVSwitchId() *string
	SetVSwitchIds(v []*string) *CreateProtocolMountTargetRequest
	GetVSwitchIds() []*string
	SetVpcId(v string) *CreateProtocolMountTargetRequest
	GetVpcId() *string
}

type CreateProtocolMountTargetRequest struct {
	// The name of the permission group.
	//
	// Default value: DEFAULT_VPC_GROUP_NAME.
	//
	// example:
	//
	// DEFAULT_VPC_GROUP_NAME
	AccessGroupName *string `json:"AccessGroupName,omitempty" xml:"AccessGroupName,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can generate a parameter value from your client to ensure that the value is unique across different requests.
	//
	// The ClientToken parameter supports only ASCII characters and can be up to 64 characters in length. For more information, see [How to ensure idempotence](https://help.aliyun.com/document_detail/25693.html).
	//
	// > If you do not specify this parameter, the system automatically uses the RequestId of the API request as the ClientToken. The RequestId of each API request may be different.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The description of the export directory for the protocol service. It is displayed as the **Export Directory Name*	- in the console.
	//
	// Limits:
	//
	// - The value must be 2 to 128 characters in length.
	//
	// - The value must start with a letter or a Chinese character, and cannot start with `http://` or `https://`.
	//
	// - The value can contain digits, colons (:), underscores (_), and hyphens (-).
	//
	// example:
	//
	// The description of this export directory
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to perform a dry run on the creation request.
	//
	// A dry run helps you check the validity of parameters and dependencies without actually creating the instance or incurring fees.
	//
	// Valid values:
	//
	// - true: sends a check request and does not create the export directory. The check items include whether required parameters are specified, the request format, and business limits and dependencies. If the check fails, the corresponding error is returned. If the check succeeds, the HTTP status code 200 is returned, but ExportId is empty.
	//
	// - false (default): sends a normal request and directly creates the instance after the check succeeds.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the file system.
	//
	// > The target CPFS file system must be in the Running state before you can call this operation. It takes about 20 to 40 minutes for a file system to reach the Running state after creation. You can poll the Status field by calling the [DescribeFileSystems](https://www.alibabacloud.com/help/en/nas/developer-reference/api-nas-2017-06-26-describefilesystems) operation. A value of Running indicates that the file system is ready.
	//
	// This parameter is required.
	//
	// example:
	//
	// cpfs-099394bd928c****
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
	// The ID of the Fileset to be exported.
	//
	// Limits:
	//
	// - The Fileset must already exist.
	//
	// - Only one export directory can be created for a single Fileset.
	//
	// - You must specify either Fileset or Path, but not both.
	//
	// example:
	//
	// fset-1902718ea0ae****
	FsetId *string `json:"FsetId,omitempty" xml:"FsetId,omitempty"`
	// The path of the CPFS directory to be exported.
	//
	// Limits:
	//
	// - The directory must already exist on the CPFS file system.
	//
	// - Only one export can be created for the same directory.
	//
	// - You must specify either Fileset or Path, but not both.
	//
	// Format:
	//
	// - The value must be 1 to 1,024 characters in length.
	//
	// - The value must be encoded in UTF-8.
	//
	// - The value must start and end with a forward slash (/). The root directory is `/`.
	//
	// example:
	//
	// /
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The ID of the protocol service.
	//
	// This parameter is required.
	//
	// example:
	//
	// ptc-197ed6a00f2b****
	ProtocolServiceId *string `json:"ProtocolServiceId,omitempty" xml:"ProtocolServiceId,omitempty"`
	// The ID of the vSwitch to which the protocol service export belongs.
	//
	// If the storage redundancy type of the file system is not zone-redundant storage (ZRS) and VpcId is specified, this parameter is required.
	//
	// > The vSwitch must be in the same zone as the target CPFS file system (the ZoneId values must be the same). You can call the [DescribeFileSystems](https://www.alibabacloud.com/help/en/nas/developer-reference/api-nas-2017-06-26-describefilesystems) operation to query the ZoneId field of the file system, and then select a vSwitch in the same zone.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// vsw-2vc3c2lybvdllxyq4****
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The list of vSwitch IDs for the protocol service export.
	//
	// if can be null:
	// true
	VSwitchIds []*string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty" type:"Repeated"`
	// The ID of the VPC to which the protocol service export belongs.
	//
	// > The CIDR block of the selected VPC must not overlap with the VPC CIDR block of the target CPFS file system. You can call the DescribeVpcs operation of VPC to query the CidrBlock field of each VPC for comparison, and select a VPC that does not conflict and is in the same zone as the file system.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// vpc-2vct297b8157bth9z****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s CreateProtocolMountTargetRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateProtocolMountTargetRequest) GoString() string {
	return s.String()
}

func (s *CreateProtocolMountTargetRequest) GetAccessGroupName() *string {
	return s.AccessGroupName
}

func (s *CreateProtocolMountTargetRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateProtocolMountTargetRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateProtocolMountTargetRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateProtocolMountTargetRequest) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *CreateProtocolMountTargetRequest) GetFsetId() *string {
	return s.FsetId
}

func (s *CreateProtocolMountTargetRequest) GetPath() *string {
	return s.Path
}

func (s *CreateProtocolMountTargetRequest) GetProtocolServiceId() *string {
	return s.ProtocolServiceId
}

func (s *CreateProtocolMountTargetRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateProtocolMountTargetRequest) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *CreateProtocolMountTargetRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateProtocolMountTargetRequest) SetAccessGroupName(v string) *CreateProtocolMountTargetRequest {
	s.AccessGroupName = &v
	return s
}

func (s *CreateProtocolMountTargetRequest) SetClientToken(v string) *CreateProtocolMountTargetRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateProtocolMountTargetRequest) SetDescription(v string) *CreateProtocolMountTargetRequest {
	s.Description = &v
	return s
}

func (s *CreateProtocolMountTargetRequest) SetDryRun(v bool) *CreateProtocolMountTargetRequest {
	s.DryRun = &v
	return s
}

func (s *CreateProtocolMountTargetRequest) SetFileSystemId(v string) *CreateProtocolMountTargetRequest {
	s.FileSystemId = &v
	return s
}

func (s *CreateProtocolMountTargetRequest) SetFsetId(v string) *CreateProtocolMountTargetRequest {
	s.FsetId = &v
	return s
}

func (s *CreateProtocolMountTargetRequest) SetPath(v string) *CreateProtocolMountTargetRequest {
	s.Path = &v
	return s
}

func (s *CreateProtocolMountTargetRequest) SetProtocolServiceId(v string) *CreateProtocolMountTargetRequest {
	s.ProtocolServiceId = &v
	return s
}

func (s *CreateProtocolMountTargetRequest) SetVSwitchId(v string) *CreateProtocolMountTargetRequest {
	s.VSwitchId = &v
	return s
}

func (s *CreateProtocolMountTargetRequest) SetVSwitchIds(v []*string) *CreateProtocolMountTargetRequest {
	s.VSwitchIds = v
	return s
}

func (s *CreateProtocolMountTargetRequest) SetVpcId(v string) *CreateProtocolMountTargetRequest {
	s.VpcId = &v
	return s
}

func (s *CreateProtocolMountTargetRequest) Validate() error {
	return dara.Validate(s)
}
