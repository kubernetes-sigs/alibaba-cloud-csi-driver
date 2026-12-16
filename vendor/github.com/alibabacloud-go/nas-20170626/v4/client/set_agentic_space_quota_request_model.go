// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetAgenticSpaceQuotaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgenticSpaceId(v string) *SetAgenticSpaceQuotaRequest
	GetAgenticSpaceId() *string
	SetClientToken(v string) *SetAgenticSpaceQuotaRequest
	GetClientToken() *string
	SetDryRun(v bool) *SetAgenticSpaceQuotaRequest
	GetDryRun() *bool
	SetFileCountLimit(v int64) *SetAgenticSpaceQuotaRequest
	GetFileCountLimit() *int64
	SetFileSystemId(v string) *SetAgenticSpaceQuotaRequest
	GetFileSystemId() *string
	SetSizeLimit(v int64) *SetAgenticSpaceQuotaRequest
	GetSizeLimit() *int64
}

type SetAgenticSpaceQuotaRequest struct {
	// The AgenticSpace ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// agentic-229oypxjgpau2****
	AgenticSpaceId *string `json:"AgenticSpaceId,omitempty" xml:"AgenticSpaceId,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, and you must ensure that the value is unique among different requests.
	//
	// The client token can contain only ASCII characters and cannot exceed 64 characters in length. For more information, see [Ensure idempotence](https://help.aliyun.com/document_detail/25693.html).
	//
	// > If you do not specify this parameter, the system automatically uses the RequestId of the API request as the client token. The RequestId of each API request may be different.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-42665544****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run on the modification request. A dry run checks the validity of parameters and dependencies without actually modifying the instance or incurring fees.
	//
	// Valid values:
	//
	// - true: performs a dry run. The protocol service is not modified. The system checks whether required parameters are specified, the request format is valid, and business limits and dependencies are met. If the request fails the dry run, an error is returned. If the request passes the dry run, the HTTP status code 200 is returned.
	//
	// - false: performs a normal request. The protocol service is modified directly after the request passes the check. This is the default value.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The file count limit for the quota. Valid values:
	//
	// - Minimum value: 10,000.
	//
	// - Maximum value: 100,000,000.
	//
	// example:
	//
	// 10000
	FileCountLimit *int64 `json:"FileCountLimit,omitempty" xml:"FileCountLimit,omitempty"`
	// The ID of the file system.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1ca404****
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
	// The total capacity limit for the quota. Unit: bytes.
	//
	// Valid values:
	//
	// - Minimum value: 10,737,418,240 (10 GiB).
	//
	// - Maximum value: 1,099,511,627,776,000 (1,024,000 GiB).
	//
	// - Step size: 1,073,741,824 (1 GiB).
	//
	// example:
	//
	// 10737418240
	SizeLimit *int64 `json:"SizeLimit,omitempty" xml:"SizeLimit,omitempty"`
}

func (s SetAgenticSpaceQuotaRequest) String() string {
	return dara.Prettify(s)
}

func (s SetAgenticSpaceQuotaRequest) GoString() string {
	return s.String()
}

func (s *SetAgenticSpaceQuotaRequest) GetAgenticSpaceId() *string {
	return s.AgenticSpaceId
}

func (s *SetAgenticSpaceQuotaRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SetAgenticSpaceQuotaRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *SetAgenticSpaceQuotaRequest) GetFileCountLimit() *int64 {
	return s.FileCountLimit
}

func (s *SetAgenticSpaceQuotaRequest) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *SetAgenticSpaceQuotaRequest) GetSizeLimit() *int64 {
	return s.SizeLimit
}

func (s *SetAgenticSpaceQuotaRequest) SetAgenticSpaceId(v string) *SetAgenticSpaceQuotaRequest {
	s.AgenticSpaceId = &v
	return s
}

func (s *SetAgenticSpaceQuotaRequest) SetClientToken(v string) *SetAgenticSpaceQuotaRequest {
	s.ClientToken = &v
	return s
}

func (s *SetAgenticSpaceQuotaRequest) SetDryRun(v bool) *SetAgenticSpaceQuotaRequest {
	s.DryRun = &v
	return s
}

func (s *SetAgenticSpaceQuotaRequest) SetFileCountLimit(v int64) *SetAgenticSpaceQuotaRequest {
	s.FileCountLimit = &v
	return s
}

func (s *SetAgenticSpaceQuotaRequest) SetFileSystemId(v string) *SetAgenticSpaceQuotaRequest {
	s.FileSystemId = &v
	return s
}

func (s *SetAgenticSpaceQuotaRequest) SetSizeLimit(v int64) *SetAgenticSpaceQuotaRequest {
	s.SizeLimit = &v
	return s
}

func (s *SetAgenticSpaceQuotaRequest) Validate() error {
	return dara.Validate(s)
}
