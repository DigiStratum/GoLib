package field

import (
	"encoding/json"
	"testing"

	. "github.com/DigiStratum/GoLib/Testing"
)

func TestThat_ObjectField_NewObjectField_ReturnsSomething(t *testing.T) {
	// Test
	sut := NewObjectField("bogusfield")

	// Verify
	ExpectNonNil(sut, t)
}

func TestObjectFieldAccessorsAndJSONRoundTrip(t *testing.T) {
	value := `quote " and backslash \`
	field := NewObjectField("label")
	field.SetType(NewObjectFieldTypeFromOFType(OFT_TEXTUAL))
	field.SetValue(&value)

	encoded, err := json.Marshal(field)
	if err != nil {
		t.Fatal(err)
	}
	var decoded ObjectField
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.GetName() != "" {
		t.Fatalf("JSON field should not invent a field name; got %q", decoded.GetName())
	}
	decoded.SetName("label")
	if decoded.GetName() != "label" {
		t.Fatalf("GetName() = %q", decoded.GetName())
	}
	if decoded.GetType().GetType() != OFT_TEXTUAL {
		t.Fatalf("GetType() = %v, want textual", decoded.GetType().GetType())
	}
	if decoded.GetValue() == nil || *decoded.GetValue() != value {
		t.Fatalf("GetValue() = %v", decoded.GetValue())
	}
	decoded.SetValue(nil)
	if decoded.GetValue() != nil {
		t.Fatal("SetValue(nil) should clear the value")
	}
}

func TestObjectFieldUnmarshalRejectsMalformedJSON(t *testing.T) {
	var field ObjectField
	if err := json.Unmarshal([]byte(`{"Type":`), &field); err == nil {
		t.Fatal("malformed field JSON should return an error")
	}
}

func TestObjectFieldTypeMappingAndValidation(t *testing.T) {
	fieldType := NewObjectFieldTypeFromString("numeric")
	if fieldType.GetType() != OFT_NUMERIC || fieldType.ToString() != "numeric" {
		t.Fatalf("numeric type mapping = (%v, %q)", fieldType.GetType(), fieldType.ToString())
	}
	if !fieldType.IsValid(nil) {
		t.Fatal("known field types currently accept nil and arbitrary string values")
	}
	unknown := NewObjectFieldTypeFromString("does-not-exist")
	if unknown.GetType() != OFT_UNKNOWN || unknown.IsValid(nil) {
		t.Fatalf("unknown type should map to invalid OFT_UNKNOWN: %v", unknown.GetType())
	}
	invalid := NewObjectFieldTypeFromOFType(OFType(1000))
	if invalid.ToString() != "unknown type" {
		t.Fatalf("invalid type string = %q", invalid.ToString())
	}
}
