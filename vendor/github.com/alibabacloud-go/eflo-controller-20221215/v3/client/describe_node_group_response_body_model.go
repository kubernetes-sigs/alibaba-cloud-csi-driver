// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeNodeGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAz(v string) *DescribeNodeGroupResponseBody
	GetAz() *string
	SetClusterId(v string) *DescribeNodeGroupResponseBody
	GetClusterId() *string
	SetClusterName(v string) *DescribeNodeGroupResponseBody
	GetClusterName() *string
	SetCreateTime(v string) *DescribeNodeGroupResponseBody
	GetCreateTime() *string
	SetFileSystemMountEnabled(v bool) *DescribeNodeGroupResponseBody
	GetFileSystemMountEnabled() *bool
	SetImageId(v string) *DescribeNodeGroupResponseBody
	GetImageId() *string
	SetImageName(v string) *DescribeNodeGroupResponseBody
	GetImageName() *string
	SetKeyPairName(v string) *DescribeNodeGroupResponseBody
	GetKeyPairName() *string
	SetLoginType(v string) *DescribeNodeGroupResponseBody
	GetLoginType() *string
	SetMachineType(v string) *DescribeNodeGroupResponseBody
	GetMachineType() *string
	SetNodeCount(v string) *DescribeNodeGroupResponseBody
	GetNodeCount() *string
	SetNodeGroupDescription(v string) *DescribeNodeGroupResponseBody
	GetNodeGroupDescription() *string
	SetNodeGroupId(v string) *DescribeNodeGroupResponseBody
	GetNodeGroupId() *string
	SetNodeGroupName(v string) *DescribeNodeGroupResponseBody
	GetNodeGroupName() *string
	SetRamRoleName(v string) *DescribeNodeGroupResponseBody
	GetRamRoleName() *string
	SetRequestId(v string) *DescribeNodeGroupResponseBody
	GetRequestId() *string
	SetSystemDisk(v *DescribeNodeGroupResponseBodySystemDisk) *DescribeNodeGroupResponseBody
	GetSystemDisk() *DescribeNodeGroupResponseBodySystemDisk
	SetUpdateTime(v string) *DescribeNodeGroupResponseBody
	GetUpdateTime() *string
	SetUserData(v string) *DescribeNodeGroupResponseBody
	GetUserData() *string
	SetVirtualGpuEnabled(v bool) *DescribeNodeGroupResponseBody
	GetVirtualGpuEnabled() *bool
}

type DescribeNodeGroupResponseBody struct {
	// The zone.
	//
	// example:
	//
	// cn-wulanchabu-a
	Az *string `json:"Az,omitempty" xml:"Az,omitempty"`
	// The ID of the cluster.
	//
	// example:
	//
	// i111987311754895199538
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The name of the cluster.
	//
	// example:
	//
	// aliyun-basic-cluster
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The creation time in ISO 8601 format.
	//
	// example:
	//
	// 2025-07-07T17:19:42.980000
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// Specifies whether file storage mounting is supported.
	//
	// example:
	//
	// True
	FileSystemMountEnabled *bool `json:"FileSystemMountEnabled,omitempty" xml:"FileSystemMountEnabled,omitempty"`
	// The ID of the image.
	//
	// example:
	//
	// i190720111752146430748
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The image name.
	//
	// example:
	//
	// Alinux3_x86_5.10.134-16.3_NV_RunC_D3_E3C7_570.133.20_V1.0_250428
	ImageName *string `json:"ImageName,omitempty" xml:"ImageName,omitempty"`
	// The name of the key pair.
	//
	// example:
	//
	// k8s-key
	KeyPairName *string `json:"KeyPairName,omitempty" xml:"KeyPairName,omitempty"`
	// Valid values:
	//
	// - password: The current group supports only password logon.
	//
	// - keypair: The current group supports only key pair logon.
	//
	// - both: The current group supports both password and key pair logon.
	//
	// If this parameter is empty, no logon method is configured for the group.
	//
	// example:
	//
	// password
	LoginType *string `json:"LoginType,omitempty" xml:"LoginType,omitempty"`
	// The machine type.
	//
	// example:
	//
	// efg2.NH2cn
	MachineType *string `json:"MachineType,omitempty" xml:"MachineType,omitempty"`
	// The number of nodes.
	//
	// example:
	//
	// 1
	NodeCount *string `json:"NodeCount,omitempty" xml:"NodeCount,omitempty"`
	// The description of the node group.
	//
	// example:
	//
	// lingjun alinux node group
	NodeGroupDescription *string `json:"NodeGroupDescription,omitempty" xml:"NodeGroupDescription,omitempty"`
	// The ID of the node group.
	//
	// example:
	//
	// i120982301752461697971
	NodeGroupId *string `json:"NodeGroupId,omitempty" xml:"NodeGroupId,omitempty"`
	// The name of the node group.
	//
	// example:
	//
	// test-ack
	NodeGroupName *string `json:"NodeGroupName,omitempty" xml:"NodeGroupName,omitempty"`
	// The name of the RAM role for the node. You can call the ListRoles operation of RAM to query the RAM roles that you have created.
	//
	// example:
	//
	// xianwen-test-ram-role
	RamRoleName *string `json:"RamRoleName,omitempty" xml:"RamRoleName,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 83896080-59E3-5775-BDDC-8084691C3D96
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The system cloud disk information.
	SystemDisk *DescribeNodeGroupResponseBodySystemDisk `json:"SystemDisk,omitempty" xml:"SystemDisk,omitempty" type:"Struct"`
	// The update time in ISO 8601 format.
	//
	// example:
	//
	// 2025-08-20T11:18:11.164000
	UpdateTime *string `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
	// The user-defined script.
	//
	// example:
	//
	// #!/bin/bash
	//
	// uptime
	//
	// echo "aaaaaaa" >> /tmp/tttest.sh
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
	// Specifies whether GPU virtualization and partitioning are supported.
	//
	// example:
	//
	// False
	VirtualGpuEnabled *bool `json:"VirtualGpuEnabled,omitempty" xml:"VirtualGpuEnabled,omitempty"`
}

func (s DescribeNodeGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeNodeGroupResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeNodeGroupResponseBody) GetAz() *string {
	return s.Az
}

func (s *DescribeNodeGroupResponseBody) GetClusterId() *string {
	return s.ClusterId
}

func (s *DescribeNodeGroupResponseBody) GetClusterName() *string {
	return s.ClusterName
}

func (s *DescribeNodeGroupResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeNodeGroupResponseBody) GetFileSystemMountEnabled() *bool {
	return s.FileSystemMountEnabled
}

func (s *DescribeNodeGroupResponseBody) GetImageId() *string {
	return s.ImageId
}

func (s *DescribeNodeGroupResponseBody) GetImageName() *string {
	return s.ImageName
}

func (s *DescribeNodeGroupResponseBody) GetKeyPairName() *string {
	return s.KeyPairName
}

func (s *DescribeNodeGroupResponseBody) GetLoginType() *string {
	return s.LoginType
}

func (s *DescribeNodeGroupResponseBody) GetMachineType() *string {
	return s.MachineType
}

func (s *DescribeNodeGroupResponseBody) GetNodeCount() *string {
	return s.NodeCount
}

func (s *DescribeNodeGroupResponseBody) GetNodeGroupDescription() *string {
	return s.NodeGroupDescription
}

func (s *DescribeNodeGroupResponseBody) GetNodeGroupId() *string {
	return s.NodeGroupId
}

func (s *DescribeNodeGroupResponseBody) GetNodeGroupName() *string {
	return s.NodeGroupName
}

func (s *DescribeNodeGroupResponseBody) GetRamRoleName() *string {
	return s.RamRoleName
}

func (s *DescribeNodeGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeNodeGroupResponseBody) GetSystemDisk() *DescribeNodeGroupResponseBodySystemDisk {
	return s.SystemDisk
}

func (s *DescribeNodeGroupResponseBody) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *DescribeNodeGroupResponseBody) GetUserData() *string {
	return s.UserData
}

func (s *DescribeNodeGroupResponseBody) GetVirtualGpuEnabled() *bool {
	return s.VirtualGpuEnabled
}

func (s *DescribeNodeGroupResponseBody) SetAz(v string) *DescribeNodeGroupResponseBody {
	s.Az = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetClusterId(v string) *DescribeNodeGroupResponseBody {
	s.ClusterId = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetClusterName(v string) *DescribeNodeGroupResponseBody {
	s.ClusterName = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetCreateTime(v string) *DescribeNodeGroupResponseBody {
	s.CreateTime = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetFileSystemMountEnabled(v bool) *DescribeNodeGroupResponseBody {
	s.FileSystemMountEnabled = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetImageId(v string) *DescribeNodeGroupResponseBody {
	s.ImageId = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetImageName(v string) *DescribeNodeGroupResponseBody {
	s.ImageName = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetKeyPairName(v string) *DescribeNodeGroupResponseBody {
	s.KeyPairName = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetLoginType(v string) *DescribeNodeGroupResponseBody {
	s.LoginType = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetMachineType(v string) *DescribeNodeGroupResponseBody {
	s.MachineType = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetNodeCount(v string) *DescribeNodeGroupResponseBody {
	s.NodeCount = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetNodeGroupDescription(v string) *DescribeNodeGroupResponseBody {
	s.NodeGroupDescription = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetNodeGroupId(v string) *DescribeNodeGroupResponseBody {
	s.NodeGroupId = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetNodeGroupName(v string) *DescribeNodeGroupResponseBody {
	s.NodeGroupName = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetRamRoleName(v string) *DescribeNodeGroupResponseBody {
	s.RamRoleName = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetRequestId(v string) *DescribeNodeGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetSystemDisk(v *DescribeNodeGroupResponseBodySystemDisk) *DescribeNodeGroupResponseBody {
	s.SystemDisk = v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetUpdateTime(v string) *DescribeNodeGroupResponseBody {
	s.UpdateTime = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetUserData(v string) *DescribeNodeGroupResponseBody {
	s.UserData = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) SetVirtualGpuEnabled(v bool) *DescribeNodeGroupResponseBody {
	s.VirtualGpuEnabled = &v
	return s
}

func (s *DescribeNodeGroupResponseBody) Validate() error {
	if s.SystemDisk != nil {
		if err := s.SystemDisk.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeNodeGroupResponseBodySystemDisk struct {
	// The category of the cloud disk.
	//
	// example:
	//
	// system
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// Specifies whether the system cloud disk is encrypted. Valid values:
	//
	// - true: The system cloud disk is encrypted.
	//
	// - false: The system cloud disk is not encrypted.
	//
	// Default value: false.
	//
	//
	// 	Notice: When you use a shared encrypted image to create a cloud disk based on an encrypted snapshot, you must set the Encrypted request parameter to true for the cloud disk. This ensures that the created cloud disk uses the key of the account that the image is shared with.</notice>
	//
	// > You cannot encrypt the system cloud disk when you create an instance in Hong Kong (China) Zone D or Singapore Zone A.
	//
	// example:
	//
	// false
	Encrypted *bool `json:"Encrypted,omitempty" xml:"Encrypted,omitempty"`
	// The KMS key ID for the system cloud disk.
	//
	// If the Encrypted parameter is set to true but KMSKeyId is not specified, the default key is used for encryption, and the KMSKeyId value is returned after the instance is created.
	//
	// - If the cloud disk is created from a non-shared encrypted snapshot, the encryption key used for the snapshot is used by default.
	//
	// - If the cloud disk is created from a shared encrypted snapshot, the service key is used by default.
	//
	// - If the cloud disk is created in a region where account-level default encryption for Block Storage is enabled, the specified account-level key is used by default.
	//
	// - In other cases, the service key is used by default.
	//
	// example:
	//
	// 2d504554-333a-47c8-8d98-de36a23a1a4f
	KMSKeyId *string `json:"KMSKeyId,omitempty" xml:"KMSKeyId,omitempty"`
	// The performance level of the ESSD used as the system cloud disk. Valid values:
	//
	// - PL0: A single disk can deliver up to 10,000 random read/write IOPS.
	//
	// - PL1: A single disk can deliver up to 50,000 random read/write IOPS.
	//
	// example:
	//
	// PL0
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	// The size of the system cloud disk. Unit: GiB. Valid values:
	//
	// - Basic cloud disk: 20 to 500.
	//
	// - ESSD:
	//
	//   - PL0: 1 to 2048.
	//
	//   - PL1: 20 to 2048.
	//
	//   - PL2: 461 to 2048.
	//
	//   - PL3: 1261 to 2048.
	//
	// - ESSD AutoPL cloud disk: 1 to 2048.
	//
	// - Other cloud disk types: 20 to 2048.
	//
	// Default value: max{20, the size of the image specified by the ImageId parameter}.
	//
	// example:
	//
	// 1024
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s DescribeNodeGroupResponseBodySystemDisk) String() string {
	return dara.Prettify(s)
}

func (s DescribeNodeGroupResponseBodySystemDisk) GoString() string {
	return s.String()
}

func (s *DescribeNodeGroupResponseBodySystemDisk) GetCategory() *string {
	return s.Category
}

func (s *DescribeNodeGroupResponseBodySystemDisk) GetEncrypted() *bool {
	return s.Encrypted
}

func (s *DescribeNodeGroupResponseBodySystemDisk) GetKMSKeyId() *string {
	return s.KMSKeyId
}

func (s *DescribeNodeGroupResponseBodySystemDisk) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *DescribeNodeGroupResponseBodySystemDisk) GetSize() *int32 {
	return s.Size
}

func (s *DescribeNodeGroupResponseBodySystemDisk) SetCategory(v string) *DescribeNodeGroupResponseBodySystemDisk {
	s.Category = &v
	return s
}

func (s *DescribeNodeGroupResponseBodySystemDisk) SetEncrypted(v bool) *DescribeNodeGroupResponseBodySystemDisk {
	s.Encrypted = &v
	return s
}

func (s *DescribeNodeGroupResponseBodySystemDisk) SetKMSKeyId(v string) *DescribeNodeGroupResponseBodySystemDisk {
	s.KMSKeyId = &v
	return s
}

func (s *DescribeNodeGroupResponseBodySystemDisk) SetPerformanceLevel(v string) *DescribeNodeGroupResponseBodySystemDisk {
	s.PerformanceLevel = &v
	return s
}

func (s *DescribeNodeGroupResponseBodySystemDisk) SetSize(v int32) *DescribeNodeGroupResponseBodySystemDisk {
	s.Size = &v
	return s
}

func (s *DescribeNodeGroupResponseBodySystemDisk) Validate() error {
	return dara.Validate(s)
}
