// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePriceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCapacity(v int64) *DescribePriceRequest
	GetCapacity() *int64
	SetDryRun(v bool) *DescribePriceRequest
	GetDryRun() *bool
	SetEnableLifecycleRules(v bool) *DescribePriceRequest
	GetEnableLifecycleRules() *bool
	SetEnableRecycleBin(v bool) *DescribePriceRequest
	GetEnableRecycleBin() *bool
	SetEncryptType(v int32) *DescribePriceRequest
	GetEncryptType() *int32
	SetFileSystemType(v string) *DescribePriceRequest
	GetFileSystemType() *string
	SetHpnZone(v string) *DescribePriceRequest
	GetHpnZone() *string
	SetProtocolType(v string) *DescribePriceRequest
	GetProtocolType() *string
	SetReadCacheCapacity(v int64) *DescribePriceRequest
	GetReadCacheCapacity() *int64
	SetRegionId(v string) *DescribePriceRequest
	GetRegionId() *string
	SetStorageType(v string) *DescribePriceRequest
	GetStorageType() *string
	SetZoneId(v string) *DescribePriceRequest
	GetZoneId() *string
}

type DescribePriceRequest struct {
	// The capacity of the file system. Unit: GiB. The value must be a positive integer and meet the capacity constraints (minimum, maximum, and step size) of the corresponding StorageType.
	//
	// The minimum capacity is 500 GiB for General-purpose NAS, 100 GiB for Extreme NAS, and 10240 GiB for General-purpose CPFS. For CPFS for Lingjun, the capacity tiers vary based on StorageType. You can call DescribeSpecifications to query the capacity tiers.
	//
	// This parameter is required.
	//
	// example:
	//
	// 500
	Capacity *int64 `json:"Capacity,omitempty" xml:"Capacity,omitempty"`
	// Specifies whether to perform a trial calculation (lightweight price inquiry). Valid values:
	//
	// - true: Trial calculation mode. Only the display price is returned as an estimated bill. Price.Order.OrderLines.ModuleInstance and Price.Rules are empty arrays. This mode is applicable to pure display scenarios such as calculators.
	//
	// - false (default): Order price inquiry mode. The pricing result is completely consistent with the order placement process, and the billing module details and discount rules are returned.
	//
	// Neither mode verifies inventory.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// Specifies whether to enable lifecycle management rules. Default value: false. This parameter is supported only for Capacity NAS.
	//
	// example:
	//
	// false
	EnableLifecycleRules *bool `json:"EnableLifecycleRules,omitempty" xml:"EnableLifecycleRules,omitempty"`
	// Specifies whether to enable the recycle bin feature. Default value: false.
	//
	// example:
	//
	// false
	EnableRecycleBin *bool `json:"EnableRecycleBin,omitempty" xml:"EnableRecycleBin,omitempty"`
	// The encryption type of the file system. Valid values:
	//
	// - 0 (default): Not encrypted.
	//
	// - 1: NAS-managed key. Supported when FileSystemType is set to standard or extreme.
	//
	// - 2: Custom Key (KMS). Supported when FileSystemType is set to standard or extreme.
	//
	// example:
	//
	// 0
	EncryptType *int32 `json:"EncryptType,omitempty" xml:"EncryptType,omitempty"`
	// The file system type. Valid values:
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
	// The cluster ID (high-performance network zone). This parameter is required when FileSystemType is set to bmcpfs. You can call DescribeSpecifications to query the available values.
	//
	// example:
	//
	// B1
	HpnZone *string `json:"HpnZone,omitempty" xml:"HpnZone,omitempty"`
	// The file transfer protocol type.
	//
	// - If FileSystemType is set to standard, valid values are NFS and SMB.
	//
	// - If FileSystemType is set to extreme, the valid value is NFS.
	//
	// - If FileSystemType is set to cpfs or bmcpfs, the valid value is cpfs.
	//
	// This parameter is required.
	//
	// example:
	//
	// NFS
	ProtocolType *string `json:"ProtocolType,omitempty" xml:"ProtocolType,omitempty"`
	// The read cache capacity.
	//
	// example:
	//
	// 10240
	ReadCacheCapacity *int64 `json:"ReadCacheCapacity,omitempty" xml:"ReadCacheCapacity,omitempty"`
	// The region ID.
	//
	// You can call DescribeRegions to query the most recent region list.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The storage type. The valid values vary based on the file system type:
	//
	// - If FileSystemType is set to standard, valid values are Performance, Capacity, Premium, and AgenticFS.
	//
	// - If FileSystemType is set to extreme, valid values are Standard and Advanced.
	//
	// - If FileSystemType is set to cpfs, valid values are Standard, Advanced, Economic, and different baseline specifications.
	//
	// - If FileSystemType is set to bmcpfs, valid values are storage specifications for CPFS for Lingjun.
	//
	// You can call DescribeSpecifications to query the available storage types for the current configurations.
	//
	// This parameter is required.
	//
	// example:
	//
	// Capacity
	StorageType *string `json:"StorageType,omitempty" xml:"StorageType,omitempty"`
	// The zone ID.
	//
	// You can call DescribeZones to query the zone list. If this parameter is not specified, the price is queried based on the RegionId dimension.
	//
	// example:
	//
	// cn-hangzhou-a
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribePriceRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribePriceRequest) GoString() string {
	return s.String()
}

func (s *DescribePriceRequest) GetCapacity() *int64 {
	return s.Capacity
}

func (s *DescribePriceRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *DescribePriceRequest) GetEnableLifecycleRules() *bool {
	return s.EnableLifecycleRules
}

func (s *DescribePriceRequest) GetEnableRecycleBin() *bool {
	return s.EnableRecycleBin
}

func (s *DescribePriceRequest) GetEncryptType() *int32 {
	return s.EncryptType
}

func (s *DescribePriceRequest) GetFileSystemType() *string {
	return s.FileSystemType
}

func (s *DescribePriceRequest) GetHpnZone() *string {
	return s.HpnZone
}

func (s *DescribePriceRequest) GetProtocolType() *string {
	return s.ProtocolType
}

func (s *DescribePriceRequest) GetReadCacheCapacity() *int64 {
	return s.ReadCacheCapacity
}

func (s *DescribePriceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribePriceRequest) GetStorageType() *string {
	return s.StorageType
}

func (s *DescribePriceRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribePriceRequest) SetCapacity(v int64) *DescribePriceRequest {
	s.Capacity = &v
	return s
}

func (s *DescribePriceRequest) SetDryRun(v bool) *DescribePriceRequest {
	s.DryRun = &v
	return s
}

func (s *DescribePriceRequest) SetEnableLifecycleRules(v bool) *DescribePriceRequest {
	s.EnableLifecycleRules = &v
	return s
}

func (s *DescribePriceRequest) SetEnableRecycleBin(v bool) *DescribePriceRequest {
	s.EnableRecycleBin = &v
	return s
}

func (s *DescribePriceRequest) SetEncryptType(v int32) *DescribePriceRequest {
	s.EncryptType = &v
	return s
}

func (s *DescribePriceRequest) SetFileSystemType(v string) *DescribePriceRequest {
	s.FileSystemType = &v
	return s
}

func (s *DescribePriceRequest) SetHpnZone(v string) *DescribePriceRequest {
	s.HpnZone = &v
	return s
}

func (s *DescribePriceRequest) SetProtocolType(v string) *DescribePriceRequest {
	s.ProtocolType = &v
	return s
}

func (s *DescribePriceRequest) SetReadCacheCapacity(v int64) *DescribePriceRequest {
	s.ReadCacheCapacity = &v
	return s
}

func (s *DescribePriceRequest) SetRegionId(v string) *DescribePriceRequest {
	s.RegionId = &v
	return s
}

func (s *DescribePriceRequest) SetStorageType(v string) *DescribePriceRequest {
	s.StorageType = &v
	return s
}

func (s *DescribePriceRequest) SetZoneId(v string) *DescribePriceRequest {
	s.ZoneId = &v
	return s
}

func (s *DescribePriceRequest) Validate() error {
	return dara.Validate(s)
}
