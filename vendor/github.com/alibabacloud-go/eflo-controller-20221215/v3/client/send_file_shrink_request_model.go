// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendFileShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v string) *SendFileShrinkRequest
	GetContent() *string
	SetContentType(v string) *SendFileShrinkRequest
	GetContentType() *string
	SetDescription(v string) *SendFileShrinkRequest
	GetDescription() *string
	SetFileGroup(v string) *SendFileShrinkRequest
	GetFileGroup() *string
	SetFileMode(v string) *SendFileShrinkRequest
	GetFileMode() *string
	SetFileOwner(v string) *SendFileShrinkRequest
	GetFileOwner() *string
	SetName(v string) *SendFileShrinkRequest
	GetName() *string
	SetNodeIdListShrink(v string) *SendFileShrinkRequest
	GetNodeIdListShrink() *string
	SetOverwrite(v bool) *SendFileShrinkRequest
	GetOverwrite() *bool
	SetTargetDir(v string) *SendFileShrinkRequest
	GetTargetDir() *string
	SetTimeout(v int32) *SendFileShrinkRequest
	GetTimeout() *int32
}

type SendFileShrinkRequest struct {
	// The file content. The size of the file content cannot exceed 32 KB after Base64 encoding.
	//
	// - If the ContentType parameter is set to PlainText, this field contains plain text.
	//
	// - If the ContentType parameter is set to Base64, this field contains Base64-encoded text.
	//
	// This parameter is required.
	//
	// example:
	//
	// #!/bin/bash echo "Current User is :" echo $(ps | grep "$$" | awk \"{print $2}\") -------- oss://bucketName/objectName
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The content type of the file. Valid values:
	//
	// - PlainText: plain text.
	//
	// - Base64: Base64-encoded text.
	//
	// Default value: PlainText.
	//
	// example:
	//
	// PlainText
	ContentType *string `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
	// The description. The description supports all character sets and can be up to 512 characters in length.
	//
	// example:
	//
	// This is a test file.
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The file group. This parameter takes effect only on Linux instances. Default value: root. The value can be up to 64 characters in length.
	//
	// Note
	//
	// When you use a different group, make sure that the group exists on the instance.
	//
	// example:
	//
	// test
	FileGroup *string `json:"FileGroup,omitempty" xml:"FileGroup,omitempty"`
	// The file permissions. This parameter takes effect only on Linux instances. The setting method is the same as that of the chmod command.
	//
	// Default value: 0644, which indicates that the owner has read and write permissions, and the group and others have read-only permissions.
	//
	// example:
	//
	// 0644
	FileMode *string `json:"FileMode,omitempty" xml:"FileMode,omitempty"`
	// The file owner. This parameter takes effect only on Linux instances. Default value: root.
	//
	// example:
	//
	// root
	FileOwner *string `json:"FileOwner,omitempty" xml:"FileOwner,omitempty"`
	// The file name. The name supports all character sets and can be up to 255 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// file.txt
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The list of node IDs. The node IDs must belong to created Lingjun nodes. You can call the ListClusterNodes or ListFreeNodes operation to query the node IDs.
	//
	// This parameter is required.
	NodeIdListShrink *string `json:"NodeIdList,omitempty" xml:"NodeIdList,omitempty"`
	// Specifies whether to overwrite the file if a file with the same name already exists in the target directory. Valid values:
	//
	// - true: Overwrites the file.
	//
	// - false: Does not overwrite the file.
	//
	// Default value: false.
	//
	// example:
	//
	// True
	Overwrite *bool `json:"Overwrite,omitempty" xml:"Overwrite,omitempty"`
	// The target folder on the Lingjun nodes to which the file is delivered. If the folder does not exist, automatic creation is performed.
	//
	// This parameter is required.
	//
	// example:
	//
	// /home
	TargetDir *string `json:"TargetDir,omitempty" xml:"TargetDir,omitempty"`
	// The timeout period for delivering the file. Unit: seconds.
	//
	// - A timeout occurs if the file cannot be delivered due to process issues, missing modules, or a missing Cloud Assistant Agent.
	//
	// - If the specified timeout period is less than 10 seconds, the system automatically sets it to 10 seconds to ensure successful delivery.
	//
	// Default value: 60.
	//
	// example:
	//
	// 600
	Timeout *int32 `json:"Timeout,omitempty" xml:"Timeout,omitempty"`
}

func (s SendFileShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SendFileShrinkRequest) GoString() string {
	return s.String()
}

func (s *SendFileShrinkRequest) GetContent() *string {
	return s.Content
}

func (s *SendFileShrinkRequest) GetContentType() *string {
	return s.ContentType
}

func (s *SendFileShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *SendFileShrinkRequest) GetFileGroup() *string {
	return s.FileGroup
}

func (s *SendFileShrinkRequest) GetFileMode() *string {
	return s.FileMode
}

func (s *SendFileShrinkRequest) GetFileOwner() *string {
	return s.FileOwner
}

func (s *SendFileShrinkRequest) GetName() *string {
	return s.Name
}

func (s *SendFileShrinkRequest) GetNodeIdListShrink() *string {
	return s.NodeIdListShrink
}

func (s *SendFileShrinkRequest) GetOverwrite() *bool {
	return s.Overwrite
}

func (s *SendFileShrinkRequest) GetTargetDir() *string {
	return s.TargetDir
}

func (s *SendFileShrinkRequest) GetTimeout() *int32 {
	return s.Timeout
}

func (s *SendFileShrinkRequest) SetContent(v string) *SendFileShrinkRequest {
	s.Content = &v
	return s
}

func (s *SendFileShrinkRequest) SetContentType(v string) *SendFileShrinkRequest {
	s.ContentType = &v
	return s
}

func (s *SendFileShrinkRequest) SetDescription(v string) *SendFileShrinkRequest {
	s.Description = &v
	return s
}

func (s *SendFileShrinkRequest) SetFileGroup(v string) *SendFileShrinkRequest {
	s.FileGroup = &v
	return s
}

func (s *SendFileShrinkRequest) SetFileMode(v string) *SendFileShrinkRequest {
	s.FileMode = &v
	return s
}

func (s *SendFileShrinkRequest) SetFileOwner(v string) *SendFileShrinkRequest {
	s.FileOwner = &v
	return s
}

func (s *SendFileShrinkRequest) SetName(v string) *SendFileShrinkRequest {
	s.Name = &v
	return s
}

func (s *SendFileShrinkRequest) SetNodeIdListShrink(v string) *SendFileShrinkRequest {
	s.NodeIdListShrink = &v
	return s
}

func (s *SendFileShrinkRequest) SetOverwrite(v bool) *SendFileShrinkRequest {
	s.Overwrite = &v
	return s
}

func (s *SendFileShrinkRequest) SetTargetDir(v string) *SendFileShrinkRequest {
	s.TargetDir = &v
	return s
}

func (s *SendFileShrinkRequest) SetTimeout(v int32) *SendFileShrinkRequest {
	s.Timeout = &v
	return s
}

func (s *SendFileShrinkRequest) Validate() error {
	return dara.Validate(s)
}
