// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeFileSystemsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileSystemId(v string) *DescribeFileSystemsRequest
	GetFileSystemId() *string
	SetFileSystemType(v string) *DescribeFileSystemsRequest
	GetFileSystemType() *string
	SetPageNumber(v int32) *DescribeFileSystemsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeFileSystemsRequest
	GetPageSize() *int32
	SetResourceGroupId(v string) *DescribeFileSystemsRequest
	GetResourceGroupId() *string
	SetStorageType(v string) *DescribeFileSystemsRequest
	GetStorageType() *string
	SetTag(v []*DescribeFileSystemsRequestTag) *DescribeFileSystemsRequest
	GetTag() []*DescribeFileSystemsRequestTag
	SetVpcId(v string) *DescribeFileSystemsRequest
	GetVpcId() *string
}

type DescribeFileSystemsRequest struct {
	// The ID of the file system.
	//
	// - General-purpose NAS: 31a8e4****.
	//
	// - Extreme NAS: must start with extreme-, for example, extreme-0015****.
	//
	// - Cloud Paralleled File System (CPFS) (locally redundant edition): must start with cpfs-, for example, cpfs-125487****.
	//
	// - CPFS SE (zone-redundant edition): must start with cpfsse-, for example, cpfsse-022c71b134****.
	//
	// example:
	//
	// 31a8e4****
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
	// The type of the file system.
	//
	// Valid values:
	//
	// - all (default): Queries all types.
	//
	// - standard: General-purpose NAS.
	//
	// - extreme: Extreme NAS.
	//
	// - cpfs: Cloud Parallel File Storage (locally redundant edition).
	//
	// - cpfsse: Cloud Parallel File Storage SE (zone-redundant edition).
	//
	// > To query multiple types, separate them with commas.
	//
	// example:
	//
	// standard
	FileSystemType *string `json:"FileSystemType,omitempty" xml:"FileSystemType,omitempty"`
	// The page number of the file system list.
	//
	// Starting value (default): 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of file systems to return on each page for a paged query.
	//
	// Valid values for paging: 1 to 100.
	//
	// Default value: 10.
	//
	// example:
	//
	// 1
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the resource group.
	//
	// You can view the resource group ID in the [Resource Management console](https://resourcemanager.console.aliyun.com/resource-groups?).
	//
	// example:
	//
	// rg-acfmwavnfef****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The storage type. Currently, only the specifications of CPFS for Lingjun are supported for a filtered query. Other file system types are not supported. Valid values:
	//
	// - bm_advance_400
	//
	// - bm_advance_400_large
	//
	// - bm_advance_new
	//
	// - bm_advance_100
	//
	// - cpfslight_100
	//
	// - bm_p100_stepsize_300
	//
	// - bm_p400_stepsize_1
	//
	// - bm_p400_stepsize_300
	//
	// You can specify multiple specifications at the same time. Separate multiple specifications with commas. Example: bm_advance_400,bm_advance_new.
	//
	// example:
	//
	// bm_advance_400
	StorageType *string `json:"StorageType,omitempty" xml:"StorageType,omitempty"`
	// The tags.
	Tag []*DescribeFileSystemsRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
	// The ID of the virtual private cloud (VPC).
	//
	// The VPC must be the same as that of the Elastic Computing Service (ECS) server to which you want to mount the file system.
	//
	// example:
	//
	// vpc-bp1sevsgtqvk5gxbl****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s DescribeFileSystemsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeFileSystemsRequest) GoString() string {
	return s.String()
}

func (s *DescribeFileSystemsRequest) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *DescribeFileSystemsRequest) GetFileSystemType() *string {
	return s.FileSystemType
}

func (s *DescribeFileSystemsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeFileSystemsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeFileSystemsRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeFileSystemsRequest) GetStorageType() *string {
	return s.StorageType
}

func (s *DescribeFileSystemsRequest) GetTag() []*DescribeFileSystemsRequestTag {
	return s.Tag
}

func (s *DescribeFileSystemsRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *DescribeFileSystemsRequest) SetFileSystemId(v string) *DescribeFileSystemsRequest {
	s.FileSystemId = &v
	return s
}

func (s *DescribeFileSystemsRequest) SetFileSystemType(v string) *DescribeFileSystemsRequest {
	s.FileSystemType = &v
	return s
}

func (s *DescribeFileSystemsRequest) SetPageNumber(v int32) *DescribeFileSystemsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeFileSystemsRequest) SetPageSize(v int32) *DescribeFileSystemsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeFileSystemsRequest) SetResourceGroupId(v string) *DescribeFileSystemsRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeFileSystemsRequest) SetStorageType(v string) *DescribeFileSystemsRequest {
	s.StorageType = &v
	return s
}

func (s *DescribeFileSystemsRequest) SetTag(v []*DescribeFileSystemsRequestTag) *DescribeFileSystemsRequest {
	s.Tag = v
	return s
}

func (s *DescribeFileSystemsRequest) SetVpcId(v string) *DescribeFileSystemsRequest {
	s.VpcId = &v
	return s
}

func (s *DescribeFileSystemsRequest) Validate() error {
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeFileSystemsRequestTag struct {
	// The tag key.
	//
	// Limits:
	//
	// - Valid values of N: 1 to 20.
	//
	// - Maximum length: 128 characters.
	//
	// - Cannot start with `aliyun` or `acs:`.
	//
	// - Cannot contain `http://` or `https://`.
	//
	// example:
	//
	// testKey
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// Limits:
	//
	// - Valid values of N: 1 to 20.
	//
	// - Maximum length: 128 characters.
	//
	// - Cannot start with `aliyun` or `acs:`.
	//
	// - Cannot contain `http://` or `https://`.
	//
	// example:
	//
	// testValue
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeFileSystemsRequestTag) String() string {
	return dara.Prettify(s)
}

func (s DescribeFileSystemsRequestTag) GoString() string {
	return s.String()
}

func (s *DescribeFileSystemsRequestTag) GetKey() *string {
	return s.Key
}

func (s *DescribeFileSystemsRequestTag) GetValue() *string {
	return s.Value
}

func (s *DescribeFileSystemsRequestTag) SetKey(v string) *DescribeFileSystemsRequestTag {
	s.Key = &v
	return s
}

func (s *DescribeFileSystemsRequestTag) SetValue(v string) *DescribeFileSystemsRequestTag {
	s.Value = &v
	return s
}

func (s *DescribeFileSystemsRequestTag) Validate() error {
	return dara.Validate(s)
}
