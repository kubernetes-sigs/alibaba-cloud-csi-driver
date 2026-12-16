// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMountTargetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessGroupName(v string) *CreateMountTargetRequest
	GetAccessGroupName() *string
	SetDryRun(v bool) *CreateMountTargetRequest
	GetDryRun() *bool
	SetEnableIpv6(v bool) *CreateMountTargetRequest
	GetEnableIpv6() *bool
	SetFileSystemId(v string) *CreateMountTargetRequest
	GetFileSystemId() *string
	SetNetworkType(v string) *CreateMountTargetRequest
	GetNetworkType() *string
	SetSecurityGroupId(v string) *CreateMountTargetRequest
	GetSecurityGroupId() *string
	SetVSwitchId(v string) *CreateMountTargetRequest
	GetVSwitchId() *string
	SetVpcId(v string) *CreateMountTargetRequest
	GetVpcId() *string
}

type CreateMountTargetRequest struct {
	// The name of the permission group.
	//
	// This parameter is required when the target file system is a General-purpose NAS file system or an Extreme NAS file system.
	//
	// Default permission group: DEFAULT_VPC_GROUP_NAME (the default permission group for VPCs).
	//
	// example:
	//
	// vpc-test
	AccessGroupName *string `json:"AccessGroupName,omitempty" xml:"AccessGroupName,omitempty"`
	// Specifies whether to perform a dry run to check for existing mount targets. Only CPFS file systems are supported.
	//
	// A dry run checks the validity of parameters and inventory without actually creating a mount target or incurring fees.
	//
	// - true: Perform a dry run. No mount target is created. The system checks whether required parameters are specified, the request format, service limits, and CPFS inventory. If the dry run fails, the corresponding error is returned. If the dry run succeeds, the HTTP status code `200` is returned, but `MountTargetDomain` is empty.
	//
	// - false: Perform a standard request. If the check succeeds, a mount target is directly created. This is the default value.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// Specifies whether to create an IPv6 mount target.
	//
	// Valid values:
	//
	// - true: Create an IPv6 mount target.
	//
	// - false: Do not create an IPv6 mount target. This is the default value.
	//
	// > Currently, IPv6 is supported only for Extreme NAS file systems in regions in the Chinese mainland, and the IPv6 feature must be enabled for the file system.
	//
	// example:
	//
	// true
	EnableIpv6 *bool `json:"EnableIpv6,omitempty" xml:"EnableIpv6,omitempty"`
	// The ID of the file system.
	//
	// - General-purpose NAS file system: 31a8e4\*\*\*\*.
	//
	// - Extreme NAS file system: The ID must start with `extreme-`, for example, extreme-0015\*\*\*\*.
	//
	// - Cloud Parallel File Storage (CPFS): The ID must start with `cpfs-`, for example, cpfs-125487\*\*\*\*.
	//
	// This parameter is required.
	//
	// example:
	//
	// 174494****
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
	// The network type of the mount target. Set the value to **Vpc**, which indicates a virtual private cloud (VPC).
	//
	// This parameter is required.
	//
	// example:
	//
	// Vpc
	NetworkType *string `json:"NetworkType,omitempty" xml:"NetworkType,omitempty"`
	// The ID of the security group.
	//
	// example:
	//
	// sg-bp1fg655nh68xyz9****
	SecurityGroupId *string `json:"SecurityGroupId,omitempty" xml:"SecurityGroupId,omitempty"`
	// The ID of the vSwitch.
	//
	// This parameter is required and valid only when the network type is VPC.
	//
	// Example:
	//
	// When NetworkType is set to VPC, VSwitchId is required.
	//
	// example:
	//
	// vsw-2zevmwkwyztjuoffg****
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The ID of the VPC.
	//
	// This parameter is required and valid only when the network type is VPC.
	//
	// Example:
	//
	// When NetworkType is set to VPC, VpcId is required.
	//
	// example:
	//
	// vpc-2zesj9afh3y518k9o****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s CreateMountTargetRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateMountTargetRequest) GoString() string {
	return s.String()
}

func (s *CreateMountTargetRequest) GetAccessGroupName() *string {
	return s.AccessGroupName
}

func (s *CreateMountTargetRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateMountTargetRequest) GetEnableIpv6() *bool {
	return s.EnableIpv6
}

func (s *CreateMountTargetRequest) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *CreateMountTargetRequest) GetNetworkType() *string {
	return s.NetworkType
}

func (s *CreateMountTargetRequest) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *CreateMountTargetRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateMountTargetRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *CreateMountTargetRequest) SetAccessGroupName(v string) *CreateMountTargetRequest {
	s.AccessGroupName = &v
	return s
}

func (s *CreateMountTargetRequest) SetDryRun(v bool) *CreateMountTargetRequest {
	s.DryRun = &v
	return s
}

func (s *CreateMountTargetRequest) SetEnableIpv6(v bool) *CreateMountTargetRequest {
	s.EnableIpv6 = &v
	return s
}

func (s *CreateMountTargetRequest) SetFileSystemId(v string) *CreateMountTargetRequest {
	s.FileSystemId = &v
	return s
}

func (s *CreateMountTargetRequest) SetNetworkType(v string) *CreateMountTargetRequest {
	s.NetworkType = &v
	return s
}

func (s *CreateMountTargetRequest) SetSecurityGroupId(v string) *CreateMountTargetRequest {
	s.SecurityGroupId = &v
	return s
}

func (s *CreateMountTargetRequest) SetVSwitchId(v string) *CreateMountTargetRequest {
	s.VSwitchId = &v
	return s
}

func (s *CreateMountTargetRequest) SetVpcId(v string) *CreateMountTargetRequest {
	s.VpcId = &v
	return s
}

func (s *CreateMountTargetRequest) Validate() error {
	return dara.Validate(s)
}
