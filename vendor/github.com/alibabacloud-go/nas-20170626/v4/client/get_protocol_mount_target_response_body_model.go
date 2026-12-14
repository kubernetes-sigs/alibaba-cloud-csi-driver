// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetProtocolMountTargetResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetNextToken(v string) *GetProtocolMountTargetResponseBody
	GetNextToken() *string
	SetProtocolMountTarget(v *GetProtocolMountTargetResponseBodyProtocolMountTarget) *GetProtocolMountTargetResponseBody
	GetProtocolMountTarget() *GetProtocolMountTargetResponseBodyProtocolMountTarget
	SetRequestId(v string) *GetProtocolMountTargetResponseBody
	GetRequestId() *string
}

type GetProtocolMountTargetResponseBody struct {
	// The next token. If the response is truncated, you can use NextToken to send another request to retrieve the remaining results.
	//
	// example:
	//
	// M18xMA==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The information about the protocol service export directory.
	ProtocolMountTarget *GetProtocolMountTargetResponseBodyProtocolMountTarget `json:"ProtocolMountTarget,omitempty" xml:"ProtocolMountTarget,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// 6299428C-3861-435D-AE54-9B330A00****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetProtocolMountTargetResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetProtocolMountTargetResponseBody) GoString() string {
	return s.String()
}

func (s *GetProtocolMountTargetResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *GetProtocolMountTargetResponseBody) GetProtocolMountTarget() *GetProtocolMountTargetResponseBodyProtocolMountTarget {
	return s.ProtocolMountTarget
}

func (s *GetProtocolMountTargetResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetProtocolMountTargetResponseBody) SetNextToken(v string) *GetProtocolMountTargetResponseBody {
	s.NextToken = &v
	return s
}

func (s *GetProtocolMountTargetResponseBody) SetProtocolMountTarget(v *GetProtocolMountTargetResponseBodyProtocolMountTarget) *GetProtocolMountTargetResponseBody {
	s.ProtocolMountTarget = v
	return s
}

func (s *GetProtocolMountTargetResponseBody) SetRequestId(v string) *GetProtocolMountTargetResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetProtocolMountTargetResponseBody) Validate() error {
	if s.ProtocolMountTarget != nil {
		if err := s.ProtocolMountTarget.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetProtocolMountTargetResponseBodyProtocolMountTarget struct {
	// The name of the permission group.
	//
	// Default permission group: DEFAULT_VPC_GROUP_NAME.
	//
	// example:
	//
	// DEFAULT_VPC_GROUP_NAME
	AccessGroupName *string `json:"AccessGroupName,omitempty" xml:"AccessGroupName,omitempty"`
	// The time when the export directory was created.
	//
	// Format: yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2025-12-22 17:49:25
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the protocol service export directory.
	//
	// example:
	//
	// The description of this protocol service export directory
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the export directory.
	//
	// example:
	//
	// exp-19abf5beab8d****
	ExportId *string `json:"ExportId,omitempty" xml:"ExportId,omitempty"`
	// The fileset ID.
	//
	// example:
	//
	// fset-299b4ca04de8****
	FsetId *string `json:"FsetId,omitempty" xml:"FsetId,omitempty"`
	// The path of the queried CPFS directory.
	//
	// Format:
	//
	// - The path must be 1 to 1,024 characters in length.
	//
	// - The path must be encoded in UTF-8.
	//
	// - The path must start and end with a forward slash (/). The root directory is `/`.
	//
	// example:
	//
	// /
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The domain name of the protocol service export directory.
	//
	// example:
	//
	// cpfs-0229cb80bcc0****-x******.cn-*****.cpfs.aliyuncs.com
	ProtocolMountTargetDomain *string `json:"ProtocolMountTargetDomain,omitempty" xml:"ProtocolMountTargetDomain,omitempty"`
	// The protocol type of the file system.
	//
	// Valid values:
	//
	// - NFS: NFS file protocol.
	//
	// - SMB: SMB file protocol.
	//
	// - cpfs: The protocol type supported by CPFS file systems.
	//
	// example:
	//
	// NFS
	ProtocolType *string `json:"ProtocolType,omitempty" xml:"ProtocolType,omitempty"`
	// The status of the protocol service export directory. Valid values:
	//
	// - CREATING: The export directory is being created.
	//
	// - AVAILABLE: The export directory is available.
	//
	// - MODIFYING: The export directory is being modified.
	//
	// - DELETING: The export directory is being deleted.
	//
	// - STOPPING: The export directory is being stopped.
	//
	// example:
	//
	// AVAILABLE
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the vSwitch to which the protocol service export directory belongs.
	//
	// example:
	//
	// vsw-8vb2qjnxs6hiobzve****
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The IDs of the vSwitches to which the protocol service export directory belongs.
	VSwitchIds []*string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty" type:"Repeated"`
	// The ID of the VPC to which the protocol service export directory belongs.
	//
	// example:
	//
	// vpc-bp1h5mxoqfuo3xurf****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s GetProtocolMountTargetResponseBodyProtocolMountTarget) String() string {
	return dara.Prettify(s)
}

func (s GetProtocolMountTargetResponseBodyProtocolMountTarget) GoString() string {
	return s.String()
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) GetAccessGroupName() *string {
	return s.AccessGroupName
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) GetDescription() *string {
	return s.Description
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) GetExportId() *string {
	return s.ExportId
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) GetFsetId() *string {
	return s.FsetId
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) GetPath() *string {
	return s.Path
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) GetProtocolMountTargetDomain() *string {
	return s.ProtocolMountTargetDomain
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) GetProtocolType() *string {
	return s.ProtocolType
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) GetStatus() *string {
	return s.Status
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) GetVpcId() *string {
	return s.VpcId
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) SetAccessGroupName(v string) *GetProtocolMountTargetResponseBodyProtocolMountTarget {
	s.AccessGroupName = &v
	return s
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) SetCreateTime(v string) *GetProtocolMountTargetResponseBodyProtocolMountTarget {
	s.CreateTime = &v
	return s
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) SetDescription(v string) *GetProtocolMountTargetResponseBodyProtocolMountTarget {
	s.Description = &v
	return s
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) SetExportId(v string) *GetProtocolMountTargetResponseBodyProtocolMountTarget {
	s.ExportId = &v
	return s
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) SetFsetId(v string) *GetProtocolMountTargetResponseBodyProtocolMountTarget {
	s.FsetId = &v
	return s
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) SetPath(v string) *GetProtocolMountTargetResponseBodyProtocolMountTarget {
	s.Path = &v
	return s
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) SetProtocolMountTargetDomain(v string) *GetProtocolMountTargetResponseBodyProtocolMountTarget {
	s.ProtocolMountTargetDomain = &v
	return s
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) SetProtocolType(v string) *GetProtocolMountTargetResponseBodyProtocolMountTarget {
	s.ProtocolType = &v
	return s
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) SetStatus(v string) *GetProtocolMountTargetResponseBodyProtocolMountTarget {
	s.Status = &v
	return s
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) SetVSwitchId(v string) *GetProtocolMountTargetResponseBodyProtocolMountTarget {
	s.VSwitchId = &v
	return s
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) SetVSwitchIds(v []*string) *GetProtocolMountTargetResponseBodyProtocolMountTarget {
	s.VSwitchIds = v
	return s
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) SetVpcId(v string) *GetProtocolMountTargetResponseBodyProtocolMountTarget {
	s.VpcId = &v
	return s
}

func (s *GetProtocolMountTargetResponseBodyProtocolMountTarget) Validate() error {
	return dara.Validate(s)
}
