// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeFilesystemsVscAttachInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *DescribeFilesystemsVscAttachInfoResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeFilesystemsVscAttachInfoResponseBody
	GetNextToken() *string
	SetRequestId(v string) *DescribeFilesystemsVscAttachInfoResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *DescribeFilesystemsVscAttachInfoResponseBody
	GetTotalCount() *int32
	SetVscAttachInfo(v *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfo) *DescribeFilesystemsVscAttachInfoResponseBody
	GetVscAttachInfo() *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfo
}

type DescribeFilesystemsVscAttachInfoResponseBody struct {
	// The number of entries returned per query.
	//
	// Valid values: 10 to 1000.
	//
	// Default value: 10.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The query token. The value is the NextToken parameter value returned by the previous API call.
	//
	// example:
	//
	// TGlzdFJlc291cmNlU****mVzJjE1MTI2NjY4NzY5MTAzOTEmMiZORnI4NDhVeEtrUT0=
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// BC7C825C-5F65-4B56-BEF6-98C56C7C****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of association records.
	//
	// example:
	//
	// 1
	TotalCount    *int32                                                     `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	VscAttachInfo *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfo `json:"VscAttachInfo,omitempty" xml:"VscAttachInfo,omitempty" type:"Struct"`
}

func (s DescribeFilesystemsVscAttachInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeFilesystemsVscAttachInfoResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeFilesystemsVscAttachInfoResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeFilesystemsVscAttachInfoResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeFilesystemsVscAttachInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeFilesystemsVscAttachInfoResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeFilesystemsVscAttachInfoResponseBody) GetVscAttachInfo() *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfo {
	return s.VscAttachInfo
}

func (s *DescribeFilesystemsVscAttachInfoResponseBody) SetMaxResults(v int32) *DescribeFilesystemsVscAttachInfoResponseBody {
	s.MaxResults = &v
	return s
}

func (s *DescribeFilesystemsVscAttachInfoResponseBody) SetNextToken(v string) *DescribeFilesystemsVscAttachInfoResponseBody {
	s.NextToken = &v
	return s
}

func (s *DescribeFilesystemsVscAttachInfoResponseBody) SetRequestId(v string) *DescribeFilesystemsVscAttachInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeFilesystemsVscAttachInfoResponseBody) SetTotalCount(v int32) *DescribeFilesystemsVscAttachInfoResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeFilesystemsVscAttachInfoResponseBody) SetVscAttachInfo(v *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfo) *DescribeFilesystemsVscAttachInfoResponseBody {
	s.VscAttachInfo = v
	return s
}

func (s *DescribeFilesystemsVscAttachInfoResponseBody) Validate() error {
	if s.VscAttachInfo != nil {
		if err := s.VscAttachInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfo struct {
	VscAttachInfo []*DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo `json:"VscAttachInfo,omitempty" xml:"VscAttachInfo,omitempty" type:"Repeated"`
}

func (s DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfo) GoString() string {
	return s.String()
}

func (s *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfo) GetVscAttachInfo() []*DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo {
	return s.VscAttachInfo
}

func (s *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfo) SetVscAttachInfo(v []*DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo) *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfo {
	s.VscAttachInfo = v
	return s
}

func (s *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfo) Validate() error {
	if s.VscAttachInfo != nil {
		for _, item := range s.VscAttachInfo {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo struct {
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
	Status       *string `json:"Status,omitempty" xml:"Status,omitempty"`
	VscId        *string `json:"VscId,omitempty" xml:"VscId,omitempty"`
}

func (s DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo) GoString() string {
	return s.String()
}

func (s *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo) GetStatus() *string {
	return s.Status
}

func (s *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo) GetVscId() *string {
	return s.VscId
}

func (s *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo) SetFileSystemId(v string) *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo {
	s.FileSystemId = &v
	return s
}

func (s *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo) SetStatus(v string) *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo {
	s.Status = &v
	return s
}

func (s *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo) SetVscId(v string) *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo {
	s.VscId = &v
	return s
}

func (s *DescribeFilesystemsVscAttachInfoResponseBodyVscAttachInfoVscAttachInfo) Validate() error {
	return dara.Validate(s)
}
