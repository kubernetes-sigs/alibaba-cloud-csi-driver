// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyFileSystemShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoUpgradeConfigShrink(v string) *ModifyFileSystemShrinkRequest
	GetAutoUpgradeConfigShrink() *string
	SetDescription(v string) *ModifyFileSystemShrinkRequest
	GetDescription() *string
	SetFileSystemId(v string) *ModifyFileSystemShrinkRequest
	GetFileSystemId() *string
	SetOptionsShrink(v string) *ModifyFileSystemShrinkRequest
	GetOptionsShrink() *string
}

type ModifyFileSystemShrinkRequest struct {
	// The automatic expansion configuration.
	AutoUpgradeConfigShrink *string `json:"AutoUpgradeConfig,omitempty" xml:"AutoUpgradeConfig,omitempty"`
	// The description of the file system.
	//
	// Limits:
	//
	// - The description must be 2 to 128 characters in length.
	//
	// - It must start with a letter or a Chinese character, and cannot start with `http://` or `https://`.
	//
	// - It can contain digits, colons (:), underscores (_), and hyphens (-).
	//
	// example:
	//
	// NAS-test-1
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the file system.
	//
	// - General-purpose NAS: `31a8e4****`.
	//
	// - Extreme NAS: must start with `extreme-`, such as `extreme-0015****`.
	//
	// - CPFS: must start with `cpfs-`, such as `cpfs-125487****`.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1ca404****
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
	// The options.
	OptionsShrink *string `json:"Options,omitempty" xml:"Options,omitempty"`
}

func (s ModifyFileSystemShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyFileSystemShrinkRequest) GoString() string {
	return s.String()
}

func (s *ModifyFileSystemShrinkRequest) GetAutoUpgradeConfigShrink() *string {
	return s.AutoUpgradeConfigShrink
}

func (s *ModifyFileSystemShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *ModifyFileSystemShrinkRequest) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *ModifyFileSystemShrinkRequest) GetOptionsShrink() *string {
	return s.OptionsShrink
}

func (s *ModifyFileSystemShrinkRequest) SetAutoUpgradeConfigShrink(v string) *ModifyFileSystemShrinkRequest {
	s.AutoUpgradeConfigShrink = &v
	return s
}

func (s *ModifyFileSystemShrinkRequest) SetDescription(v string) *ModifyFileSystemShrinkRequest {
	s.Description = &v
	return s
}

func (s *ModifyFileSystemShrinkRequest) SetFileSystemId(v string) *ModifyFileSystemShrinkRequest {
	s.FileSystemId = &v
	return s
}

func (s *ModifyFileSystemShrinkRequest) SetOptionsShrink(v string) *ModifyFileSystemShrinkRequest {
	s.OptionsShrink = &v
	return s
}

func (s *ModifyFileSystemShrinkRequest) Validate() error {
	return dara.Validate(s)
}
