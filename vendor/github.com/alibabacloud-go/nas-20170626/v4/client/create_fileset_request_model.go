// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFilesetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateFilesetRequest
	GetClientToken() *string
	SetDeletionProtection(v bool) *CreateFilesetRequest
	GetDeletionProtection() *bool
	SetDescription(v string) *CreateFilesetRequest
	GetDescription() *string
	SetDryRun(v bool) *CreateFilesetRequest
	GetDryRun() *bool
	SetFileSystemId(v string) *CreateFilesetRequest
	GetFileSystemId() *string
	SetFileSystemPath(v string) *CreateFilesetRequest
	GetFileSystemPath() *string
	SetQuota(v *CreateFilesetRequestQuota) *CreateFilesetRequest
	GetQuota() *CreateFilesetRequestQuota
}

type CreateFilesetRequest struct {
	// Ensures the idempotence of the request. You can generate a value on your client to ensure that this parameter is unique across different requests.
	//
	// The ClientToken can contain only ASCII characters and cannot exceed 64 characters. For more information, see [How to ensure idempotence](https://help.aliyun.com/document_detail/25693.html).
	//
	// > If you do not specify this parameter, the system automatically uses the RequestId of the API request as the ClientToken. The RequestId may be different for each API request.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-4266554*****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The release protection attribute of the instance. It specifies whether the instance can be released through the console or the [DeleteFileset](https://help.aliyun.com/document_detail/2402263.html) operation.
	//
	// - true: Enables release protection for the instance.
	//
	// - false (default): Disables release protection for the instance.
	//
	// > This attribute limits only manual release operations and does not apply to system release operations.
	//
	// example:
	//
	// false
	DeletionProtection *bool `json:"DeletionProtection,omitempty" xml:"DeletionProtection,omitempty"`
	// The description of the Fileset.
	//
	// - The description must be 2 to 128 characters in length.
	//
	// - The description must start with an uppercase letter, a lowercase letter, or a Chinese character. It cannot start with http:// or https://.
	//
	// - The description can contain digits, colons (:), underscores (_), or hyphens (-).
	//
	// example:
	//
	// Internal transaction directory
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether to perform a dry run for this creation request.
	//
	// A dry run performs checks such as parameter validity and inventory. It does not actually create the instance or incur fees.
	//
	// Valid values:
	//
	// - true: Sends a check request and does not create the instance. Check items include whether required parameters are specified, the request format, business limits, and NAS inventory. If the check fails, the corresponding error is returned. If the check succeeds, the 200 HTTP status code is returned, but FsetId is empty.
	//
	// - false (default): Sends a normal request and creates the instance directly after the check succeeds.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The file system ID.
	//
	// - CPFS: The ID must start with `cpfs-`. Example: cpfs-099394bd928c****.
	//
	// - CPFS for Lingjun: The ID must start with `bmcpfs-`. Example: bmcpfs-290w65p03ok64ya****.
	//
	// This parameter is required.
	//
	// example:
	//
	// bmcpfs-290w65p03ok64y*****
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
	// The absolute path of the Fileset to be created.
	//
	// - CPFS path limits.
	//
	//   - The parent directory of the specified directory must be an existing directory in the file system.
	//
	//   - The length must be 2 to 1,024 characters.
	//
	//   - The specified directory must start and end with a forward slash (/).
	//
	//  - CPFS for Lingjun path limits.
	//
	//    - The length must be 2 to 1,024 characters.
	//
	//    - The specified directory must start and end with a forward slash (/).
	//
	//    - The Fileset path must be a new path and cannot be an existing path. Fileset paths cannot be renamed and cannot be symbolic links.
	//
	//    - The maximum supported depth of a Fileset path is 8 levels. The root directory / is level 0. For example, if the Fileset path is /test/aaa/ccc/, the path depth is 3 levels.
	//
	//    - If the Fileset path contains multiple directory levels, the parent directory must be an existing directory.
	//
	//    - You cannot nest Filesets. If a parent directory is already specified as a Fileset, its subdirectories cannot be specified as Filesets. Each Fileset path supports only one quota.
	//
	//    - The total path length can be up to 990 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// /test/
	FileSystemPath *string `json:"FileSystemPath,omitempty" xml:"FileSystemPath,omitempty"`
	// The quota information.
	//
	// > Only CPFS for Lingjun 2.7.0 and later support this parameter.
	Quota *CreateFilesetRequestQuota `json:"Quota,omitempty" xml:"Quota,omitempty" type:"Struct"`
}

func (s CreateFilesetRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateFilesetRequest) GoString() string {
	return s.String()
}

func (s *CreateFilesetRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateFilesetRequest) GetDeletionProtection() *bool {
	return s.DeletionProtection
}

func (s *CreateFilesetRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateFilesetRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateFilesetRequest) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *CreateFilesetRequest) GetFileSystemPath() *string {
	return s.FileSystemPath
}

func (s *CreateFilesetRequest) GetQuota() *CreateFilesetRequestQuota {
	return s.Quota
}

func (s *CreateFilesetRequest) SetClientToken(v string) *CreateFilesetRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateFilesetRequest) SetDeletionProtection(v bool) *CreateFilesetRequest {
	s.DeletionProtection = &v
	return s
}

func (s *CreateFilesetRequest) SetDescription(v string) *CreateFilesetRequest {
	s.Description = &v
	return s
}

func (s *CreateFilesetRequest) SetDryRun(v bool) *CreateFilesetRequest {
	s.DryRun = &v
	return s
}

func (s *CreateFilesetRequest) SetFileSystemId(v string) *CreateFilesetRequest {
	s.FileSystemId = &v
	return s
}

func (s *CreateFilesetRequest) SetFileSystemPath(v string) *CreateFilesetRequest {
	s.FileSystemPath = &v
	return s
}

func (s *CreateFilesetRequest) SetQuota(v *CreateFilesetRequestQuota) *CreateFilesetRequest {
	s.Quota = v
	return s
}

func (s *CreateFilesetRequest) Validate() error {
	if s.Quota != nil {
		if err := s.Quota.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateFilesetRequestQuota struct {
	// The file count limit of the quota. Valid values:
	//
	// - Minimum value: 10,000.
	//
	// - Maximum value: 10,000,000,000.
	//
	// example:
	//
	// 10000
	FileCountLimit *int64 `json:"FileCountLimit,omitempty" xml:"FileCountLimit,omitempty"`
	// The total capacity limit of the quota. Unit: Byte.
	//
	// Valid values:
	//
	// - Minimum value: 10,737,418,240 (10 GiB).
	//
	// - Step: 1,073,741,824 (1 GiB).
	//
	// example:
	//
	// 10737418240
	SizeLimit *int64 `json:"SizeLimit,omitempty" xml:"SizeLimit,omitempty"`
}

func (s CreateFilesetRequestQuota) String() string {
	return dara.Prettify(s)
}

func (s CreateFilesetRequestQuota) GoString() string {
	return s.String()
}

func (s *CreateFilesetRequestQuota) GetFileCountLimit() *int64 {
	return s.FileCountLimit
}

func (s *CreateFilesetRequestQuota) GetSizeLimit() *int64 {
	return s.SizeLimit
}

func (s *CreateFilesetRequestQuota) SetFileCountLimit(v int64) *CreateFilesetRequestQuota {
	s.FileCountLimit = &v
	return s
}

func (s *CreateFilesetRequestQuota) SetSizeLimit(v int64) *CreateFilesetRequestQuota {
	s.SizeLimit = &v
	return s
}

func (s *CreateFilesetRequestQuota) Validate() error {
	return dara.Validate(s)
}
