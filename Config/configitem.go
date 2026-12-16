package config

/*
A support structure for Configuration Item declaration/handling

We can supply ConfigItem's to NewConfigurable so that Configure() can be passed the custom handlers needed.

TODO:
 * Need test coverage for this mess
 * Add support for type? All incoming config values are arbitrary strings, no type enforcement
 * Are there any useful type-conversion helpers for capture funcs?
*/

import (
	"fmt"

	"github.com/DigiStratum/GoLib/Data"
)

type CaptureFunc func(value string) error
type SubsetFunc func(config ConfigIfc) error
type ValidateFunc func(value string) bool
type DataCaptureFunc func(value data.DataValueIfc) error
type DataValidateFunc func(value data.DataValueIfc) error

type ConfigItemIfc interface {
	GetName() string
	SetRequired() *configItem
	IsRequired() bool

	CanCapture() bool
	CaptureWith(captureFunc CaptureFunc) *configItem
	Capture(value *string) error

	CanCaptureSubset() bool
	CaptureSubsetWith(subsetFunc SubsetFunc) *configItem
	CaptureSubset(config ConfigIfc) error

	CanValidate() bool
	ValidateWith(validateFunc ValidateFunc) *configItem
	Validate(value string) bool

	SetDefault(value string) *configItem
}

type StructuredConfigItemIfc interface {
	ConfigItemIfc
	GetSelector() string
	SetDataDefault(value data.DataValueIfc) *configItem
	CanCaptureData() bool
	CaptureDataWith(captureFunc DataCaptureFunc) *configItem
	CaptureData(value data.DataValueIfc) error
	CanValidateData() bool
	ValidateDataWith(validateFunc DataValidateFunc) *configItem
	ValidateData(value data.DataValueIfc) error
}

type configItem struct {
	name             string
	defaultValue     string
	hasDefault       bool
	isRequired       bool
	captureFunc      CaptureFunc
	validateFunc     ValidateFunc
	subsetFunc       SubsetFunc
	dataDefaultValue data.DataValueIfc
	hasDataDefault   bool
	dataCaptureFunc  DataCaptureFunc
	dataValidateFunc DataValidateFunc
}

// -------------------------------------------------------------------------------------------------
// Factory functions
// -------------------------------------------------------------------------------------------------

func NewConfigItem(name string) *configItem {
	return &configItem{
		name: name,
	}
}

// -------------------------------------------------------------------------------------------------
// ConfigItemIfc
// -------------------------------------------------------------------------------------------------

func (r *configItem) GetName() string {
	return r.name
}

func (r *configItem) GetSelector() string {
	return r.name
}

func (r *configItem) SetRequired() *configItem {
	r.isRequired = true
	return r
}

func (r *configItem) IsRequired() bool {
	return r.isRequired
}

func (r *configItem) SetDefault(value string) *configItem {
	r.defaultValue = value
	r.hasDefault = true
	return r
}

// Capture
// -----------------------------------------------

func (r *configItem) CanCapture() bool {
	return nil != r.captureFunc
}

func (r *configItem) CaptureWith(captureFunc CaptureFunc) *configItem {
	r.captureFunc = captureFunc
	return r
}

func (r *configItem) Capture(value *string) error {
	if !r.CanCapture() {
		return fmt.Errorf(
			"No Capture function is set for configItem: %s",
			r.GetName(),
		)
	}

	// If the value is nil...
	if nil == value {
		// ... and we have a default...
		if r.hasDefault {
			// ... use it!
			return r.captureFunc(r.defaultValue)
		}

		// ... no default, yet a value is required...
		if r.isRequired {
			// ... reject it!
			return fmt.Errorf(
				"Nil value with no Default for required configItem: %s",
				r.GetName(),
			)
		}

		// ... not required, so ignore it.
		return nil
	}

	return r.captureFunc(*value)
}

// Subsets
// -----------------------------------------------

func (r *configItem) CanCaptureSubset() bool {
	return nil != r.subsetFunc
}

func (r *configItem) CaptureSubsetWith(subsetFunc SubsetFunc) *configItem {
	r.subsetFunc = subsetFunc
	return r
}

func (r *configItem) CaptureSubset(config ConfigIfc) error {
	if !r.CanCaptureSubset() {
		return fmt.Errorf(
			"No Subset Capture function is set for configItem: %s",
			r.GetName(),
		)
	}

	return r.subsetFunc(config)
}

// Validation
// -----------------------------------------------

func (r *configItem) CanValidate() bool {
	return nil != r.validateFunc
}

func (r *configItem) ValidateWith(validateFunc ValidateFunc) *configItem {
	r.validateFunc = validateFunc
	return r
}

func (r *configItem) Validate(value string) bool {
	// You're calling Validate on a ConfigItem that can't be validated? Fail.
	if !r.CanValidate() {
		return false
	}
	return r.validateFunc(value)
}

func (r *configItem) SetDataDefault(value data.DataValueIfc) *configItem {
	r.dataDefaultValue = normalizeDataValue(value)
	r.hasDataDefault = true
	return r
}

func (r *configItem) CanCaptureData() bool {
	return r.dataCaptureFunc != nil
}

func (r *configItem) CaptureDataWith(captureFunc DataCaptureFunc) *configItem {
	r.dataCaptureFunc = captureFunc
	return r
}

func (r *configItem) CaptureData(value data.DataValueIfc) error {
	if !r.CanCaptureData() {
		return fmt.Errorf("No DataValue capture function is set for configItem: %s", r.GetName())
	}
	value = normalizeDataValue(value)
	if value == nil {
		if r.hasDataDefault {
			return r.dataCaptureFunc(r.dataDefaultValue)
		}
		if r.isRequired {
			return fmt.Errorf("Nil DataValue with no Default for required configItem: %s", r.GetName())
		}
		return nil
	}
	return r.dataCaptureFunc(value)
}

func (r *configItem) CanValidateData() bool {
	return r.dataValidateFunc != nil
}

func (r *configItem) ValidateDataWith(validateFunc DataValidateFunc) *configItem {
	r.dataValidateFunc = validateFunc
	return r
}

func (r *configItem) ValidateData(value data.DataValueIfc) error {
	if !r.CanValidateData() {
		return fmt.Errorf("No DataValue validator is set for configItem: %s", r.GetName())
	}
	return r.dataValidateFunc(normalizeDataValue(value))
}

func normalizeDataValue(value data.DataValueIfc) data.DataValueIfc {
	if dataValue, ok := value.(*data.DataValue); ok && dataValue == nil {
		return nil
	}
	return value
}
