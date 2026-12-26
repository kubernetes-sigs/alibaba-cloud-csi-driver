// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReimageNodesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *ReimageNodesShrinkRequest
	GetClusterId() *string
	SetIgnoreFailedNodeTasks(v bool) *ReimageNodesShrinkRequest
	GetIgnoreFailedNodeTasks() *bool
	SetNodesShrink(v string) *ReimageNodesShrinkRequest
	GetNodesShrink() *string
	SetUserData(v string) *ReimageNodesShrinkRequest
	GetUserData() *string
}

type ReimageNodesShrinkRequest struct {
	// The cluster ID.
	//
	// example:
	//
	// i15dfa12e8f27c44f4a006c2c8bb
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// Specifies whether to skip failed nodes. Default value: false.
	//
	// example:
	//
	// false
	IgnoreFailedNodeTasks *bool `json:"IgnoreFailedNodeTasks,omitempty" xml:"IgnoreFailedNodeTasks,omitempty"`
	// The list of nodes. The node IDs must belong to created Lingjun nodes. You can obtain the node IDs by calling the ListClusterNodes or ListFreeNodes operation.
	NodesShrink *string `json:"Nodes,omitempty" xml:"Nodes,omitempty"`
	// The custom executable shell script. The script must be Base64-encoded. The maximum size of the raw data is 16 KB.
	//
	// example:
	//
	// ZWNobyBoZWxsbyBlY3Mh
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s ReimageNodesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ReimageNodesShrinkRequest) GoString() string {
	return s.String()
}

func (s *ReimageNodesShrinkRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *ReimageNodesShrinkRequest) GetIgnoreFailedNodeTasks() *bool {
	return s.IgnoreFailedNodeTasks
}

func (s *ReimageNodesShrinkRequest) GetNodesShrink() *string {
	return s.NodesShrink
}

func (s *ReimageNodesShrinkRequest) GetUserData() *string {
	return s.UserData
}

func (s *ReimageNodesShrinkRequest) SetClusterId(v string) *ReimageNodesShrinkRequest {
	s.ClusterId = &v
	return s
}

func (s *ReimageNodesShrinkRequest) SetIgnoreFailedNodeTasks(v bool) *ReimageNodesShrinkRequest {
	s.IgnoreFailedNodeTasks = &v
	return s
}

func (s *ReimageNodesShrinkRequest) SetNodesShrink(v string) *ReimageNodesShrinkRequest {
	s.NodesShrink = &v
	return s
}

func (s *ReimageNodesShrinkRequest) SetUserData(v string) *ReimageNodesShrinkRequest {
	s.UserData = &v
	return s
}

func (s *ReimageNodesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
