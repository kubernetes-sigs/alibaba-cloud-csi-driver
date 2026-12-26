// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSpecificationsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DescribeSpecificationsResponseBody
	GetRequestId() *string
	SetSpecifications(v *DescribeSpecificationsResponseBodySpecifications) *DescribeSpecificationsResponseBody
	GetSpecifications() *DescribeSpecificationsResponseBodySpecifications
}

type DescribeSpecificationsResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// BC7C825C-5F65-4B56-BEF6-98C56C7C****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The collection of available specification configurations.
	Specifications *DescribeSpecificationsResponseBodySpecifications `json:"Specifications,omitempty" xml:"Specifications,omitempty" type:"Struct"`
}

func (s DescribeSpecificationsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSpecificationsResponseBody) GetSpecifications() *DescribeSpecificationsResponseBodySpecifications {
	return s.Specifications
}

func (s *DescribeSpecificationsResponseBody) SetRequestId(v string) *DescribeSpecificationsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSpecificationsResponseBody) SetSpecifications(v *DescribeSpecificationsResponseBodySpecifications) *DescribeSpecificationsResponseBody {
	s.Specifications = v
	return s
}

func (s *DescribeSpecificationsResponseBody) Validate() error {
	if s.Specifications != nil {
		if err := s.Specifications.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecifications struct {
	Specification *DescribeSpecificationsResponseBodySpecificationsSpecification `json:"Specification,omitempty" xml:"Specification,omitempty" type:"Struct"`
}

func (s DescribeSpecificationsResponseBodySpecifications) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecifications) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecifications) GetSpecification() *DescribeSpecificationsResponseBodySpecificationsSpecification {
	return s.Specification
}

func (s *DescribeSpecificationsResponseBodySpecifications) SetSpecification(v *DescribeSpecificationsResponseBodySpecificationsSpecification) *DescribeSpecificationsResponseBodySpecifications {
	s.Specification = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecifications) Validate() error {
	if s.Specification != nil {
		if err := s.Specification.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecification struct {
	Specification []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification `json:"Specification,omitempty" xml:"Specification,omitempty" type:"Repeated"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecification) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecification) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecification) GetSpecification() []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification {
	return s.Specification
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecification) SetSpecification(v []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) *DescribeSpecificationsResponseBodySpecificationsSpecification {
	s.Specification = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecification) Validate() error {
	if s.Specification != nil {
		for _, item := range s.Specification {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification struct {
	Invisible *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisible `json:"Invisible,omitempty" xml:"Invisible,omitempty" type:"Struct"`
	Key       *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKey       `json:"Key,omitempty" xml:"Key,omitempty" type:"Struct"`
	Name      *string                                                                              `json:"Name,omitempty" xml:"Name,omitempty"`
	Override  *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverride  `json:"Override,omitempty" xml:"Override,omitempty" type:"Struct"`
	Relation  *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelation  `json:"Relation,omitempty" xml:"Relation,omitempty" type:"Struct"`
	Value     *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue     `json:"Value,omitempty" xml:"Value,omitempty" type:"Struct"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) GetInvisible() *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisible {
	return s.Invisible
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) GetKey() *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKey {
	return s.Key
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) GetName() *string {
	return s.Name
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) GetOverride() *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverride {
	return s.Override
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) GetRelation() *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelation {
	return s.Relation
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) GetValue() *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue {
	return s.Value
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) SetInvisible(v *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisible) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification {
	s.Invisible = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) SetKey(v *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKey) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification {
	s.Key = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) SetName(v string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification {
	s.Name = &v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) SetOverride(v *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverride) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification {
	s.Override = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) SetRelation(v *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelation) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification {
	s.Relation = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) SetValue(v *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification {
	s.Value = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecification) Validate() error {
	if s.Invisible != nil {
		if err := s.Invisible.Validate(); err != nil {
			return err
		}
	}
	if s.Key != nil {
		if err := s.Key.Validate(); err != nil {
			return err
		}
	}
	if s.Override != nil {
		if err := s.Override.Validate(); err != nil {
			return err
		}
	}
	if s.Relation != nil {
		if err := s.Relation.Validate(); err != nil {
			return err
		}
	}
	if s.Value != nil {
		if err := s.Value.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisible struct {
	Invisible []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisible `json:"Invisible,omitempty" xml:"Invisible,omitempty" type:"Repeated"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisible) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisible) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisible) GetInvisible() []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisible {
	return s.Invisible
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisible) SetInvisible(v []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisible) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisible {
	s.Invisible = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisible) Validate() error {
	if s.Invisible != nil {
		for _, item := range s.Invisible {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisible struct {
	Condition *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleCondition `json:"Condition,omitempty" xml:"Condition,omitempty" type:"Struct"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisible) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisible) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisible) GetCondition() *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleCondition {
	return s.Condition
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisible) SetCondition(v *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleCondition) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisible {
	s.Condition = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisible) Validate() error {
	if s.Condition != nil {
		if err := s.Condition.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleCondition struct {
	Condition []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleConditionCondition `json:"Condition,omitempty" xml:"Condition,omitempty" type:"Repeated"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleCondition) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleCondition) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleCondition) GetCondition() []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleConditionCondition {
	return s.Condition
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleCondition) SetCondition(v []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleConditionCondition) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleCondition {
	s.Condition = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleCondition) Validate() error {
	if s.Condition != nil {
		for _, item := range s.Condition {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleConditionCondition struct {
	ConditionName   *string `json:"ConditionName,omitempty" xml:"ConditionName,omitempty"`
	ConditionOption *string `json:"ConditionOption,omitempty" xml:"ConditionOption,omitempty"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleConditionCondition) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleConditionCondition) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleConditionCondition) GetConditionName() *string {
	return s.ConditionName
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleConditionCondition) GetConditionOption() *string {
	return s.ConditionOption
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleConditionCondition) SetConditionName(v string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleConditionCondition {
	s.ConditionName = &v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleConditionCondition) SetConditionOption(v string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleConditionCondition {
	s.ConditionOption = &v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationInvisibleInvisibleConditionCondition) Validate() error {
	return dara.Validate(s)
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKey struct {
	Name   *string                                                                              `json:"Name,omitempty" xml:"Name,omitempty"`
	Option *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKeyOption `json:"Option,omitempty" xml:"Option,omitempty" type:"Struct"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKey) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKey) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKey) GetName() *string {
	return s.Name
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKey) GetOption() *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKeyOption {
	return s.Option
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKey) SetName(v string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKey {
	s.Name = &v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKey) SetOption(v *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKeyOption) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKey {
	s.Option = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKey) Validate() error {
	if s.Option != nil {
		if err := s.Option.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKeyOption struct {
	Option []*string `json:"Option,omitempty" xml:"Option,omitempty" type:"Repeated"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKeyOption) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKeyOption) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKeyOption) GetOption() []*string {
	return s.Option
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKeyOption) SetOption(v []*string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKeyOption {
	s.Option = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationKeyOption) Validate() error {
	return dara.Validate(s)
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverride struct {
	Override []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverride `json:"Override,omitempty" xml:"Override,omitempty" type:"Repeated"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverride) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverride) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverride) GetOverride() []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverride {
	return s.Override
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverride) SetOverride(v []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverride) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverride {
	s.Override = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverride) Validate() error {
	if s.Override != nil {
		for _, item := range s.Override {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverride struct {
	Condition *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideCondition `json:"Condition,omitempty" xml:"Condition,omitempty" type:"Struct"`
	Option    *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideOption    `json:"Option,omitempty" xml:"Option,omitempty" type:"Struct"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverride) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverride) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverride) GetCondition() *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideCondition {
	return s.Condition
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverride) GetOption() *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideOption {
	return s.Option
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverride) SetCondition(v *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideCondition) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverride {
	s.Condition = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverride) SetOption(v *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideOption) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverride {
	s.Option = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverride) Validate() error {
	if s.Condition != nil {
		if err := s.Condition.Validate(); err != nil {
			return err
		}
	}
	if s.Option != nil {
		if err := s.Option.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideCondition struct {
	Condition []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideConditionCondition `json:"Condition,omitempty" xml:"Condition,omitempty" type:"Repeated"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideCondition) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideCondition) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideCondition) GetCondition() []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideConditionCondition {
	return s.Condition
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideCondition) SetCondition(v []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideConditionCondition) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideCondition {
	s.Condition = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideCondition) Validate() error {
	if s.Condition != nil {
		for _, item := range s.Condition {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideConditionCondition struct {
	ConditionName   *string `json:"ConditionName,omitempty" xml:"ConditionName,omitempty"`
	ConditionOption *string `json:"ConditionOption,omitempty" xml:"ConditionOption,omitempty"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideConditionCondition) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideConditionCondition) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideConditionCondition) GetConditionName() *string {
	return s.ConditionName
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideConditionCondition) GetConditionOption() *string {
	return s.ConditionOption
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideConditionCondition) SetConditionName(v string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideConditionCondition {
	s.ConditionName = &v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideConditionCondition) SetConditionOption(v string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideConditionCondition {
	s.ConditionOption = &v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideConditionCondition) Validate() error {
	return dara.Validate(s)
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideOption struct {
	Option []*string `json:"Option,omitempty" xml:"Option,omitempty" type:"Repeated"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideOption) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideOption) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideOption) GetOption() []*string {
	return s.Option
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideOption) SetOption(v []*string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideOption {
	s.Option = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationOverrideOverrideOption) Validate() error {
	return dara.Validate(s)
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelation struct {
	Relation []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelation `json:"Relation,omitempty" xml:"Relation,omitempty" type:"Repeated"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelation) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelation) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelation) GetRelation() []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelation {
	return s.Relation
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelation) SetRelation(v []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelation) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelation {
	s.Relation = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelation) Validate() error {
	if s.Relation != nil {
		for _, item := range s.Relation {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelation struct {
	RelationName *string                                                                                                 `json:"RelationName,omitempty" xml:"RelationName,omitempty"`
	RelationShip *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShip `json:"RelationShip,omitempty" xml:"RelationShip,omitempty" type:"Struct"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelation) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelation) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelation) GetRelationName() *string {
	return s.RelationName
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelation) GetRelationShip() *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShip {
	return s.RelationShip
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelation) SetRelationName(v string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelation {
	s.RelationName = &v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelation) SetRelationShip(v *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShip) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelation {
	s.RelationShip = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelation) Validate() error {
	if s.RelationShip != nil {
		if err := s.RelationShip.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShip struct {
	RelationShip []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShip `json:"RelationShip,omitempty" xml:"RelationShip,omitempty" type:"Repeated"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShip) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShip) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShip) GetRelationShip() []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShip {
	return s.RelationShip
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShip) SetRelationShip(v []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShip) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShip {
	s.RelationShip = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShip) Validate() error {
	if s.RelationShip != nil {
		for _, item := range s.RelationShip {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShip struct {
	Key   *string                                                                                                                  `json:"Key,omitempty" xml:"Key,omitempty"`
	Value *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShipValue `json:"Value,omitempty" xml:"Value,omitempty" type:"Struct"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShip) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShip) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShip) GetKey() *string {
	return s.Key
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShip) GetValue() *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShipValue {
	return s.Value
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShip) SetKey(v string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShip {
	s.Key = &v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShip) SetValue(v *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShipValue) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShip {
	s.Value = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShip) Validate() error {
	if s.Value != nil {
		if err := s.Value.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShipValue struct {
	Value []*string `json:"Value,omitempty" xml:"Value,omitempty" type:"Repeated"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShipValue) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShipValue) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShipValue) GetValue() []*string {
	return s.Value
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShipValue) SetValue(v []*string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShipValue {
	s.Value = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationRelationRelationRelationShipRelationShipValue) Validate() error {
	return dara.Validate(s)
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue struct {
	Definition *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinition `json:"Definition,omitempty" xml:"Definition,omitempty" type:"Struct"`
	Name       *string                                                                                    `json:"Name,omitempty" xml:"Name,omitempty"`
	Option     *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueOption     `json:"Option,omitempty" xml:"Option,omitempty" type:"Struct"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue) GetDefinition() *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinition {
	return s.Definition
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue) GetName() *string {
	return s.Name
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue) GetOption() *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueOption {
	return s.Option
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue) SetDefinition(v *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinition) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue {
	s.Definition = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue) SetName(v string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue {
	s.Name = &v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue) SetOption(v *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueOption) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue {
	s.Option = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValue) Validate() error {
	if s.Definition != nil {
		if err := s.Definition.Validate(); err != nil {
			return err
		}
	}
	if s.Option != nil {
		if err := s.Option.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinition struct {
	Definition []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinition `json:"Definition,omitempty" xml:"Definition,omitempty" type:"Repeated"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinition) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinition) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinition) GetDefinition() []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinition {
	return s.Definition
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinition) SetDefinition(v []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinition) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinition {
	s.Definition = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinition) Validate() error {
	if s.Definition != nil {
		for _, item := range s.Definition {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinition struct {
	OptionName *string                                                                                                       `json:"OptionName,omitempty" xml:"OptionName,omitempty"`
	Parameter  *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameter `json:"Parameter,omitempty" xml:"Parameter,omitempty" type:"Struct"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinition) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinition) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinition) GetOptionName() *string {
	return s.OptionName
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinition) GetParameter() *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameter {
	return s.Parameter
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinition) SetOptionName(v string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinition {
	s.OptionName = &v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinition) SetParameter(v *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameter) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinition {
	s.Parameter = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinition) Validate() error {
	if s.Parameter != nil {
		if err := s.Parameter.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameter struct {
	Parameter []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameterParameter `json:"Parameter,omitempty" xml:"Parameter,omitempty" type:"Repeated"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameter) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameter) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameter) GetParameter() []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameterParameter {
	return s.Parameter
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameter) SetParameter(v []*DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameterParameter) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameter {
	s.Parameter = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameter) Validate() error {
	if s.Parameter != nil {
		for _, item := range s.Parameter {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameterParameter struct {
	ParameterName *string `json:"ParameterName,omitempty" xml:"ParameterName,omitempty"`
	Value         *int64  `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameterParameter) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameterParameter) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameterParameter) GetParameterName() *string {
	return s.ParameterName
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameterParameter) GetValue() *int64 {
	return s.Value
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameterParameter) SetParameterName(v string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameterParameter {
	s.ParameterName = &v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameterParameter) SetValue(v int64) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameterParameter {
	s.Value = &v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueDefinitionDefinitionParameterParameter) Validate() error {
	return dara.Validate(s)
}

type DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueOption struct {
	Option []*string `json:"Option,omitempty" xml:"Option,omitempty" type:"Repeated"`
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueOption) String() string {
	return dara.Prettify(s)
}

func (s DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueOption) GoString() string {
	return s.String()
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueOption) GetOption() []*string {
	return s.Option
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueOption) SetOption(v []*string) *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueOption {
	s.Option = v
	return s
}

func (s *DescribeSpecificationsResponseBodySpecificationsSpecificationSpecificationValueOption) Validate() error {
	return dara.Validate(s)
}
