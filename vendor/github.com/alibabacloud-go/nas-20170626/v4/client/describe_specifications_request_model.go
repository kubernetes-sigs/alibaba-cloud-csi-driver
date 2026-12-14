// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSpecificationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileSystemType(v string) *DescribeSpecificationsRequest
	GetFileSystemType() *string
	SetProtocolType(v string) *DescribeSpecificationsRequest
	GetProtocolType() *string
	SetRegionId(v string) *DescribeSpecificationsRequest
	GetRegionId() *string
	SetStorageType(v string) *DescribeSpecificationsRequest
	GetStorageType() *string
	SetZoneId(v string) *DescribeSpecificationsRequest
	GetZoneId() *string
}

type DescribeSpecificationsRequest struct {
	// The file system type.
	//
	// Valid values:
	//
	// - standard: General-purpose NAS.
	//
	// - extreme: Extreme NAS.
	//
	// - cpfs: General-purpose CPFS.
	//
	// - bmcpfs: CPFS for Lingjun.
	//
	// This parameter is required.
	//
	// example:
	//
	// standard
	FileSystemType *string `json:"FileSystemType,omitempty" xml:"FileSystemType,omitempty"`
	// The protocol type. If you do not specify this parameter, all optional protocol types under the current FileSystemType and ZoneId are returned.
	//
	// example:
	//
	// NFS
	ProtocolType *string `json:"ProtocolType,omitempty" xml:"ProtocolType,omitempty"`
	// The region ID. You can call the DescribeRegions operation to query the region list.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The storage type. If you do not specify this parameter, all optional storage types under the current FileSystemType and ZoneId are returned.
	//
	// example:
	//
	// bm_advance_400
	StorageType *string `json:"StorageType,omitempty" xml:"StorageType,omitempty"`
	// The zone ID. You can call the DescribeZones operation to query the zone list. If you do not specify this parameter, the resource information of all zones in the current RegionId and FileSystemType is returned.
	//
	// example:
	//
	// cn-hangzhou-a
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeSpecificationsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsRequest) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsRequest) GetFileSystemType() *string {
	return s.FileSystemType
}

func (s *DescribeSpecificationsRequest) GetProtocolType() *string {
	return s.ProtocolType
}

func (s *DescribeSpecificationsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeSpecificationsRequest) GetStorageType() *string {
	return s.StorageType
}

func (s *DescribeSpecificationsRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeSpecificationsRequest) SetFileSystemType(v string) *DescribeSpecificationsRequest {
	s.FileSystemType = &v
	return s
}

func (s *DescribeSpecificationsRequest) SetProtocolType(v string) *DescribeSpecificationsRequest {
	s.ProtocolType = &v
	return s
}

func (s *DescribeSpecificationsRequest) SetRegionId(v string) *DescribeSpecificationsRequest {
	s.RegionId = &v
	return s
}

func (s *DescribeSpecificationsRequest) SetStorageType(v string) *DescribeSpecificationsRequest {
	s.StorageType = &v
	return s
}

func (s *DescribeSpecificationsRequest) SetZoneId(v string) *DescribeSpecificationsRequest {
	s.ZoneId = &v
	return s
}

func (s *DescribeSpecificationsRequest) Validate() error {
	return dara.Validate(s)
}
