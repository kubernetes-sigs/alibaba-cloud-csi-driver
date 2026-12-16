// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLifecyclePolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeleteRules(v []*CreateLifecyclePolicyRequestDeleteRules) *CreateLifecyclePolicyRequest
	GetDeleteRules() []*CreateLifecyclePolicyRequestDeleteRules
	SetDescription(v string) *CreateLifecyclePolicyRequest
	GetDescription() *string
	SetFileSystemId(v string) *CreateLifecyclePolicyRequest
	GetFileSystemId() *string
	SetLifecyclePolicyName(v string) *CreateLifecyclePolicyRequest
	GetLifecyclePolicyName() *string
	SetLifecyclePolicyType(v string) *CreateLifecyclePolicyRequest
	GetLifecyclePolicyType() *string
	SetLifecycleRuleName(v string) *CreateLifecyclePolicyRequest
	GetLifecycleRuleName() *string
	SetPath(v string) *CreateLifecyclePolicyRequest
	GetPath() *string
	SetPaths(v []*string) *CreateLifecyclePolicyRequest
	GetPaths() []*string
	SetRetrieveRules(v []*CreateLifecyclePolicyRequestRetrieveRules) *CreateLifecyclePolicyRequest
	GetRetrieveRules() []*CreateLifecyclePolicyRequestRetrieveRules
	SetStorageType(v string) *CreateLifecyclePolicyRequest
	GetStorageType() *string
	SetTransitRules(v []*CreateLifecyclePolicyRequestTransitRules) *CreateLifecyclePolicyRequest
	GetTransitRules() []*CreateLifecyclePolicyRequestTransitRules
}

type CreateLifecyclePolicyRequest struct {
	// The file data expiration and deletion rules. You can configure up to one rule.
	DeleteRules []*CreateLifecyclePolicyRequestDeleteRules `json:"DeleteRules,omitempty" xml:"DeleteRules,omitempty" type:"Repeated"`
	// The description of the lifecycle policy.
	//
	// Format:
	//
	// The description must be 3 to 64 characters in length, and must start with a letter. It can contain letters, digits, underscores (_), and hyphens (-).
	//
	// > This parameter is supported only by CPFS for Lingjun.
	//
	// example:
	//
	// Description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the file system.
	//
	// This parameter is required.
	//
	// example:
	//
	// 31a8e4****
	FileSystemId *string `json:"FileSystemId,omitempty" xml:"FileSystemId,omitempty"`
	// The lifecycle management policy name. The name must be 3 to 64 characters in length, and must start with an uppercase letter or a lowercase letter. It can contain letters, digits, underscores (_), and hyphens (-).
	//
	// > This parameter is required for General-purpose NAS, but not required for CPFS for Lingjun.
	//
	// example:
	//
	// lifecyclepolicy_01
	LifecyclePolicyName *string `json:"LifecyclePolicyName,omitempty" xml:"LifecyclePolicyName,omitempty"`
	// The policy type.
	//
	// - Auto: Automatically executed. This is the default value.
	//
	// - OnDemand: Executed on demand.
	//
	// example:
	//
	// Auto
	LifecyclePolicyType *string `json:"LifecyclePolicyType,omitempty" xml:"LifecyclePolicyType,omitempty"`
	// The management rule associated with the lifecycle management policy. This parameter is supported only by General-purpose NAS.
	//
	// Valid values:
	//
	// - DEFAULT_ATIME_14: Files that have not been accessed for 14 days.
	//
	// - DEFAULT_ATIME_30: Files that have not been accessed for 30 days.
	//
	// - DEFAULT_ATIME_60: Files that have not been accessed for 60 days.
	//
	// - DEFAULT_ATIME_90: Files that have not been accessed for 90 days.
	//
	// - DEFAULT_ATIME_180: Files that have not been accessed for 180 days. DEFAULT_ATIME_180 is supported only when StorageType is set to Archive.
	//
	// > - If an IA storage class policy is already configured for the directory, the time specified in the archive policy must be longer than that in the IA storage class policy when you configure an archive policy.
	//
	// > - This parameter is supported only by General-purpose NAS.
	//
	// example:
	//
	// DEFAULT_ATIME_14
	LifecycleRuleName *string `json:"LifecycleRuleName,omitempty" xml:"LifecycleRuleName,omitempty"`
	// The absolute path of the directory associated with the lifecycle management policy. This parameter is supported only by General-purpose NAS.
	//
	// - General-purpose NAS supports associating only a single directory. The path must start with a forward slash (/) and must be an existing path in the mount target.
	//
	// > This parameter is supported only by General-purpose NAS. For General-purpose NAS, we recommend that you configure Paths.N to associate multiple directories at the same time.
	//
	// > - You must specify either Path or Paths, but not both.
	//
	// example:
	//
	// /pathway/to/folder
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The absolute paths of the directories associated with the lifecycle management policy.
	//
	// example:
	//
	// "/path1", "/path2"
	Paths []*string `json:"Paths,omitempty" xml:"Paths,omitempty" type:"Repeated"`
	// The file data retrieval rules. You can configure up to one rule.
	//
	// > This parameter is supported only by CPFS for Lingjun file systems.
	//
	// > If LifecyclePolicyType is set to OnDemand, you must specify at least one of the active transit rules (TransitRules) and retrieval rules (RetrieveRules).
	RetrieveRules []*CreateLifecyclePolicyRequestRetrieveRules `json:"RetrieveRules,omitempty" xml:"RetrieveRules,omitempty" type:"Repeated"`
	// The tiered storage class.
	//
	// - InfrequentAccess: IA storage class.
	//
	// - Archive: Archive storage class.
	//
	// > General-purpose NAS supports both InfrequentAccess and Archive. CPFS for Lingjun supports only InfrequentAccess.
	//
	// This parameter is required.
	//
	// example:
	//
	// InfrequentAccess
	StorageType *string `json:"StorageType,omitempty" xml:"StorageType,omitempty"`
	// The file data transit rules. You can configure up to one rule.
	//
	// > This parameter is supported only when LifecyclePolicyType is set to Auto for CPFS for Lingjun file systems.
	TransitRules []*CreateLifecyclePolicyRequestTransitRules `json:"TransitRules,omitempty" xml:"TransitRules,omitempty" type:"Repeated"`
}

func (s CreateLifecyclePolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateLifecyclePolicyRequest) GoString() string {
	return s.String()
}

func (s *CreateLifecyclePolicyRequest) GetDeleteRules() []*CreateLifecyclePolicyRequestDeleteRules {
	return s.DeleteRules
}

func (s *CreateLifecyclePolicyRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateLifecyclePolicyRequest) GetFileSystemId() *string {
	return s.FileSystemId
}

func (s *CreateLifecyclePolicyRequest) GetLifecyclePolicyName() *string {
	return s.LifecyclePolicyName
}

func (s *CreateLifecyclePolicyRequest) GetLifecyclePolicyType() *string {
	return s.LifecyclePolicyType
}

func (s *CreateLifecyclePolicyRequest) GetLifecycleRuleName() *string {
	return s.LifecycleRuleName
}

func (s *CreateLifecyclePolicyRequest) GetPath() *string {
	return s.Path
}

func (s *CreateLifecyclePolicyRequest) GetPaths() []*string {
	return s.Paths
}

func (s *CreateLifecyclePolicyRequest) GetRetrieveRules() []*CreateLifecyclePolicyRequestRetrieveRules {
	return s.RetrieveRules
}

func (s *CreateLifecyclePolicyRequest) GetStorageType() *string {
	return s.StorageType
}

func (s *CreateLifecyclePolicyRequest) GetTransitRules() []*CreateLifecyclePolicyRequestTransitRules {
	return s.TransitRules
}

func (s *CreateLifecyclePolicyRequest) SetDeleteRules(v []*CreateLifecyclePolicyRequestDeleteRules) *CreateLifecyclePolicyRequest {
	s.DeleteRules = v
	return s
}

func (s *CreateLifecyclePolicyRequest) SetDescription(v string) *CreateLifecyclePolicyRequest {
	s.Description = &v
	return s
}

func (s *CreateLifecyclePolicyRequest) SetFileSystemId(v string) *CreateLifecyclePolicyRequest {
	s.FileSystemId = &v
	return s
}

func (s *CreateLifecyclePolicyRequest) SetLifecyclePolicyName(v string) *CreateLifecyclePolicyRequest {
	s.LifecyclePolicyName = &v
	return s
}

func (s *CreateLifecyclePolicyRequest) SetLifecyclePolicyType(v string) *CreateLifecyclePolicyRequest {
	s.LifecyclePolicyType = &v
	return s
}

func (s *CreateLifecyclePolicyRequest) SetLifecycleRuleName(v string) *CreateLifecyclePolicyRequest {
	s.LifecycleRuleName = &v
	return s
}

func (s *CreateLifecyclePolicyRequest) SetPath(v string) *CreateLifecyclePolicyRequest {
	s.Path = &v
	return s
}

func (s *CreateLifecyclePolicyRequest) SetPaths(v []*string) *CreateLifecyclePolicyRequest {
	s.Paths = v
	return s
}

func (s *CreateLifecyclePolicyRequest) SetRetrieveRules(v []*CreateLifecyclePolicyRequestRetrieveRules) *CreateLifecyclePolicyRequest {
	s.RetrieveRules = v
	return s
}

func (s *CreateLifecyclePolicyRequest) SetStorageType(v string) *CreateLifecyclePolicyRequest {
	s.StorageType = &v
	return s
}

func (s *CreateLifecyclePolicyRequest) SetTransitRules(v []*CreateLifecyclePolicyRequestTransitRules) *CreateLifecyclePolicyRequest {
	s.TransitRules = v
	return s
}

func (s *CreateLifecyclePolicyRequest) Validate() error {
	if s.DeleteRules != nil {
		for _, item := range s.DeleteRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RetrieveRules != nil {
		for _, item := range s.RetrieveRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.TransitRules != nil {
		for _, item := range s.TransitRules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateLifecyclePolicyRequestDeleteRules struct {
	// The attribute of the rule.
	//
	// Valid values:
	//
	// - Atime: The access time of the file.
	//
	// example:
	//
	// Atime
	Attribute *string `json:"Attribute,omitempty" xml:"Attribute,omitempty"`
	// The threshold of the rule.
	//
	// Valid values:
	//
	// - When Attribute is set to Atime, the value indicates the number of days a file has not been accessed. Valid values: 1 to 365.
	//
	// example:
	//
	// 1
	Threshold *string `json:"Threshold,omitempty" xml:"Threshold,omitempty"`
}

func (s CreateLifecyclePolicyRequestDeleteRules) String() string {
	return dara.Prettify(s)
}

func (s CreateLifecyclePolicyRequestDeleteRules) GoString() string {
	return s.String()
}

func (s *CreateLifecyclePolicyRequestDeleteRules) GetAttribute() *string {
	return s.Attribute
}

func (s *CreateLifecyclePolicyRequestDeleteRules) GetThreshold() *string {
	return s.Threshold
}

func (s *CreateLifecyclePolicyRequestDeleteRules) SetAttribute(v string) *CreateLifecyclePolicyRequestDeleteRules {
	s.Attribute = &v
	return s
}

func (s *CreateLifecyclePolicyRequestDeleteRules) SetThreshold(v string) *CreateLifecyclePolicyRequestDeleteRules {
	s.Threshold = &v
	return s
}

func (s *CreateLifecyclePolicyRequestDeleteRules) Validate() error {
	return dara.Validate(s)
}

type CreateLifecyclePolicyRequestRetrieveRules struct {
	// The attribute of the rule. Valid values:
	//
	// - RetrieveType: The retrieval method.
	//
	// example:
	//
	// RetrieveType
	Attribute *string `json:"Attribute,omitempty" xml:"Attribute,omitempty"`
	// The threshold of the rule. Valid values:
	//
	// - RetrieveType
	//
	//     - AfterVisit: Supported when LifecyclePolicyType is set to Auto. It indicates best-effort recall on visit.
	//
	//     - All: Supported when LifecyclePolicyType is set to OnDemand. It indicates retrieving all files.
	//
	// example:
	//
	// All
	Threshold *string `json:"Threshold,omitempty" xml:"Threshold,omitempty"`
}

func (s CreateLifecyclePolicyRequestRetrieveRules) String() string {
	return dara.Prettify(s)
}

func (s CreateLifecyclePolicyRequestRetrieveRules) GoString() string {
	return s.String()
}

func (s *CreateLifecyclePolicyRequestRetrieveRules) GetAttribute() *string {
	return s.Attribute
}

func (s *CreateLifecyclePolicyRequestRetrieveRules) GetThreshold() *string {
	return s.Threshold
}

func (s *CreateLifecyclePolicyRequestRetrieveRules) SetAttribute(v string) *CreateLifecyclePolicyRequestRetrieveRules {
	s.Attribute = &v
	return s
}

func (s *CreateLifecyclePolicyRequestRetrieveRules) SetThreshold(v string) *CreateLifecyclePolicyRequestRetrieveRules {
	s.Threshold = &v
	return s
}

func (s *CreateLifecyclePolicyRequestRetrieveRules) Validate() error {
	return dara.Validate(s)
}

type CreateLifecyclePolicyRequestTransitRules struct {
	// The attribute of the rule.
	//
	// Valid values:
	//
	// - Atime: The access time of the file.
	//
	// example:
	//
	// Atime
	Attribute *string `json:"Attribute,omitempty" xml:"Attribute,omitempty"`
	// The threshold of the rule.
	//
	// Valid values:
	//
	// - When Attribute is set to Atime, the value indicates the number of days a file has not been accessed. Valid values: 0 to 365.
	//
	// example:
	//
	// 3
	Threshold *string `json:"Threshold,omitempty" xml:"Threshold,omitempty"`
}

func (s CreateLifecyclePolicyRequestTransitRules) String() string {
	return dara.Prettify(s)
}

func (s CreateLifecyclePolicyRequestTransitRules) GoString() string {
	return s.String()
}

func (s *CreateLifecyclePolicyRequestTransitRules) GetAttribute() *string {
	return s.Attribute
}

func (s *CreateLifecyclePolicyRequestTransitRules) GetThreshold() *string {
	return s.Threshold
}

func (s *CreateLifecyclePolicyRequestTransitRules) SetAttribute(v string) *CreateLifecyclePolicyRequestTransitRules {
	s.Attribute = &v
	return s
}

func (s *CreateLifecyclePolicyRequestTransitRules) SetThreshold(v string) *CreateLifecyclePolicyRequestTransitRules {
	s.Threshold = &v
	return s
}

func (s *CreateLifecyclePolicyRequestTransitRules) Validate() error {
	return dara.Validate(s)
}
