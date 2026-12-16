// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetDirQuotaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDryRun(v bool) *SetDirQuotaRequest
	GetDryRun() *bool
	SetFileCountLimit(v int64) *SetDirQuotaRequest
	GetFileCountLimit() *int64
	SetFileSystemId(v string) *SetDirQuotaRequest
	GetFileSystemId() *string
	SetPath(v string) *SetDirQuotaRequest
	GetPath() *string
	SetQuotaType(v string) *SetDirQuotaRequest
	GetQuotaType() *string
	SetSizeLimit(v int64) *SetDirQuotaRequest
	GetSizeLimit() *int64
	SetUserId(v string) *SetDirQuotaRequest
	GetUserId() *string
	SetUserType(v string) *SetDirQuotaRequest
	GetUserType() *string
}

type SetDirQuotaRequest struct {
	// Specifies whether to perform a precheck on the request.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The maximum number of files in the directory.
	//
	// This includes files, directories, and special files.
	//
	//
	// When QuotaType is set to Enforcement, you must specify at least one of SizeLimit and FileCountLimit.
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
	// The absolute path of the directory in the file system.
	//
	//  > - Quotas can only be set for directories that have been created in a NAS file system. The quota path is the absolute path of the directory in the NAS file system, not a local path on a compute node (such as an ECS instance or container).
	//
	//  > - Directories whose path names contain Chinese characters are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// /data/sub1
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The quota type.
	//
	// Valid values:
	//
	// - Accounting: accounting quota, which only tracks usage.
	//
	// - Enforcement: enforcement quota. If usage exceeds the limit, operations such as creating files or directories and appending data will fail.
	//
	// This parameter is required.
	//
	// example:
	//
	// Accounting
	QuotaType *string `json:"QuotaType,omitempty" xml:"QuotaType,omitempty"`
	// The maximum total size of files in the directory.
	//
	// Unit: GiB
	//
	//
	// When QuotaType is set to Enforcement, you must specify at least one of SizeLimit and FileCountLimit.
	//
	// example:
	//
	// 1024
	SizeLimit *int64 `json:"SizeLimit,omitempty" xml:"SizeLimit,omitempty"`
	// The Uid or Gid to be restricted.
	//
	// Required and meaningful only when UserType is Uid or Gid.
	//
	// Examples:
	//
	// - To restrict the user with Uid=500, set UserType to Uid and UserId to 500.
	//
	// - To restrict the user group with Gid=100, set UserType to Gid and UserId to 100.
	//
	// example:
	//
	// 500
	UserId *string `json:"UserId,omitempty" xml:"UserId,omitempty"`
	// The user type.
	//
	// Valid values:
	//
	// - Uid: user ID
	//
	// - Gid: group ID of the user
	//
	// - AllUsers: all users
	//
	// This parameter is required.
	//
	// example:
	//
	// Uid
	UserType *string `json:"UserType,omitempty" xml:"UserType,omitempty"`
}

func (s SetDirQuotaRequest) String() string {
	return dara.Prettify(s)
}

func (s SetDirQuotaRequest) GoString() string {
	return s.String()
}

func (s *SetDirQuotaRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *SetDirQuotaRequest) GetFileCountLimit() *int64 {
	return s.FileCountLimit
}

func (s *SetDirQuotaRequest) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *SetDirQuotaRequest) GetPath() *string {
	return s.Path
}

func (s *SetDirQuotaRequest) GetQuotaType() *string {
	return s.QuotaType
}

func (s *SetDirQuotaRequest) GetSizeLimit() *int64 {
	return s.SizeLimit
}

func (s *SetDirQuotaRequest) GetUserId() *string {
	return s.UserId
}

func (s *SetDirQuotaRequest) GetUserType() *string {
	return s.UserType
}

func (s *SetDirQuotaRequest) SetDryRun(v bool) *SetDirQuotaRequest {
	s.DryRun = &v
	return s
}

func (s *SetDirQuotaRequest) SetFileCountLimit(v int64) *SetDirQuotaRequest {
	s.FileCountLimit = &v
	return s
}

func (s *SetDirQuotaRequest) SetFileSystemId(v string) *SetDirQuotaRequest {
	s.FileSystemId = &v
	return s
}

func (s *SetDirQuotaRequest) SetPath(v string) *SetDirQuotaRequest {
	s.Path = &v
	return s
}

func (s *SetDirQuotaRequest) SetQuotaType(v string) *SetDirQuotaRequest {
	s.QuotaType = &v
	return s
}

func (s *SetDirQuotaRequest) SetSizeLimit(v int64) *SetDirQuotaRequest {
	s.SizeLimit = &v
	return s
}

func (s *SetDirQuotaRequest) SetUserId(v string) *SetDirQuotaRequest {
	s.UserId = &v
	return s
}

func (s *SetDirQuotaRequest) SetUserType(v string) *SetDirQuotaRequest {
	s.UserType = &v
	return s
}

func (s *SetDirQuotaRequest) Validate() error {
	return dara.Validate(s)
}
