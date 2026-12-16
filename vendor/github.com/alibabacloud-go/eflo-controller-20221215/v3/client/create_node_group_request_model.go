// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNodeGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *CreateNodeGroupRequest
	GetClusterId() *string
	SetNodeGroup(v *CreateNodeGroupRequestNodeGroup) *CreateNodeGroupRequest
	GetNodeGroup() *CreateNodeGroupRequestNodeGroup
	SetNodeUnit(v map[string]interface{}) *CreateNodeGroupRequest
	GetNodeUnit() map[string]interface{}
}

type CreateNodeGroupRequest struct {
	// The cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// i118191731740041623425
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The node ID.
	//
	// This parameter is required.
	NodeGroup *CreateNodeGroupRequestNodeGroup `json:"NodeGroup,omitempty" xml:"NodeGroup,omitempty" type:"Struct"`
	// The node information.
	//
	// example:
	//
	// {"NodeUnitId":"3c2999a8-2b95-4409-93c5-ad3985fc5c9f","ResourceGroupId":"","MaxNodes":0,"NodeUnitName":"asi_cn-serverless-sale_e01-lingjun-psale"}
	NodeUnit map[string]interface{} `json:"NodeUnit,omitempty" xml:"NodeUnit,omitempty"`
}

func (s CreateNodeGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateNodeGroupRequest) GoString() string {
	return s.String()
}

func (s *CreateNodeGroupRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *CreateNodeGroupRequest) GetNodeGroup() *CreateNodeGroupRequestNodeGroup {
	return s.NodeGroup
}

func (s *CreateNodeGroupRequest) GetNodeUnit() map[string]interface{} {
	return s.NodeUnit
}

func (s *CreateNodeGroupRequest) SetClusterId(v string) *CreateNodeGroupRequest {
	s.ClusterId = &v
	return s
}

func (s *CreateNodeGroupRequest) SetNodeGroup(v *CreateNodeGroupRequestNodeGroup) *CreateNodeGroupRequest {
	s.NodeGroup = v
	return s
}

func (s *CreateNodeGroupRequest) SetNodeUnit(v map[string]interface{}) *CreateNodeGroupRequest {
	s.NodeUnit = v
	return s
}

func (s *CreateNodeGroupRequest) Validate() error {
	if s.NodeGroup != nil {
		if err := s.NodeGroup.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateNodeGroupRequestNodeGroup struct {
	// The zone.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-wulanchabu-b
	Az *string `json:"Az,omitempty" xml:"Az,omitempty"`
	// Specifies whether file storage mounting is supported.
	//
	// example:
	//
	// false
	FileSystemMountEnabled *bool `json:"FileSystemMountEnabled,omitempty" xml:"FileSystemMountEnabled,omitempty"`
	// The image ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// i191887641687336652616
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The name of the key pair. You must specify at least one of LoginPassword and KeyPairName. If neither is specified, the API returns InvalidParameter.
	//
	// example:
	//
	// test-keypair
	KeyPairName *string `json:"KeyPairName,omitempty" xml:"KeyPairName,omitempty"`
	// The logon password. You must specify at least one of LoginPassword and KeyPairName. If neither is specified, the API returns InvalidParameter.
	//
	// example:
	//
	// test-LoginPassword
	LoginPassword *string `json:"LoginPassword,omitempty" xml:"LoginPassword,omitempty"`
	// The instance type.
	//
	// This parameter is required.
	//
	// example:
	//
	// mock-machine-type3
	MachineType *string `json:"MachineType,omitempty" xml:"MachineType,omitempty"`
	// The description of the node group.
	//
	// example:
	//
	// Node group description
	NodeGroupDescription *string `json:"NodeGroupDescription,omitempty" xml:"NodeGroupDescription,omitempty"`
	// The name of the node group.
	//
	// This parameter is required.
	//
	// example:
	//
	// PAI-LINGJUN
	NodeGroupName *string `json:"NodeGroupName,omitempty" xml:"NodeGroupName,omitempty"`
	// The name of the RAM role for the node. You can call the ListRoles operation of RAM to query the RAM roles that you have created. The trusted entity of the specified role must be Lingjun AI Computing Service. Note: You cannot clear an existing role.
	//
	// example:
	//
	// xianwen-test-ram-role
	RamRoleName *string `json:"RamRoleName,omitempty" xml:"RamRoleName,omitempty"`
	// The system cloud disk configuration of the node.
	SystemDisk *CreateNodeGroupRequestNodeGroupSystemDisk `json:"SystemDisk,omitempty" xml:"SystemDisk,omitempty" type:"Struct"`
	// The custom executable shell script. The script must be Base64-encoded. The maximum size of the raw data is 16 KB.
	//
	// example:
	//
	// ZWNobyBoZWxsbyBlY3Mh
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
	// Specifies whether to enable vGPU splitting.
	//
	// example:
	//
	// false
	VirtualGpuEnabled *bool `json:"VirtualGpuEnabled,omitempty" xml:"VirtualGpuEnabled,omitempty"`
}

func (s CreateNodeGroupRequestNodeGroup) String() string {
	return dara.Prettify(s)
}

func (s CreateNodeGroupRequestNodeGroup) GoString() string {
	return s.String()
}

func (s *CreateNodeGroupRequestNodeGroup) GetAz() *string {
	return s.Az
}

func (s *CreateNodeGroupRequestNodeGroup) GetFileSystemMountEnabled() *bool {
	return s.FileSystemMountEnabled
}

func (s *CreateNodeGroupRequestNodeGroup) GetImageId() *string {
	return s.ImageId
}

func (s *CreateNodeGroupRequestNodeGroup) GetKeyPairName() *string {
	return s.KeyPairName
}

func (s *CreateNodeGroupRequestNodeGroup) GetLoginPassword() *string {
	return s.LoginPassword
}

func (s *CreateNodeGroupRequestNodeGroup) GetMachineType() *string {
	return s.MachineType
}

func (s *CreateNodeGroupRequestNodeGroup) GetNodeGroupDescription() *string {
	return s.NodeGroupDescription
}

func (s *CreateNodeGroupRequestNodeGroup) GetNodeGroupName() *string {
	return s.NodeGroupName
}

func (s *CreateNodeGroupRequestNodeGroup) GetRamRoleName() *string {
	return s.RamRoleName
}

func (s *CreateNodeGroupRequestNodeGroup) GetSystemDisk() *CreateNodeGroupRequestNodeGroupSystemDisk {
	return s.SystemDisk
}

func (s *CreateNodeGroupRequestNodeGroup) GetUserData() *string {
	return s.UserData
}

func (s *CreateNodeGroupRequestNodeGroup) GetVirtualGpuEnabled() *bool {
	return s.VirtualGpuEnabled
}

func (s *CreateNodeGroupRequestNodeGroup) SetAz(v string) *CreateNodeGroupRequestNodeGroup {
	s.Az = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetFileSystemMountEnabled(v bool) *CreateNodeGroupRequestNodeGroup {
	s.FileSystemMountEnabled = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetImageId(v string) *CreateNodeGroupRequestNodeGroup {
	s.ImageId = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetKeyPairName(v string) *CreateNodeGroupRequestNodeGroup {
	s.KeyPairName = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetLoginPassword(v string) *CreateNodeGroupRequestNodeGroup {
	s.LoginPassword = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetMachineType(v string) *CreateNodeGroupRequestNodeGroup {
	s.MachineType = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetNodeGroupDescription(v string) *CreateNodeGroupRequestNodeGroup {
	s.NodeGroupDescription = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetNodeGroupName(v string) *CreateNodeGroupRequestNodeGroup {
	s.NodeGroupName = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetRamRoleName(v string) *CreateNodeGroupRequestNodeGroup {
	s.RamRoleName = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetSystemDisk(v *CreateNodeGroupRequestNodeGroupSystemDisk) *CreateNodeGroupRequestNodeGroup {
	s.SystemDisk = v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetUserData(v string) *CreateNodeGroupRequestNodeGroup {
	s.UserData = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) SetVirtualGpuEnabled(v bool) *CreateNodeGroupRequestNodeGroup {
	s.VirtualGpuEnabled = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroup) Validate() error {
	if s.SystemDisk != nil {
		if err := s.SystemDisk.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateNodeGroupRequestNodeGroupSystemDisk struct {
	// The cloud disk type. Valid values:
	//
	//  - cloud_essd: ESSD.
	//
	// example:
	//
	// clou_essd
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// Specifies whether to encrypt the system cloud disk. Valid values:
	//
	// - true: Encrypts the system cloud disk.
	//
	// - false: Does not encrypt the system cloud disk.
	//
	// Default value: false.
	//
	//
	// 	Notice: When you use a shared encrypted image to create a cloud disk based on an encrypted snapshot, you must set the Encrypted request parameter to true for the cloud disk to ensure that the created cloud disk uses the key of the account that receives the shared image.
	//
	// > System cloud disk encryption during instance creation is not supported in Hong Kong (China) Zone D and Singapore Zone A.
	//
	// example:
	//
	// false
	Encrypted *bool `json:"Encrypted,omitempty" xml:"Encrypted,omitempty"`
	// The KMS key ID corresponding to the system cloud disk.
	//
	// If Encrypted is set to true and KMSKeyId is not specified, the default key is used for encryption, and the KMSKeyId value is returned after the instance is created.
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
	// 2ae0a815-a877-4bce-b5ec-4becb8ab4d89
	KMSKeyId *string `json:"KMSKeyId,omitempty" xml:"KMSKeyId,omitempty"`
	// The performance level of the ESSD when used as the system cloud disk. Valid values:
	//
	// - PL0: Up to 10,000 random read/write IOPS per disk.
	//
	// - PL1: Up to 50,000 random read/write IOPS per disk.
	//
	// example:
	//
	// PL1
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	// The size of the system cloud disk. Unit: GB.
	//
	// example:
	//
	// 1000
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s CreateNodeGroupRequestNodeGroupSystemDisk) String() string {
	return dara.Prettify(s)
}

func (s CreateNodeGroupRequestNodeGroupSystemDisk) GoString() string {
	return s.String()
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) GetCategory() *string {
	return s.Category
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) GetEncrypted() *bool {
	return s.Encrypted
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) GetKMSKeyId() *string {
	return s.KMSKeyId
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) GetSize() *int32 {
	return s.Size
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) SetCategory(v string) *CreateNodeGroupRequestNodeGroupSystemDisk {
	s.Category = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) SetEncrypted(v bool) *CreateNodeGroupRequestNodeGroupSystemDisk {
	s.Encrypted = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) SetKMSKeyId(v string) *CreateNodeGroupRequestNodeGroupSystemDisk {
	s.KMSKeyId = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) SetPerformanceLevel(v string) *CreateNodeGroupRequestNodeGroupSystemDisk {
	s.PerformanceLevel = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) SetSize(v int32) *CreateNodeGroupRequestNodeGroupSystemDisk {
	s.Size = &v
	return s
}

func (s *CreateNodeGroupRequestNodeGroupSystemDisk) Validate() error {
	return dara.Validate(s)
}
