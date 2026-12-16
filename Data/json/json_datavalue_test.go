package json

import (
	"os"
	"path/filepath"
	"testing"
)

func TestJsonToDataValueLoadsNestedJSONFromString(t *testing.T) {
	jsonString := `{"name":"Ada","profile":{"active":true},"items":[7,null]}`
	value, err := NewJson(&jsonString).ToDataValue()
	if err != nil {
		t.Fatal(err)
	}
	if !value.IsObject() {
		t.Fatal("JSON root was not loaded as an object")
	}
	if name := value.Select("name"); name == nil || name.GetString() != "Ada" {
		t.Fatal("string property was not preserved")
	}
	if active := value.Select("profile.active"); active == nil || !active.GetBoolean() {
		t.Fatal("nested boolean property was not preserved")
	}
	if items := value.Select("items"); items == nil || !items.IsArray() || items.GetArraySize() != 2 {
		t.Fatal("array property was not preserved")
	}
	if item := value.Select("items[0]"); item == nil || item.GetInteger() != 7 {
		t.Fatal("array integer was not preserved")
	}
	if item := value.Select("items[1]"); item == nil || !item.IsNull() {
		t.Fatal("array null was not preserved")
	}
}

func TestJsonToDataValueSupportsEmptyObjectPropertyNames(t *testing.T) {
	jsonString := `{"":7}`
	value, err := NewJson(&jsonString).ToDataValue()
	if err != nil {
		t.Fatal(err)
	}
	if property := value.GetObjectProperty(""); property == nil || property.GetInteger() != 7 {
		t.Fatal("empty object property name was not preserved")
	}
}

func TestJsonToDataValueRejectsTrailingOrMissingSeparators(t *testing.T) {
	tests := []string{
		`{"valid":true} trailing`,
		`true false`,
		`1x`,
		`[1 2]`,
	}
	for _, jsonString := range tests {
		t.Run(jsonString, func(t *testing.T) {
			value, err := NewJson(&jsonString).ToDataValue()
			if err == nil {
				t.Fatalf("expected invalid JSON to fail, got %v", value)
			}
			if value != nil {
				t.Fatalf("expected no value on error, got %v", value)
			}
		})
	}
}

func TestJsonToDataValueLoadsJSONFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"enabled":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	value, err := NewJsonFromFile(path).ToDataValue()
	if err != nil {
		t.Fatal(err)
	}
	if enabled := value.Select("enabled"); enabled == nil || !enabled.GetBoolean() {
		t.Fatal("file JSON was not converted to a structured DataValue")
	}
}

func TestJsonToDataValueReturnsErrorsForInvalidSources(t *testing.T) {
	empty := ""
	malformed := `{"name":}`
	tests := []struct {
		name string
		json *Json
	}{
		{name: "nil string", json: NewJson(nil)},
		{name: "empty string", json: NewJson(&empty)},
		{name: "malformed string", json: NewJson(&malformed)},
		{name: "missing file", json: NewJsonFromFile(filepath.Join(t.TempDir(), "missing.json"))},
		{name: "unsupported source", json: &Json{source: "unsupported"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, err := test.json.ToDataValue()
			if err == nil {
				t.Fatal("expected an error")
			}
			if value != nil {
				t.Fatalf("expected no value on error, got %v", value)
			}
		})
	}
}
