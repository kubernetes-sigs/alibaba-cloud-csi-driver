// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeHyperNodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *DescribeHyperNodeResponseBody
	GetClusterId() *string
	SetClusterName(v string) *DescribeHyperNodeResponseBody
	GetClusterName() *string
	SetCreateTime(v string) *DescribeHyperNodeResponseBody
	GetCreateTime() *string
	SetExpireTime(v string) *DescribeHyperNodeResponseBody
	GetExpireTime() *string
	SetFileSystemMountEnabled(v bool) *DescribeHyperNodeResponseBody
	GetFileSystemMountEnabled() *bool
	SetHostname(v string) *DescribeHyperNodeResponseBody
	GetHostname() *string
	SetHpnZone(v string) *DescribeHyperNodeResponseBody
	GetHpnZone() *string
	SetHyperNodeId(v string) *DescribeHyperNodeResponseBody
	GetHyperNodeId() *string
	SetMachineType(v string) *DescribeHyperNodeResponseBody
	GetMachineType() *string
	SetNodeGroupId(v string) *DescribeHyperNodeResponseBody
	GetNodeGroupId() *string
	SetNodeGroupName(v string) *DescribeHyperNodeResponseBody
	GetNodeGroupName() *string
	SetNodes(v []*DescribeHyperNodeResponseBodyNodes) *DescribeHyperNodeResponseBody
	GetNodes() []*DescribeHyperNodeResponseBodyNodes
	SetOperatingState(v string) *DescribeHyperNodeResponseBody
	GetOperatingState() *string
	SetRequestId(v string) *DescribeHyperNodeResponseBody
	GetRequestId() *string
	SetResourceGroupId(v string) *DescribeHyperNodeResponseBody
	GetResourceGroupId() *string
	SetStatus(v string) *DescribeHyperNodeResponseBody
	GetStatus() *string
	SetZoneId(v string) *DescribeHyperNodeResponseBody
	GetZoneId() *string
}

type DescribeHyperNodeResponseBody struct {
	// The ID of the cluster.
	//
	// example:
	//
	// i119982311660892626523
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The name of the cluster.
	//
	// example:
	//
	// Standard_Cluster
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The creation time in ISO 8601 format. The Z in the example indicates UTC.
	//
	// example:
	//
	// 2022-11-30T02:00:00.852Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The expiration time in ISO 8601 format.
	//
	// example:
	//
	// 2125-06-24T16:52:44.318000
	ExpireTime *string `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// Indicates whether file system mounting is supported.
	//
	// example:
	//
	// True
	FileSystemMountEnabled *bool `json:"FileSystemMountEnabled,omitempty" xml:"FileSystemMountEnabled,omitempty"`
	// The hostname.
	//
	// example:
	//
	// alywlcb-lingjun-gpu-0025
	Hostname *string `json:"Hostname,omitempty" xml:"Hostname,omitempty"`
	// The cluster number.
	//
	// example:
	//
	// A1
	HpnZone *string `json:"HpnZone,omitempty" xml:"HpnZone,omitempty"`
	// The ID of the supernode.
	//
	// example:
	//
	// e01-cn-zvp2tgykr08
	HyperNodeId *string `json:"HyperNodeId,omitempty" xml:"HyperNodeId,omitempty"`
	// The machine type.
	//
	// example:
	//
	// efg1.nvga1
	MachineType *string `json:"MachineType,omitempty" xml:"MachineType,omitempty"`
	// The ID of the node group.
	//
	// example:
	//
	// ng-ec3c96ff0aa4c60d
	NodeGroupId *string `json:"NodeGroupId,omitempty" xml:"NodeGroupId,omitempty"`
	// The name of the node group.
	//
	// example:
	//
	// lisan-nodegroup
	NodeGroupName *string `json:"NodeGroupName,omitempty" xml:"NodeGroupName,omitempty"`
	// The list of nodes.
	Nodes []*DescribeHyperNodeResponseBodyNodes `json:"Nodes,omitempty" xml:"Nodes,omitempty" type:"Repeated"`
	// The status of the supernode.
	//
	// example:
	//
	// Using
	OperatingState *string `json:"OperatingState,omitempty" xml:"OperatingState,omitempty"`
	// The request ID.
	//
	// example:
	//
	// D6058705-1C45-35C9-9461-02504897D4D0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmxno4vh5****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// Deprecated
	//
	// The status of the node.
	//
	// example:
	//
	// Operating
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-wulanchabu-c
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeHyperNodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeHyperNodeResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeHyperNodeResponseBody) GetClusterId() *string {
	return s.ClusterId
}

func (s *DescribeHyperNodeResponseBody) GetClusterName() *string {
	return s.ClusterName
}

func (s *DescribeHyperNodeResponseBody) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeHyperNodeResponseBody) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *DescribeHyperNodeResponseBody) GetFileSystemMountEnabled() *bool {
	return s.FileSystemMountEnabled
}

func (s *DescribeHyperNodeResponseBody) GetHostname() *string {
	return s.Hostname
}

func (s *DescribeHyperNodeResponseBody) GetHpnZone() *string {
	return s.HpnZone
}

func (s *DescribeHyperNodeResponseBody) GetHyperNodeId() *string {
	return s.HyperNodeId
}

func (s *DescribeHyperNodeResponseBody) GetMachineType() *string {
	return s.MachineType
}

func (s *DescribeHyperNodeResponseBody) GetNodeGroupId() *string {
	return s.NodeGroupId
}

func (s *DescribeHyperNodeResponseBody) GetNodeGroupName() *string {
	return s.NodeGroupName
}

func (s *DescribeHyperNodeResponseBody) GetNodes() []*DescribeHyperNodeResponseBodyNodes {
	return s.Nodes
}

func (s *DescribeHyperNodeResponseBody) GetOperatingState() *string {
	return s.OperatingState
}

func (s *DescribeHyperNodeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeHyperNodeResponseBody) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeHyperNodeResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DescribeHyperNodeResponseBody) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeHyperNodeResponseBody) SetClusterId(v string) *DescribeHyperNodeResponseBody {
	s.ClusterId = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetClusterName(v string) *DescribeHyperNodeResponseBody {
	s.ClusterName = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetCreateTime(v string) *DescribeHyperNodeResponseBody {
	s.CreateTime = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetExpireTime(v string) *DescribeHyperNodeResponseBody {
	s.ExpireTime = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetFileSystemMountEnabled(v bool) *DescribeHyperNodeResponseBody {
	s.FileSystemMountEnabled = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetHostname(v string) *DescribeHyperNodeResponseBody {
	s.Hostname = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetHpnZone(v string) *DescribeHyperNodeResponseBody {
	s.HpnZone = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetHyperNodeId(v string) *DescribeHyperNodeResponseBody {
	s.HyperNodeId = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetMachineType(v string) *DescribeHyperNodeResponseBody {
	s.MachineType = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetNodeGroupId(v string) *DescribeHyperNodeResponseBody {
	s.NodeGroupId = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetNodeGroupName(v string) *DescribeHyperNodeResponseBody {
	s.NodeGroupName = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetNodes(v []*DescribeHyperNodeResponseBodyNodes) *DescribeHyperNodeResponseBody {
	s.Nodes = v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetOperatingState(v string) *DescribeHyperNodeResponseBody {
	s.OperatingState = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetRequestId(v string) *DescribeHyperNodeResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetResourceGroupId(v string) *DescribeHyperNodeResponseBody {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetStatus(v string) *DescribeHyperNodeResponseBody {
	s.Status = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) SetZoneId(v string) *DescribeHyperNodeResponseBody {
	s.ZoneId = &v
	return s
}

func (s *DescribeHyperNodeResponseBody) Validate() error {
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

type DescribeHyperNodeResponseBodyNodes struct {
	// The cloud disk information.
	Disks []*DescribeHyperNodeResponseBodyNodesDisks `json:"Disks,omitempty" xml:"Disks,omitempty" type:"Repeated"`
	// The hostname.
	//
	// example:
	//
	// 457db5ca-241d-11ed-9fd7-acde48001122
	Hostname *string `json:"Hostname,omitempty" xml:"Hostname,omitempty"`
	// The ID of the image.
	//
	// example:
	//
	// i190297201669099844192
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The name of the image.
	//
	// example:
	//
	// Alinux3_x86_gu8xf_P_Host_D3_C7E3_550.127_Legacy_N_241230
	ImageName *string `json:"ImageName,omitempty" xml:"ImageName,omitempty"`
	// The network information.
	Networks *DescribeHyperNodeResponseBodyNodesNetworks `json:"Networks,omitempty" xml:"Networks,omitempty" type:"Struct"`
	// The ID of the node.
	//
	// example:
	//
	// e01-cn-zvp2tgykr0b
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The status of the node.
	//
	// example:
	//
	// Using
	OperatingState *string `json:"OperatingState,omitempty" xml:"OperatingState,omitempty"`
	// Deprecated
	//
	// The status.
	//
	// example:
	//
	// InProgress
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The user-defined script.
	//
	// example:
	//
	// #!/bin/bash
	//
	// uptime
	//
	// echo "aaaaaaa" >> /tmp/ttttttest.sh
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s DescribeHyperNodeResponseBodyNodes) String() string {
	return dara.Prettify(s)
}

func (s DescribeHyperNodeResponseBodyNodes) GoString() string {
	return s.String()
}

func (s *DescribeHyperNodeResponseBodyNodes) GetDisks() []*DescribeHyperNodeResponseBodyNodesDisks {
	return s.Disks
}

func (s *DescribeHyperNodeResponseBodyNodes) GetHostname() *string {
	return s.Hostname
}

func (s *DescribeHyperNodeResponseBodyNodes) GetImageId() *string {
	return s.ImageId
}

func (s *DescribeHyperNodeResponseBodyNodes) GetImageName() *string {
	return s.ImageName
}

func (s *DescribeHyperNodeResponseBodyNodes) GetNetworks() *DescribeHyperNodeResponseBodyNodesNetworks {
	return s.Networks
}

func (s *DescribeHyperNodeResponseBodyNodes) GetNodeId() *string {
	return s.NodeId
}

func (s *DescribeHyperNodeResponseBodyNodes) GetOperatingState() *string {
	return s.OperatingState
}

func (s *DescribeHyperNodeResponseBodyNodes) GetStatus() *string {
	return s.Status
}

func (s *DescribeHyperNodeResponseBodyNodes) GetUserData() *string {
	return s.UserData
}

func (s *DescribeHyperNodeResponseBodyNodes) SetDisks(v []*DescribeHyperNodeResponseBodyNodesDisks) *DescribeHyperNodeResponseBodyNodes {
	s.Disks = v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodes) SetHostname(v string) *DescribeHyperNodeResponseBodyNodes {
	s.Hostname = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodes) SetImageId(v string) *DescribeHyperNodeResponseBodyNodes {
	s.ImageId = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodes) SetImageName(v string) *DescribeHyperNodeResponseBodyNodes {
	s.ImageName = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodes) SetNetworks(v *DescribeHyperNodeResponseBodyNodesNetworks) *DescribeHyperNodeResponseBodyNodes {
	s.Networks = v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodes) SetNodeId(v string) *DescribeHyperNodeResponseBodyNodes {
	s.NodeId = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodes) SetOperatingState(v string) *DescribeHyperNodeResponseBodyNodes {
	s.OperatingState = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodes) SetStatus(v string) *DescribeHyperNodeResponseBodyNodes {
	s.Status = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodes) SetUserData(v string) *DescribeHyperNodeResponseBodyNodes {
	s.UserData = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodes) Validate() error {
	if s.Disks != nil {
		for _, item := range s.Disks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Networks != nil {
		if err := s.Networks.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeHyperNodeResponseBodyNodesDisks struct {
	// The data packet classification. Valid values:
	//
	// - **DOWNLINK_PACKET**: downlink packets
	//
	// - **UPLINK_PACKET**: uplink packets
	//
	// example:
	//
	// DOWNLINK_PACKET
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The ID of the cloud disk.
	//
	// example:
	//
	// d-bp1564bcc2306uui4zpk
	DiskId *string `json:"DiskId,omitempty" xml:"DiskId,omitempty"`
	// Indicates whether the system cloud disk is encrypted. Valid values:
	//
	// - true: The disk is encrypted.
	//
	// - false: The disk is not encrypted.
	//
	// Default value: false.
	//
	//
	// 	Notice: When you create a cloud disk from an encrypted snapshot by using a shared encrypted image, you must specify the request parameter Encrypted=true for the cloud disk to ensure that the created cloud disk is encrypted by using the recipient\"s key.
	//
	// > System cloud disk encryption during instance creation is not supported in Hong Kong (China) Zone D and Singapore Zone A.
	//
	// example:
	//
	// false
	Encrypted *bool `json:"Encrypted,omitempty" xml:"Encrypted,omitempty"`
	// The KMS key ID corresponding to the system cloud disk.
	//
	// If the Encrypted parameter is set to true and the KMSKeyId parameter is not specified, the default key is used for encryption, and the KMSKeyId value is returned after the instance is created.
	//
	// - If the cloud disk is created from an unshared encrypted snapshot, the encryption key used for the snapshot is used by default.
	//
	// - If the cloud disk is created from a shared encrypted snapshot, the service key is used by default.
	//
	// - If the cloud disk is created in a region where account-level default encryption for Block Storage is enabled, the specified account-level key is used by default.
	//
	// - In other cases, the service key is used by default.
	//
	// example:
	//
	// 67d1dc19-663a-447e-9f0c-7bee2d30c8aa
	KMSKeyId *string `json:"KMSKeyId,omitempty" xml:"KMSKeyId,omitempty"`
	// The performance level of the ESSD when it is used as the system cloud disk. Valid values:
	//
	// - PL0: A single disk can deliver up to 10,000 random read/write IOPS.
	//
	// - PL1: A single disk can deliver up to 50,000 random read/write IOPS.
	//
	// example:
	//
	// PL0
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	// The size of the cloud disk. Unit: GiB.
	//
	// example:
	//
	// 5
	Size *int32 `json:"Size,omitempty" xml:"Size,omitempty"`
	// The type of the cloud disk. Valid values:
	//
	// - system: system cloud disk
	//
	// - data: data cloud disk
	//
	// example:
	//
	// system
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeHyperNodeResponseBodyNodesDisks) String() string {
	return dara.Prettify(s)
}

func (s DescribeHyperNodeResponseBodyNodesDisks) GoString() string {
	return s.String()
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) GetCategory() *string {
	return s.Category
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) GetDiskId() *string {
	return s.DiskId
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) GetEncrypted() *bool {
	return s.Encrypted
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) GetKMSKeyId() *string {
	return s.KMSKeyId
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) GetSize() *int32 {
	return s.Size
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) GetType() *string {
	return s.Type
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) SetCategory(v string) *DescribeHyperNodeResponseBodyNodesDisks {
	s.Category = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) SetDiskId(v string) *DescribeHyperNodeResponseBodyNodesDisks {
	s.DiskId = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) SetEncrypted(v bool) *DescribeHyperNodeResponseBodyNodesDisks {
	s.Encrypted = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) SetKMSKeyId(v string) *DescribeHyperNodeResponseBodyNodesDisks {
	s.KMSKeyId = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) SetPerformanceLevel(v string) *DescribeHyperNodeResponseBodyNodesDisks {
	s.PerformanceLevel = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) SetSize(v int32) *DescribeHyperNodeResponseBodyNodesDisks {
	s.Size = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) SetType(v string) *DescribeHyperNodeResponseBodyNodesDisks {
	s.Type = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodesDisks) Validate() error {
	return dara.Validate(s)
}

type DescribeHyperNodeResponseBodyNodesNetworks struct {
	// The name of the network interface.
	//
	// example:
	//
	// bond0
	BondName *string `json:"BondName,omitempty" xml:"BondName,omitempty"`
	// The IP address of the machine in the VPC.
	//
	// example:
	//
	// 192.168.22.2
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
}

func (s DescribeHyperNodeResponseBodyNodesNetworks) String() string {
	return dara.Prettify(s)
}

func (s DescribeHyperNodeResponseBodyNodesNetworks) GoString() string {
	return s.String()
}

func (s *DescribeHyperNodeResponseBodyNodesNetworks) GetBondName() *string {
	return s.BondName
}

func (s *DescribeHyperNodeResponseBodyNodesNetworks) GetIp() *string {
	return s.Ip
}

func (s *DescribeHyperNodeResponseBodyNodesNetworks) SetBondName(v string) *DescribeHyperNodeResponseBodyNodesNetworks {
	s.BondName = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodesNetworks) SetIp(v string) *DescribeHyperNodeResponseBodyNodesNetworks {
	s.Ip = &v
	return s
}

func (s *DescribeHyperNodeResponseBodyNodesNetworks) Validate() error {
	return dara.Validate(s)
}
