// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListHyperNodesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterName(v string) *ListHyperNodesRequest
	GetClusterName() *string
	SetCommodityCode(v string) *ListHyperNodesRequest
	GetCommodityCode() *string
	SetHpnZone(v string) *ListHyperNodesRequest
	GetHpnZone() *string
	SetHyperNodeId(v string) *ListHyperNodesRequest
	GetHyperNodeId() *string
	SetHyperNodeIds(v []*string) *ListHyperNodesRequest
	GetHyperNodeIds() []*string
	SetMachineType(v string) *ListHyperNodesRequest
	GetMachineType() *string
	SetMaxResults(v int32) *ListHyperNodesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListHyperNodesRequest
	GetNextToken() *string
	SetNodeGroupName(v string) *ListHyperNodesRequest
	GetNodeGroupName() *string
	SetOperatingStates(v []*string) *ListHyperNodesRequest
	GetOperatingStates() []*string
	SetResourceGroupId(v string) *ListHyperNodesRequest
	GetResourceGroupId() *string
	SetTags(v []*ListHyperNodesRequestTags) *ListHyperNodesRequest
	GetTags() []*ListHyperNodesRequestTags
	SetZoneId(v string) *ListHyperNodesRequest
	GetZoneId() *string
}

type ListHyperNodesRequest struct {
	// The name of the cluster.
	//
	// example:
	//
	// Standard_Cluster
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The commodity code.
	//
	// example:
	//
	// rds_machineinstanceba_public_cn
	CommodityCode *string `json:"CommodityCode,omitempty" xml:"CommodityCode,omitempty"`
	// The cluster number.
	//
	// example:
	//
	// A1
	HpnZone *string `json:"HpnZone,omitempty" xml:"HpnZone,omitempty"`
	// The ID of the hypernode.
	//
	// example:
	//
	// e01-cn-zvp2tgykr08
	HyperNodeId *string `json:"HyperNodeId,omitempty" xml:"HyperNodeId,omitempty"`
	// The list of hypernode IDs.
	HyperNodeIds []*string `json:"HyperNodeIds,omitempty" xml:"HyperNodeIds,omitempty" type:"Repeated"`
	// The machine type.
	//
	// example:
	//
	// efg1.nvga1
	MachineType *string `json:"MachineType,omitempty" xml:"MachineType,omitempty"`
	// The maximum number of entries to return per page for paging in a paged query. Maximum value: 100.
	//
	// Default value:
	//
	// - If no Settings are specified or the Settings value is less than 20, the default value is 20.
	//
	// - If the Settings value is greater than 100, the default value is 100.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The query token. Set the value to the NextToken value returned from the last API call.
	//
	// example:
	//
	// 3a6b93229825ac667104463b56790c91
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The name of the node group.
	//
	// example:
	//
	// emr-default
	NodeGroupName *string `json:"NodeGroupName,omitempty" xml:"NodeGroupName,omitempty"`
	// The operating states of the nodes. If you do not specify this parameter, all states are queried. Valid values: Extending, UnusedNodeStopped, UnusedNodeStopping, Unused, Using, ReleaseLocking, Operating, Cutting, ClusterNodeStopped, UnusedNodeRecovering, ClusterNodeStopping, ClusterNodeRecovering, and Replacing.
	OperatingStates []*string `json:"OperatingStates,omitempty" xml:"OperatingStates,omitempty" type:"Repeated"`
	// The ID of the resource group.
	//
	// example:
	//
	// rg-acfmwfm33rlt6zi
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The tag information.
	Tags []*ListHyperNodesRequestTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-i
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s ListHyperNodesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListHyperNodesRequest) GoString() string {
	return s.String()
}

func (s *ListHyperNodesRequest) GetClusterName() *string {
	return s.ClusterName
}

func (s *ListHyperNodesRequest) GetCommodityCode() *string {
	return s.CommodityCode
}

func (s *ListHyperNodesRequest) GetHpnZone() *string {
	return s.HpnZone
}

func (s *ListHyperNodesRequest) GetHyperNodeId() *string {
	return s.HyperNodeId
}

func (s *ListHyperNodesRequest) GetHyperNodeIds() []*string {
	return s.HyperNodeIds
}

func (s *ListHyperNodesRequest) GetMachineType() *string {
	return s.MachineType
}

func (s *ListHyperNodesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListHyperNodesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListHyperNodesRequest) GetNodeGroupName() *string {
	return s.NodeGroupName
}

func (s *ListHyperNodesRequest) GetOperatingStates() []*string {
	return s.OperatingStates
}

func (s *ListHyperNodesRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *ListHyperNodesRequest) GetTags() []*ListHyperNodesRequestTags {
	return s.Tags
}

func (s *ListHyperNodesRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *ListHyperNodesRequest) SetClusterName(v string) *ListHyperNodesRequest {
	s.ClusterName = &v
	return s
}

func (s *ListHyperNodesRequest) SetCommodityCode(v string) *ListHyperNodesRequest {
	s.CommodityCode = &v
	return s
}

func (s *ListHyperNodesRequest) SetHpnZone(v string) *ListHyperNodesRequest {
	s.HpnZone = &v
	return s
}

func (s *ListHyperNodesRequest) SetHyperNodeId(v string) *ListHyperNodesRequest {
	s.HyperNodeId = &v
	return s
}

func (s *ListHyperNodesRequest) SetHyperNodeIds(v []*string) *ListHyperNodesRequest {
	s.HyperNodeIds = v
	return s
}

func (s *ListHyperNodesRequest) SetMachineType(v string) *ListHyperNodesRequest {
	s.MachineType = &v
	return s
}

func (s *ListHyperNodesRequest) SetMaxResults(v int32) *ListHyperNodesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListHyperNodesRequest) SetNextToken(v string) *ListHyperNodesRequest {
	s.NextToken = &v
	return s
}

func (s *ListHyperNodesRequest) SetNodeGroupName(v string) *ListHyperNodesRequest {
	s.NodeGroupName = &v
	return s
}

func (s *ListHyperNodesRequest) SetOperatingStates(v []*string) *ListHyperNodesRequest {
	s.OperatingStates = v
	return s
}

func (s *ListHyperNodesRequest) SetResourceGroupId(v string) *ListHyperNodesRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *ListHyperNodesRequest) SetTags(v []*ListHyperNodesRequestTags) *ListHyperNodesRequest {
	s.Tags = v
	return s
}

func (s *ListHyperNodesRequest) SetZoneId(v string) *ListHyperNodesRequest {
	s.ZoneId = &v
	return s
}

func (s *ListHyperNodesRequest) Validate() error {
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListHyperNodesRequestTags struct {
	// The tag key.
	//
	// example:
	//
	// alarm_xdc
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// 129
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListHyperNodesRequestTags) String() string {
	return dara.Prettify(s)
}

func (s ListHyperNodesRequestTags) GoString() string {
	return s.String()
}

func (s *ListHyperNodesRequestTags) GetKey() *string {
	return s.Key
}

func (s *ListHyperNodesRequestTags) GetValue() *string {
	return s.Value
}

func (s *ListHyperNodesRequestTags) SetKey(v string) *ListHyperNodesRequestTags {
	s.Key = &v
	return s
}

func (s *ListHyperNodesRequestTags) SetValue(v string) *ListHyperNodesRequestTags {
	s.Value = &v
	return s
}

func (s *ListHyperNodesRequestTags) Validate() error {
	return dara.Validate(s)
}
