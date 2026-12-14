// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeFilesetsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFileSystemId(v string) *DescribeFilesetsRequest
	GetFileSystemId() *string
	SetFilters(v []*DescribeFilesetsRequestFilters) *DescribeFilesetsRequest
	GetFilters() []*DescribeFilesetsRequestFilters
	SetMaxResults(v int64) *DescribeFilesetsRequest
	GetMaxResults() *int64
	SetNextToken(v string) *DescribeFilesetsRequest
	GetNextToken() *string
	SetOrderByField(v string) *DescribeFilesetsRequest
	GetOrderByField() *string
	SetSortOrder(v string) *DescribeFilesetsRequest
	GetSortOrder() *string
}

type DescribeFilesetsRequest struct {
	// The file system ID.
	//
	// - CPFS: Must start with `cpfs-`, such as cpfs-099394bd928c****.
	//
	// - CPFS for Lingjun: Must start with `bmcpfs-`, such as bmcpfs-290w65p03ok64ya****.
	//
	// > This operation supports only CPFS file systems (with an ID prefix of cpfs-	- or bmcpfs-*). Standard NAS and Extreme NAS file systems are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// bmcpfs-290w65p03ok64ya****
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
	// The filter conditions for the filesets to query.
	Filters []*DescribeFilesetsRequestFilters `json:"Filters,omitempty" xml:"Filters,omitempty" type:"Repeated"`
	// The maximum number of entries to return for a single request.
	//
	// Valid values: 10 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	MaxResults *int64 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. If the returned results are truncated, you can use this token to initiate another request to retrieve the remaining results.
	//
	// example:
	//
	// TGlzdFJlc291cmNlU****mVzJjE1MTI2NjY4NzY5MTAzOTEmMiZORnI4NDhVeEtrUT0=
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The sort field.
	//
	// - FileCountLimit: The file count limit of the quota.
	//
	// - SizeLimit: The capacity limit of the quota.
	//
	// - FileCountUsage: The file count usage.
	//
	// - SpaceUsage: The capacity usage.
	//
	// example:
	//
	// FileCountLimit
	OrderByField *string `json:"OrderByField,omitempty" xml:"OrderByField,omitempty"`
	// The sort order.
	//
	// - asc (default): Ascending order. Results are sorted from smallest to largest.
	//
	// - desc: Descending order. Results are sorted from largest to smallest.
	//
	// > This parameter takes effect only when the OrderByField parameter is specified.
	//
	// example:
	//
	// asc
	SortOrder *string `json:"SortOrder,omitempty" xml:"SortOrder,omitempty"`
}

func (s DescribeFilesetsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeFilesetsRequest) GoString() string {
	return s.String()
}

func (s *DescribeFilesetsRequest) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *DescribeFilesetsRequest) GetFilters() []*DescribeFilesetsRequestFilters {
	return s.Filters
}

func (s *DescribeFilesetsRequest) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *DescribeFilesetsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeFilesetsRequest) GetOrderByField() *string {
	return s.OrderByField
}

func (s *DescribeFilesetsRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *DescribeFilesetsRequest) SetFileSystemId(v string) *DescribeFilesetsRequest {
	s.FileSystemId = &v
	return s
}

func (s *DescribeFilesetsRequest) SetFilters(v []*DescribeFilesetsRequestFilters) *DescribeFilesetsRequest {
	s.Filters = v
	return s
}

func (s *DescribeFilesetsRequest) SetMaxResults(v int64) *DescribeFilesetsRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeFilesetsRequest) SetNextToken(v string) *DescribeFilesetsRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeFilesetsRequest) SetOrderByField(v string) *DescribeFilesetsRequest {
	s.OrderByField = &v
	return s
}

func (s *DescribeFilesetsRequest) SetSortOrder(v string) *DescribeFilesetsRequest {
	s.SortOrder = &v
	return s
}

func (s *DescribeFilesetsRequest) Validate() error {
	if s.Filters != nil {
		for _, item := range s.Filters {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeFilesetsRequestFilters struct {
	// The name of the filter key. Valid values:
	//
	// - FsetIds: Filters by fileset ID.
	//
	// - FileSystemPath: Filters by the path of the fileset in the CPFS file system.
	//
	// - Description: Filters by the description of the fileset.
	//
	// - QuotaExists: Filters by whether a quota exists.
	//
	// > Only CPFS for Lingjun 2.7.0 and later support filtering by the QuotaExists parameter.
	//
	// example:
	//
	// FsetIds
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The value of the filter key. This parameter does not support wildcards.
	//
	// - When Key is set to FsetIds, Value is set to the fileset ID. You can specify one or more fileset IDs. You can specify up to 10 fileset IDs. Separate multiple values with commas (,). Example: `fset-1902718ea0ae****` or `fset-1902718ea0ae****,fset-3212718ea0ae****`.
	//
	// - When Key is set to FileSystemPath, Value is set to the path or a part of the path of the fileset in the CPFS file system. The value must be 2 to 1,024 characters in length and encoded in UTF-8.
	//
	// - When Key is set to Description, Value is set to the description or a part of the description of the fileset.
	//
	// - When Key is set to QuotaExists, Value is set to true or false. If you do not specify this parameter, all filesets are returned.
	//
	// example:
	//
	// fset-1902718ea0ae****
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeFilesetsRequestFilters) String() string {
	return dara.Prettify(s)
}

func (s DescribeFilesetsRequestFilters) GoString() string {
	return s.String()
}

func (s *DescribeFilesetsRequestFilters) GetKey() *string {
	return s.Key
}

func (s *DescribeFilesetsRequestFilters) GetValue() *string {
	return s.Value
}

func (s *DescribeFilesetsRequestFilters) SetKey(v string) *DescribeFilesetsRequestFilters {
	s.Key = &v
	return s
}

func (s *DescribeFilesetsRequestFilters) SetValue(v string) *DescribeFilesetsRequestFilters {
	s.Value = &v
	return s
}

func (s *DescribeFilesetsRequestFilters) Validate() error {
	return dara.Validate(s)
}
