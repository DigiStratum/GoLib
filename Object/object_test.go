package object

import (
	"encoding/json"
	"testing"

	xc "github.com/DigiStratum/GoLib/Data/transcoder"
	enc "github.com/DigiStratum/GoLib/Data/transcoder/encodingscheme"
	objf "github.com/DigiStratum/GoLib/Object/field"

	. "github.com/DigiStratum/GoLib/Testing"
)

func TestThat_Object_NewObject_ReturnsSomething(t *testing.T) {
	// Test
	sut := NewObject()

	// Verify
	ExpectNonNil(sut, t)
}

func TestThat_Object_SetContent_SetsTheContent(t *testing.T) {
	// Setup
	sut := NewObject()
	expected := "testcontent"

	// Test
	sut.SetContent(&expected)
	actual := sut.GetContent()

	// Verify
	ExpectString(expected, *actual, t)
}

func TestThat_Object_GetContent_ReturnsNil_WhenContentIsUnset(t *testing.T) {
	// Setup
	sut := NewObject()

	// Test
	actual := sut.GetContent()

	// Verify
	ExpectNil(actual, t)
}

func TestThat_Object_AddField_AddsField_WithoutError_ForGoodFieldType(t *testing.T) {
	// Setup
	sut := NewObject()
	expectedFieldName := "valid-object-field"
	expectedValue := "bogus field value"
	expectedFieldType := objf.OFT_NUMERIC
	oldcontent := "testcontent"
	sut.SetContent(&oldcontent)

	newOF := objf.NewObjectField(expectedFieldName)
	newOF.SetType(objf.NewObjectFieldTypeFromOFType(expectedFieldType))

	// Test
	sut.AddField(newOF, &expectedValue)

	// Verify
	ExpectNil(sut.GetContent(), t)
}

func TestThat_Object_AddField_AddsField_WithoutError_ForUnknownFieldType(t *testing.T) {
	// Setup
	sut := NewObject()
	expectedFieldName := "valid-object-field"
	expectedValue := "bogus field value"
	expectedFieldType := objf.OFT_UNKNOWN

	newOF := objf.NewObjectField(expectedFieldName)
	newOF.SetType(objf.NewObjectFieldTypeFromOFType(expectedFieldType))

	// Test
	sut.AddField(newOF, &expectedValue)

	// Verify
	ExpectTrue(sut.HasField(expectedFieldName), t)
}

func TestThat_Object_HasField_ReturnsFalse(t *testing.T) {
	// Setup
	sut := NewObject()

	// Test
	actual := sut.HasField("bogusfield")

	// Verify
	ExpectFalse(actual, t)
}

func TestThat_Object_SetFieldValue_SetsFieldValue_WithoutError_ForGoodValue(t *testing.T) {
	// Setup
	sut := NewObject()
	transcoder := xc.NewTranscoder()
	transcoder.SetEncoderScheme(enc.NewEncodingSchemeBase64())
	transcoder.SetDecoderScheme(enc.NewEncodingSchemeBase64())
	sut.SetTranscoder(transcoder)
	expectedFieldName := "valid-object-field"
	originalValue := "222"
	expectedFieldType := objf.OFT_NUMERIC
	newValue := "333"
	// Serialization of: {"valid-object-field":{"Type":"numeric","Value":"333"}}
	expected := "ser[j64:T2JqZWN0:eyJ2YWxpZC1vYmplY3QtZmllbGQiOnsiVHlwZSI6Im51bWVyaWMiLCJWYWx1ZSI6IjMzMyJ9fQ==]"

	newOF := objf.NewObjectField(expectedFieldName)
	newOF.SetType(objf.NewObjectFieldTypeFromOFType(expectedFieldType))

	// Test
	sut.AddField(newOF, &originalValue)
	err2 := sut.SetFieldValue(expectedFieldName, &newValue)
	actual, err3 := sut.Serialize()
	hasIt := sut.HasField(expectedFieldName)

	// Verify
	ExpectNoError(err2, t)
	ExpectNoError(err3, t)
	ExpectTrue(hasIt, t)
	ExpectString(expected, *actual, t)
}

func TestThat_Object_SetFieldValue_ReturnsError_ForBadField(t *testing.T) {
	// Setup
	sut := NewObject()

	// Test
	err := sut.SetFieldValue("bogusfield", nil)

	// Verify
	ExpectError(err, t)
}

func TestThat_Object_GetField_ReturnsError_ForBadField(t *testing.T) {
	// Setup
	sut := NewObject()

	// Test
	actual, err := sut.GetField("bogusfield")

	// Verify
	ExpectError(err, t)
	ExpectNil(actual, t)
}

func TestThat_Object_GetField_ReturnsField_ForGoodField(t *testing.T) {
	// Setup
	sut := NewObject()
	expectedFieldName := "valid-object-field"
	originalValue := "222"
	expectedFieldType := objf.OFT_NUMERIC

	newOF := objf.NewObjectField(expectedFieldName)
	newOF.SetType(objf.NewObjectFieldTypeFromOFType(expectedFieldType))

	// Test
	sut.AddField(newOF, &originalValue)
	actual, err2 := sut.GetField(expectedFieldName)
	actualValue := *actual.GetValue()

	// Verify
	ExpectNoError(err2, t)
	ExpectNonNil(actual, t)
	ExpectString(originalValue, actualValue, t)
}

func TestThat_Object_GetFieldType_ReturnsNil_ForBadField(t *testing.T) {
	// Setup
	sut := NewObject()

	// Test
	actual := sut.GetFieldType("bogusfield")

	// Verify
	ExpectNil(actual, t)
}

func TestThat_Object_GetFieldType_ReturnsFieldType_ForGoodField(t *testing.T) {
	// Setup
	sut := NewObject()
	expectedFieldName := "valid-object-field"
	originalValue := "222"
	expectedFieldType := objf.OFT_NUMERIC

	newOF := objf.NewObjectField(expectedFieldName)
	newOF.SetType(objf.NewObjectFieldTypeFromOFType(expectedFieldType))

	// Test
	sut.AddField(newOF, &originalValue)
	actual := sut.GetFieldType(expectedFieldName)
	actualFieldType := actual.GetType()

	// Verify
	ExpectNonNil(actual, t)
	ExpectTrue(expectedFieldType == actualFieldType, t)
}

func TestObjectJSONRoundTripsEscapedContentAndTypedFields(t *testing.T) {
	transcoder := xc.NewTranscoder()
	transcoder.SetEncoderScheme(enc.NewEncodingSchemeBase64())

	content := "quoted \"text\", slash \\ and newline\n"
	contentObject := NewObject()
	contentObject.SetContent(&content)
	jsonContent, err := contentObject.ToJson()
	if err != nil {
		t.Fatal(err)
	}
	restoredContent := NewObject()
	if err := restoredContent.FromJson(jsonContent); err != nil {
		t.Fatal(err)
	}
	if actual := restoredContent.GetContent(); actual == nil || *actual != content {
		t.Fatalf("restored content = %v, want %q", actual, content)
	}

	fieldValue := "field \"value\""
	field := objf.NewObjectField("label")
	field.SetType(objf.NewObjectFieldTypeFromOFType(objf.OFT_TEXTUAL))
	fieldObject := NewObject()
	fieldObject.AddField(field, &fieldValue)
	fieldObject.SetTranscoder(transcoder)
	serialized, err := fieldObject.Serialize()
	if err != nil {
		t.Fatal(err)
	}

	restoredField := NewObject()
	restoredTranscoder := xc.NewTranscoder()
	restoredTranscoder.SetDecoderScheme(enc.NewEncodingSchemeBase64())
	restoredField.SetTranscoder(restoredTranscoder)
	if err := restoredField.Deserialize(serialized); err != nil {
		t.Fatal(err)
	}
	if !restoredField.HasField("label") {
		t.Fatal("deserialized object did not restore its field")
	}
	if actual, err := restoredField.GetField("label"); err != nil || actual.GetValue() == nil || *actual.GetValue() != fieldValue {
		t.Fatalf("deserialized field = (%v, %v)", actual, err)
	} else if actual.GetName() != "label" {
		t.Fatalf("deserialized field name = %q, want label", actual.GetName())
	}
	if actual := restoredField.GetFieldType("label"); actual == nil || actual.GetType() != objf.OFT_TEXTUAL {
		t.Fatalf("deserialized field type = %v", actual)
	}
}

func TestObjectFromJsonHandlesEmptyWhitespaceAndInvalidInput(t *testing.T) {
	object := NewObject()
	if err := object.FromJson(nil); err != nil {
		t.Fatalf("FromJson(nil) = %v", err)
	}

	for _, input := range []string{"", " \t\n"} {
		if err := object.FromJson(&input); err == nil {
			t.Fatalf("FromJson(%q) should return an error", input)
		}
	}
	invalid := `{"field":`
	if err := object.FromJson(&invalid); err == nil {
		t.Fatal("FromJson should report malformed JSON")
	}

	leadingWhitespace := `  "valid content" `
	if err := object.FromJson(&leadingWhitespace); err != nil {
		t.Fatal(err)
	}
	if content := object.GetContent(); content == nil || *content != "valid content" {
		t.Fatalf("content after whitespace-prefixed JSON = %v", content)
	}
}

func TestObjectFieldJSONEscapesStringValues(t *testing.T) {
	value := `quote " and backslash \`
	field := objf.NewObjectField("label")
	field.SetType(objf.NewObjectFieldTypeFromOFType(objf.OFT_TEXTUAL))
	field.SetValue(&value)

	encoded, err := json.Marshal(field)
	if err != nil {
		t.Fatal(err)
	}
	var decoded objf.ObjectField
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.GetValue() == nil || *decoded.GetValue() != value {
		t.Fatalf("decoded field value = %v, want %q", decoded.GetValue(), value)
	}
	if decoded.GetType().GetType() != objf.OFT_TEXTUAL {
		t.Fatalf("decoded field type = %v", decoded.GetType().GetType())
	}
}

func TestObjectEmptyJSONAndSerializationErrors(t *testing.T) {
	object := NewObject()
	emptyJSON, err := object.ToJson()
	if err != nil || emptyJSON == nil || *emptyJSON != "" {
		t.Fatalf("empty ToJson() = (%v, %v)", emptyJSON, err)
	}
	if _, err := object.Serialize(); err == nil {
		t.Fatal("Serialize without an encoder should return an error")
	}
	if err := object.Deserialize(nil); err == nil {
		t.Fatal("Deserialize(nil) should return an error")
	}
	invalid := "not-serialized"
	if err := object.Deserialize(&invalid); err == nil {
		t.Fatal("Deserialize of malformed data should return an error")
	}
}
