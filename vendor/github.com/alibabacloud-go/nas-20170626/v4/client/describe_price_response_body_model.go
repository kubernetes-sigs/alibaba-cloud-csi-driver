// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePriceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPrice(v *DescribePriceResponseBodyPrice) *DescribePriceResponseBody
	GetPrice() *DescribePriceResponseBodyPrice
	SetRequestId(v string) *DescribePriceResponseBody
	GetRequestId() *string
}

type DescribePriceResponseBody struct {
	// The pricing information, including the order price, commodity details, and discount rules.
	Price *DescribePriceResponseBodyPrice `json:"Price,omitempty" xml:"Price,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// D4E5F6A7-B8C9-0123-DEFA-234567890123
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribePriceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribePriceResponseBody) GoString() string {
	return s.String()
}

func (s *DescribePriceResponseBody) GetPrice() *DescribePriceResponseBodyPrice {
	return s.Price
}

func (s *DescribePriceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribePriceResponseBody) SetPrice(v *DescribePriceResponseBodyPrice) *DescribePriceResponseBody {
	s.Price = v
	return s
}

func (s *DescribePriceResponseBody) SetRequestId(v string) *DescribePriceResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribePriceResponseBody) Validate() error {
	if s.Price != nil {
		if err := s.Price.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribePriceResponseBodyPrice struct {
	// The order pricing information.
	Order *DescribePriceResponseBodyPriceOrder `json:"Order,omitempty" xml:"Order,omitempty" type:"Struct"`
	Rules *DescribePriceResponseBodyPriceRules `json:"Rules,omitempty" xml:"Rules,omitempty" type:"Struct"`
}

func (s DescribePriceResponseBodyPrice) String() string {
	return dara.Prettify(s)
}

func (s DescribePriceResponseBodyPrice) GoString() string {
	return s.String()
}

func (s *DescribePriceResponseBodyPrice) GetOrder() *DescribePriceResponseBodyPriceOrder {
	return s.Order
}

func (s *DescribePriceResponseBodyPrice) GetRules() *DescribePriceResponseBodyPriceRules {
	return s.Rules
}

func (s *DescribePriceResponseBodyPrice) SetOrder(v *DescribePriceResponseBodyPriceOrder) *DescribePriceResponseBodyPrice {
	s.Order = v
	return s
}

func (s *DescribePriceResponseBodyPrice) SetRules(v *DescribePriceResponseBodyPriceRules) *DescribePriceResponseBodyPrice {
	s.Rules = v
	return s
}

func (s *DescribePriceResponseBodyPrice) Validate() error {
	if s.Order != nil {
		if err := s.Order.Validate(); err != nil {
			return err
		}
	}
	if s.Rules != nil {
		if err := s.Rules.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribePriceResponseBodyPriceOrder struct {
	// The currency unit. Valid values:
	//
	// - CNY: Chinese Yuan.
	//
	// - USD: US Dollar.
	//
	// example:
	//
	// CNY
	Currency   *string                                        `json:"Currency,omitempty" xml:"Currency,omitempty"`
	OrderLines *DescribePriceResponseBodyPriceOrderOrderLines `json:"OrderLines,omitempty" xml:"OrderLines,omitempty" type:"Struct"`
}

func (s DescribePriceResponseBodyPriceOrder) String() string {
	return dara.Prettify(s)
}

func (s DescribePriceResponseBodyPriceOrder) GoString() string {
	return s.String()
}

func (s *DescribePriceResponseBodyPriceOrder) GetCurrency() *string {
	return s.Currency
}

func (s *DescribePriceResponseBodyPriceOrder) GetOrderLines() *DescribePriceResponseBodyPriceOrderOrderLines {
	return s.OrderLines
}

func (s *DescribePriceResponseBodyPriceOrder) SetCurrency(v string) *DescribePriceResponseBodyPriceOrder {
	s.Currency = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrder) SetOrderLines(v *DescribePriceResponseBodyPriceOrderOrderLines) *DescribePriceResponseBodyPriceOrder {
	s.OrderLines = v
	return s
}

func (s *DescribePriceResponseBodyPriceOrder) Validate() error {
	if s.OrderLines != nil {
		if err := s.OrderLines.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribePriceResponseBodyPriceOrderOrderLines struct {
	OrderLines []*DescribePriceResponseBodyPriceOrderOrderLinesOrderLines `json:"OrderLines,omitempty" xml:"OrderLines,omitempty" type:"Repeated"`
}

func (s DescribePriceResponseBodyPriceOrderOrderLines) String() string {
	return dara.Prettify(s)
}

func (s DescribePriceResponseBodyPriceOrderOrderLines) GoString() string {
	return s.String()
}

func (s *DescribePriceResponseBodyPriceOrderOrderLines) GetOrderLines() []*DescribePriceResponseBodyPriceOrderOrderLinesOrderLines {
	return s.OrderLines
}

func (s *DescribePriceResponseBodyPriceOrderOrderLines) SetOrderLines(v []*DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) *DescribePriceResponseBodyPriceOrderOrderLines {
	s.OrderLines = v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLines) Validate() error {
	if s.OrderLines != nil {
		for _, item := range s.OrderLines {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribePriceResponseBodyPriceOrderOrderLinesOrderLines struct {
	ChargeType     *string                                                                `json:"ChargeType,omitempty" xml:"ChargeType,omitempty"`
	CommodityCode  *string                                                                `json:"CommodityCode,omitempty" xml:"CommodityCode,omitempty"`
	CommodityName  *string                                                                `json:"CommodityName,omitempty" xml:"CommodityName,omitempty"`
	DiscountPrice  *float64                                                               `json:"DiscountPrice,omitempty" xml:"DiscountPrice,omitempty"`
	ModuleInstance *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstance `json:"ModuleInstance,omitempty" xml:"ModuleInstance,omitempty" type:"Struct"`
	TotalCostPrice *float64                                                               `json:"TotalCostPrice,omitempty" xml:"TotalCostPrice,omitempty"`
	TotalPrice     *float64                                                               `json:"TotalPrice,omitempty" xml:"TotalPrice,omitempty"`
}

func (s DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) String() string {
	return dara.Prettify(s)
}

func (s DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) GoString() string {
	return s.String()
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) GetChargeType() *string {
	return s.ChargeType
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) GetCommodityCode() *string {
	return s.CommodityCode
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) GetCommodityName() *string {
	return s.CommodityName
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) GetDiscountPrice() *float64 {
	return s.DiscountPrice
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) GetModuleInstance() *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstance {
	return s.ModuleInstance
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) GetTotalCostPrice() *float64 {
	return s.TotalCostPrice
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) GetTotalPrice() *float64 {
	return s.TotalPrice
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) SetChargeType(v string) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines {
	s.ChargeType = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) SetCommodityCode(v string) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines {
	s.CommodityCode = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) SetCommodityName(v string) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines {
	s.CommodityName = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) SetDiscountPrice(v float64) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines {
	s.DiscountPrice = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) SetModuleInstance(v *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstance) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines {
	s.ModuleInstance = v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) SetTotalCostPrice(v float64) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines {
	s.TotalCostPrice = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) SetTotalPrice(v float64) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines {
	s.TotalPrice = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLines) Validate() error {
	if s.ModuleInstance != nil {
		if err := s.ModuleInstance.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstance struct {
	ModuleInstance []*DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance `json:"ModuleInstance,omitempty" xml:"ModuleInstance,omitempty" type:"Repeated"`
}

func (s DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstance) String() string {
	return dara.Prettify(s)
}

func (s DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstance) GoString() string {
	return s.String()
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstance) GetModuleInstance() []*DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance {
	return s.ModuleInstance
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstance) SetModuleInstance(v []*DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstance {
	s.ModuleInstance = v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstance) Validate() error {
	if s.ModuleInstance != nil {
		for _, item := range s.ModuleInstance {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance struct {
	DiscountFee     *float64 `json:"DiscountFee,omitempty" xml:"DiscountFee,omitempty"`
	FinalUnitFee    *string  `json:"FinalUnitFee,omitempty" xml:"FinalUnitFee,omitempty"`
	ModuleCode      *string  `json:"ModuleCode,omitempty" xml:"ModuleCode,omitempty"`
	ModuleName      *string  `json:"ModuleName,omitempty" xml:"ModuleName,omitempty"`
	OriginUnitFee   *string  `json:"OriginUnitFee,omitempty" xml:"OriginUnitFee,omitempty"`
	PayFee          *float64 `json:"PayFee,omitempty" xml:"PayFee,omitempty"`
	PriceUnit       *string  `json:"PriceUnit,omitempty" xml:"PriceUnit,omitempty"`
	TotalProductFee *float64 `json:"TotalProductFee,omitempty" xml:"TotalProductFee,omitempty"`
}

func (s DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) String() string {
	return dara.Prettify(s)
}

func (s DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) GoString() string {
	return s.String()
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) GetDiscountFee() *float64 {
	return s.DiscountFee
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) GetFinalUnitFee() *string {
	return s.FinalUnitFee
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) GetModuleCode() *string {
	return s.ModuleCode
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) GetModuleName() *string {
	return s.ModuleName
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) GetOriginUnitFee() *string {
	return s.OriginUnitFee
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) GetPayFee() *float64 {
	return s.PayFee
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) GetPriceUnit() *string {
	return s.PriceUnit
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) GetTotalProductFee() *float64 {
	return s.TotalProductFee
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) SetDiscountFee(v float64) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance {
	s.DiscountFee = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) SetFinalUnitFee(v string) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance {
	s.FinalUnitFee = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) SetModuleCode(v string) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance {
	s.ModuleCode = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) SetModuleName(v string) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance {
	s.ModuleName = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) SetOriginUnitFee(v string) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance {
	s.OriginUnitFee = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) SetPayFee(v float64) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance {
	s.PayFee = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) SetPriceUnit(v string) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance {
	s.PriceUnit = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) SetTotalProductFee(v float64) *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance {
	s.TotalProductFee = &v
	return s
}

func (s *DescribePriceResponseBodyPriceOrderOrderLinesOrderLinesModuleInstanceModuleInstance) Validate() error {
	return dara.Validate(s)
}

type DescribePriceResponseBodyPriceRules struct {
	Rules []*DescribePriceResponseBodyPriceRulesRules `json:"Rules,omitempty" xml:"Rules,omitempty" type:"Repeated"`
}

func (s DescribePriceResponseBodyPriceRules) String() string {
	return dara.Prettify(s)
}

func (s DescribePriceResponseBodyPriceRules) GoString() string {
	return s.String()
}

func (s *DescribePriceResponseBodyPriceRules) GetRules() []*DescribePriceResponseBodyPriceRulesRules {
	return s.Rules
}

func (s *DescribePriceResponseBodyPriceRules) SetRules(v []*DescribePriceResponseBodyPriceRulesRules) *DescribePriceResponseBodyPriceRules {
	s.Rules = v
	return s
}

func (s *DescribePriceResponseBodyPriceRules) Validate() error {
	if s.Rules != nil {
		for _, item := range s.Rules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribePriceResponseBodyPriceRulesRules struct {
	Name       *string `json:"Name,omitempty" xml:"Name,omitempty"`
	RuleDescId *int64  `json:"RuleDescId,omitempty" xml:"RuleDescId,omitempty"`
	Title      *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s DescribePriceResponseBodyPriceRulesRules) String() string {
	return dara.Prettify(s)
}

func (s DescribePriceResponseBodyPriceRulesRules) GoString() string {
	return s.String()
}

func (s *DescribePriceResponseBodyPriceRulesRules) GetName() *string {
	return s.Name
}

func (s *DescribePriceResponseBodyPriceRulesRules) GetRuleDescId() *int64 {
	return s.RuleDescId
}

func (s *DescribePriceResponseBodyPriceRulesRules) GetTitle() *string {
	return s.Title
}

func (s *DescribePriceResponseBodyPriceRulesRules) SetName(v string) *DescribePriceResponseBodyPriceRulesRules {
	s.Name = &v
	return s
}

func (s *DescribePriceResponseBodyPriceRulesRules) SetRuleDescId(v int64) *DescribePriceResponseBodyPriceRulesRules {
	s.RuleDescId = &v
	return s
}

func (s *DescribePriceResponseBodyPriceRulesRules) SetTitle(v string) *DescribePriceResponseBodyPriceRulesRules {
	s.Title = &v
	return s
}

func (s *DescribePriceResponseBodyPriceRulesRules) Validate() error {
	return dara.Validate(s)
}
