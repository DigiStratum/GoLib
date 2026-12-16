package field

/*
An ObjectField encapsulates the properties of a single field for a given Object
*/

import (
	"encoding/json"
)

type ObjectFieldIfc interface {
	GetName() string
	GetType() *ObjectFieldType
	SetType(ofType ObjectFieldTypeIfc)
	GetValue() *string
	SetValue(value *string)
}

// Association of Type and value for a single Object Field
type ObjectField struct {
	name   string
	ofType ObjectFieldTypeIfc
	value  *string // Significance varies with Type
}

// -------------------------------------------------------------------------------------------------
// Factory Functions
// -------------------------------------------------------------------------------------------------

func NewObjectField(name string) *ObjectField {
	return &ObjectField{
		name:   name,
		ofType: NewObjectFieldType(),
	}
}

// -------------------------------------------------------------------------------------------------
// ObjectFieldIfc Public Interface
// -------------------------------------------------------------------------------------------------

func (r ObjectField) GetName() string {
	return r.name
}

func (r *ObjectField) SetName(name string) {
	r.name = name
}

func (r ObjectField) GetType() *ObjectFieldType {
	return NewObjectFieldTypeFromOFType(r.ofType.GetType())
}

func (r *ObjectField) SetType(ofType ObjectFieldTypeIfc) {
	r.ofType = ofType
}

func (r ObjectField) GetValue() *string {
	return r.value
}

func (r *ObjectField) SetValue(value *string) {
	r.value = value
}

// -------------------------------------------------------------------------------------------------
// MarshalJSON Public Interface
// -------------------------------------------------------------------------------------------------

func (r *ObjectField) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type  string  `json:"Type"`
		Value *string `json:"Value"`
	}{
		Type:  r.ofType.ToString(),
		Value: r.value,
	})
}

func (r *ObjectField) UnmarshalJSON(value []byte) error {
	var field struct {
		Type  string  `json:"Type"`
		Value *string `json:"Value"`
	}
	if err := json.Unmarshal(value, &field); err != nil {
		return err
	}
	r.ofType = NewObjectFieldTypeFromString(field.Type)
	r.value = field.Value
	return nil
}
