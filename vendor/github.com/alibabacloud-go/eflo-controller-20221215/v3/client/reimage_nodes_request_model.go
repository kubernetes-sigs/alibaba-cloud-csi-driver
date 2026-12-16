// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReimageNodesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *ReimageNodesRequest
	GetClusterId() *string
	SetIgnoreFailedNodeTasks(v bool) *ReimageNodesRequest
	GetIgnoreFailedNodeTasks() *bool
	SetNodes(v []*ReimageNodesRequestNodes) *ReimageNodesRequest
	GetNodes() []*ReimageNodesRequestNodes
	SetUserData(v string) *ReimageNodesRequest
	GetUserData() *string
}

type ReimageNodesRequest struct {
	// The cluster ID.
	//
	// example:
	//
	// i15dfa12e8f27c44f4a006c2c8bb
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// Specifies whether to skip failed nodes. Default value: false.
	//
	// example:
	//
	// false
	IgnoreFailedNodeTasks *bool `json:"IgnoreFailedNodeTasks,omitempty" xml:"IgnoreFailedNodeTasks,omitempty"`
	// The list of nodes. The node IDs must belong to created Lingjun nodes. You can obtain the node IDs by calling the ListClusterNodes or ListFreeNodes operation.
	Nodes []*ReimageNodesRequestNodes `json:"Nodes,omitempty" xml:"Nodes,omitempty" type:"Repeated"`
	// The custom executable shell script. The script must be Base64-encoded. The maximum size of the raw data is 16 KB.
	//
	// example:
	//
	// ZWNobyBoZWxsbyBlY3Mh
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s ReimageNodesRequest) String() string {
	return dara.Prettify(s)
}

func (s ReimageNodesRequest) GoString() string {
	return s.String()
}

func (s *ReimageNodesRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *ReimageNodesRequest) GetIgnoreFailedNodeTasks() *bool {
	return s.IgnoreFailedNodeTasks
}

func (s *ReimageNodesRequest) GetNodes() []*ReimageNodesRequestNodes {
	return s.Nodes
}

func (s *ReimageNodesRequest) GetUserData() *string {
	return s.UserData
}

func (s *ReimageNodesRequest) SetClusterId(v string) *ReimageNodesRequest {
	s.ClusterId = &v
	return s
}

func (s *ReimageNodesRequest) SetIgnoreFailedNodeTasks(v bool) *ReimageNodesRequest {
	s.IgnoreFailedNodeTasks = &v
	return s
}

func (s *ReimageNodesRequest) SetNodes(v []*ReimageNodesRequestNodes) *ReimageNodesRequest {
	s.Nodes = v
	return s
}

func (s *ReimageNodesRequest) SetUserData(v string) *ReimageNodesRequest {
	s.UserData = &v
	return s
}

func (s *ReimageNodesRequest) Validate() error {
	if s.Nodes != nil {
		for _, item := range s.Nodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ReimageNodesRequestNodes struct {
	// The hostname.
	//
	// example:
	//
	// 457db5ca-241d-11ed-9fd7-acde48001122
	Hostname *string `json:"Hostname,omitempty" xml:"Hostname,omitempty"`
	// The system image ID.
	//
	// example:
	//
	// m-8vbf8rpv2nn14y7oybjy
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The logon password.
	//
	// example:
	//
	// Demo****123!
	LoginPassword *string `json:"LoginPassword,omitempty" xml:"LoginPassword,omitempty"`
	// The node ID.
	//
	// example:
	//
	// e01-cn-zvp2tgykr0b
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The system cloud disk configuration.
	SystemDisk *ReimageNodesRequestNodesSystemDisk `json:"SystemDisk,omitempty" xml:"SystemDisk,omitempty" type:"Struct"`
}

func (s ReimageNodesRequestNodes) String() string {
	return dara.Prettify(s)
}

func (s ReimageNodesRequestNodes) GoString() string {
	return s.String()
}

func (s *ReimageNodesRequestNodes) GetHostname() *string {
	return s.Hostname
}

func (s *ReimageNodesRequestNodes) GetImageId() *string {
	return s.ImageId
}

func (s *ReimageNodesRequestNodes) GetLoginPassword() *string {
	return s.LoginPassword
}

func (s *ReimageNodesRequestNodes) GetNodeId() *string {
	return s.NodeId
}

func (s *ReimageNodesRequestNodes) GetSystemDisk() *ReimageNodesRequestNodesSystemDisk {
	return s.SystemDisk
}

func (s *ReimageNodesRequestNodes) SetHostname(v string) *ReimageNodesRequestNodes {
	s.Hostname = &v
	return s
}

func (s *ReimageNodesRequestNodes) SetImageId(v string) *ReimageNodesRequestNodes {
	s.ImageId = &v
	return s
}

func (s *ReimageNodesRequestNodes) SetLoginPassword(v string) *ReimageNodesRequestNodes {
	s.LoginPassword = &v
	return s
}

func (s *ReimageNodesRequestNodes) SetNodeId(v string) *ReimageNodesRequestNodes {
	s.NodeId = &v
	return s
}

func (s *ReimageNodesRequestNodes) SetSystemDisk(v *ReimageNodesRequestNodesSystemDisk) *ReimageNodesRequestNodes {
	s.SystemDisk = v
	return s
}

func (s *ReimageNodesRequestNodes) Validate() error {
	if s.SystemDisk != nil {
		if err := s.SystemDisk.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ReimageNodesRequestNodesSystemDisk struct {
	// The disk category.
	//
	// example:
	//
	// cloud_essd
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// Specifies whether to encrypt the system cloud disk. Valid values:
	//
	// - true: Encrypts the system cloud disk.
	//
	// - false: Does not encrypt the system cloud disk.
	//
	// Default value: false.
	//
	// 	Notice: When you use a shared encrypted image to create a cloud disk based on an encrypted snapshot, you must specify the request parameter Encrypted=true for the cloud disk. This ensures that the created cloud disk is encrypted by using the key of the shared image recipient.
	//
	// > System cloud disk encryption during instance creation is not supported in Hong Kong (China) zone D and Singapore zone A.
	//
	// example:
	//
	// false
	Encrypted *bool `json:"Encrypted,omitempty" xml:"Encrypted,omitempty"`
	// The KMS key ID of the system cloud disk.
	//
	// If Encrypted is set to true but KMSKeyId is not specified, the default key is used for encryption, and the KMSKeyId value is returned after the instance is created.
	//
	// - If the cloud disk is created from a non-shared encrypted snapshot, the encryption key used for the snapshot is used by default.
	//
	// - If the cloud disk is created from a shared encrypted snapshot, the service key is used by default.
	//
	// - If the cloud disk is created in a region where account-level default encryption for block storage is enabled, the specified account-level key is used by default.
	//
	// - In other cases, the service key is used by default.
	//
	// example:
	//
	// 5b21a1c4-e2e8-43b2-a982-720fa9e6b9d7
	KMSKeyId *string `json:"KMSKeyId,omitempty" xml:"KMSKeyId,omitempty"`
	// The performance level.
	//
	// example:
	//
	// PL0
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	// The size of the cloud disk.
	//
	// example:
	//
	// 100
	Size *int64 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s ReimageNodesRequestNodesSystemDisk) String() string {
	return dara.Prettify(s)
}

func (s ReimageNodesRequestNodesSystemDisk) GoString() string {
	return s.String()
}

func (s *ReimageNodesRequestNodesSystemDisk) GetCategory() *string {
	return s.Category
}

func (s *ReimageNodesRequestNodesSystemDisk) GetEncrypted() *bool {
	return s.Encrypted
}

func (s *ReimageNodesRequestNodesSystemDisk) GetKMSKeyId() *string {
	return s.KMSKeyId
}

func (s *ReimageNodesRequestNodesSystemDisk) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *ReimageNodesRequestNodesSystemDisk) GetSize() *int64 {
	return s.Size
}

func (s *ReimageNodesRequestNodesSystemDisk) SetCategory(v string) *ReimageNodesRequestNodesSystemDisk {
	s.Category = &v
	return s
}

func (s *ReimageNodesRequestNodesSystemDisk) SetEncrypted(v bool) *ReimageNodesRequestNodesSystemDisk {
	s.Encrypted = &v
	return s
}

func (s *ReimageNodesRequestNodesSystemDisk) SetKMSKeyId(v string) *ReimageNodesRequestNodesSystemDisk {
	s.KMSKeyId = &v
	return s
}

func (s *ReimageNodesRequestNodesSystemDisk) SetPerformanceLevel(v string) *ReimageNodesRequestNodesSystemDisk {
	s.PerformanceLevel = &v
	return s
}

func (s *ReimageNodesRequestNodesSystemDisk) SetSize(v int64) *ReimageNodesRequestNodesSystemDisk {
	s.Size = &v
	return s
}

func (s *ReimageNodesRequestNodesSystemDisk) Validate() error {
	return dara.Validate(s)
}
