// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNodeGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileSystemMountEnabled(v bool) *UpdateNodeGroupRequest
	GetFileSystemMountEnabled() *bool
	SetImageId(v string) *UpdateNodeGroupRequest
	GetImageId() *string
	SetKeyPairName(v string) *UpdateNodeGroupRequest
	GetKeyPairName() *string
	SetLoginPassword(v string) *UpdateNodeGroupRequest
	GetLoginPassword() *string
	SetNewNodeGroupName(v string) *UpdateNodeGroupRequest
	GetNewNodeGroupName() *string
	SetNodeGroupId(v string) *UpdateNodeGroupRequest
	GetNodeGroupId() *string
	SetRamRoleName(v string) *UpdateNodeGroupRequest
	GetRamRoleName() *string
	SetSystemDisk(v *UpdateNodeGroupRequestSystemDisk) *UpdateNodeGroupRequest
	GetSystemDisk() *UpdateNodeGroupRequestSystemDisk
	SetUserData(v string) *UpdateNodeGroupRequest
	GetUserData() *string
}

type UpdateNodeGroupRequest struct {
	// Specifies whether file storage mounting is supported.
	//
	// example:
	//
	// True
	FileSystemMountEnabled *bool `json:"FileSystemMountEnabled,omitempty" xml:"FileSystemMountEnabled,omitempty"`
	// The ID of the default image for the node group. If you do not specify this parameter, the image remains unchanged.
	//
	// example:
	//
	// i1232142432432
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The name of the key pair.
	//
	// example:
	//
	// test
	KeyPairName *string `json:"KeyPairName,omitempty" xml:"KeyPairName,omitempty"`
	// The logon password for the machines in the node group.
	//
	// example:
	//
	// Password
	LoginPassword *string `json:"LoginPassword,omitempty" xml:"LoginPassword,omitempty"`
	// The name of the node group.
	//
	// example:
	//
	// test-update
	NewNodeGroupName *string `json:"NewNodeGroupName,omitempty" xml:"NewNodeGroupName,omitempty"`
	// The ID of the node group.
	//
	// example:
	//
	// i120021051733814190732
	NodeGroupId *string `json:"NodeGroupId,omitempty" xml:"NodeGroupId,omitempty"`
	// The name of the RAM role for the node. You can call the ListRoles operation of Resource Access Management (RAM) to query the RAM roles that you have created. The trusted entity of the specified role must be Lingjun AI Computing Service.
	//
	// <warning>Submitting an empty string "" clears the RAM role of the node group.</warning>
	//
	// example:
	//
	// xianwen-test-ram-role
	RamRoleName *string `json:"RamRoleName,omitempty" xml:"RamRoleName,omitempty"`
	// The configuration of the system cloud disk.
	SystemDisk *UpdateNodeGroupRequestSystemDisk `json:"SystemDisk,omitempty" xml:"SystemDisk,omitempty" type:"Struct"`
	// The custom executable shell script. The script must be Base64-encoded. The maximum size of the raw data is 16 KB.
	//
	// example:
	//
	// ZWNobyBoZWxsbyBlY3Mh
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s UpdateNodeGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateNodeGroupRequest) GoString() string {
	return s.String()
}

func (s *UpdateNodeGroupRequest) GetFileSystemMountEnabled() *bool {
	return s.FileSystemMountEnabled
}

func (s *UpdateNodeGroupRequest) GetImageId() *string {
	return s.ImageId
}

func (s *UpdateNodeGroupRequest) GetKeyPairName() *string {
	return s.KeyPairName
}

func (s *UpdateNodeGroupRequest) GetLoginPassword() *string {
	return s.LoginPassword
}

func (s *UpdateNodeGroupRequest) GetNewNodeGroupName() *string {
	return s.NewNodeGroupName
}

func (s *UpdateNodeGroupRequest) GetNodeGroupId() *string {
	return s.NodeGroupId
}

func (s *UpdateNodeGroupRequest) GetRamRoleName() *string {
	return s.RamRoleName
}

func (s *UpdateNodeGroupRequest) GetSystemDisk() *UpdateNodeGroupRequestSystemDisk {
	return s.SystemDisk
}

func (s *UpdateNodeGroupRequest) GetUserData() *string {
	return s.UserData
}

func (s *UpdateNodeGroupRequest) SetFileSystemMountEnabled(v bool) *UpdateNodeGroupRequest {
	s.FileSystemMountEnabled = &v
	return s
}

func (s *UpdateNodeGroupRequest) SetImageId(v string) *UpdateNodeGroupRequest {
	s.ImageId = &v
	return s
}

func (s *UpdateNodeGroupRequest) SetKeyPairName(v string) *UpdateNodeGroupRequest {
	s.KeyPairName = &v
	return s
}

func (s *UpdateNodeGroupRequest) SetLoginPassword(v string) *UpdateNodeGroupRequest {
	s.LoginPassword = &v
	return s
}

func (s *UpdateNodeGroupRequest) SetNewNodeGroupName(v string) *UpdateNodeGroupRequest {
	s.NewNodeGroupName = &v
	return s
}

func (s *UpdateNodeGroupRequest) SetNodeGroupId(v string) *UpdateNodeGroupRequest {
	s.NodeGroupId = &v
	return s
}

func (s *UpdateNodeGroupRequest) SetRamRoleName(v string) *UpdateNodeGroupRequest {
	s.RamRoleName = &v
	return s
}

func (s *UpdateNodeGroupRequest) SetSystemDisk(v *UpdateNodeGroupRequestSystemDisk) *UpdateNodeGroupRequest {
	s.SystemDisk = v
	return s
}

func (s *UpdateNodeGroupRequest) SetUserData(v string) *UpdateNodeGroupRequest {
	s.UserData = &v
	return s
}

func (s *UpdateNodeGroupRequest) Validate() error {
	if s.SystemDisk != nil {
		if err := s.SystemDisk.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateNodeGroupRequestSystemDisk struct {
	// The type of the system cloud disk.
	//
	// example:
	//
	// cloud_essd
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// Specifies whether the system cloud disk is encrypted. Valid values:
	//
	// - true: Encrypted.
	//
	// - false: Not encrypted.
	//
	// Default value: false.
	//
	//
	// 	Notice: When you use a shared encrypted image to create a cloud disk based on an encrypted snapshot, you must set the Encrypted request parameter to true for the cloud disk to ensure that the created cloud disk uses the recipient\"s own key.
	//
	// > Encrypting the system cloud disk during instance creation is not supported in Hong Kong (China) Zone D or Singapore Zone A.
	//
	// example:
	//
	// false
	Encrypted *bool `json:"Encrypted,omitempty" xml:"Encrypted,omitempty"`
	// The KMS key ID for the system cloud disk.
	//
	// If the Encrypted Settings is true and KMSKeyId is not specified, the default key is used for encryption, and the KMSKeyId value is returned after the instance is created.
	//
	// - If the cloud disk is created from an unshared encrypted snapshot, the encryption key used for the snapshot is used by default.
	//
	// - If the cloud disk is created from a shared encrypted snapshot, the service key is used by default.
	//
	// - If the cloud disk is created in a region where account-level default encryption for Elastic Block Storage (EBS) is enabled, the specified account-level key is used by default.
	//
	// - In other cases, the service key is used by default.
	//
	// example:
	//
	// de1a73c4-9590-45da-8859-d39b5ec4751e
	KMSKeyId *string `json:"KMSKeyId,omitempty" xml:"KMSKeyId,omitempty"`
	// The performance level of the cloud disk.
	//
	// example:
	//
	// PL1
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	// The size of the cloud disk.
	//
	// example:
	//
	// 100
	Size *int64 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s UpdateNodeGroupRequestSystemDisk) String() string {
	return dara.Prettify(s)
}

func (s UpdateNodeGroupRequestSystemDisk) GoString() string {
	return s.String()
}

func (s *UpdateNodeGroupRequestSystemDisk) GetCategory() *string {
	return s.Category
}

func (s *UpdateNodeGroupRequestSystemDisk) GetEncrypted() *bool {
	return s.Encrypted
}

func (s *UpdateNodeGroupRequestSystemDisk) GetKMSKeyId() *string {
	return s.KMSKeyId
}

func (s *UpdateNodeGroupRequestSystemDisk) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *UpdateNodeGroupRequestSystemDisk) GetSize() *int64 {
	return s.Size
}

func (s *UpdateNodeGroupRequestSystemDisk) SetCategory(v string) *UpdateNodeGroupRequestSystemDisk {
	s.Category = &v
	return s
}

func (s *UpdateNodeGroupRequestSystemDisk) SetEncrypted(v bool) *UpdateNodeGroupRequestSystemDisk {
	s.Encrypted = &v
	return s
}

func (s *UpdateNodeGroupRequestSystemDisk) SetKMSKeyId(v string) *UpdateNodeGroupRequestSystemDisk {
	s.KMSKeyId = &v
	return s
}

func (s *UpdateNodeGroupRequestSystemDisk) SetPerformanceLevel(v string) *UpdateNodeGroupRequestSystemDisk {
	s.PerformanceLevel = &v
	return s
}

func (s *UpdateNodeGroupRequestSystemDisk) SetSize(v int64) *UpdateNodeGroupRequestSystemDisk {
	s.Size = &v
	return s
}

func (s *UpdateNodeGroupRequestSystemDisk) Validate() error {
	return dara.Validate(s)
}
