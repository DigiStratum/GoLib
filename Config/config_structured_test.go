package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DigiStratum/GoLib/Data"
)

func TestFromDataValueClonesStructuredConfiguration(t *testing.T) {
	source := data.NewObject().SetObjectProperty("name", data.NewString("Ada"))
	config := FromDataValue(source)
	if !config.IsObject() || !config.Has("name") {
		t.Fatal("structured object was not loaded into Config")
	}

	source.SetObjectProperty("name", data.NewString("Grace"))
	value := config.GetDataValue().Select("name")
	if value == nil || value.GetString() != "Ada" {
		t.Fatal("FromDataValue should hold an independent copy")
	}
}

func TestStructuredConfigAdapterProvidesDataConfigSurface(t *testing.T) {
	var config StructuredConfigIfc = NewStructuredConfig()
	config.SetMaxDepth(2).SetDelimiters('{', '}')
	config.PrepareObject().
		SetObjectProperty("greeting", data.NewString("hello {profile.name}")).
		SetObjectProperty("profile", data.NewObject().SetObjectProperty("name", data.NewString("Ada")))

	if result, substitutions := config.DereferenceString("hello {profile.name}"); *result != "hello Ada" || substitutions != 1 {
		t.Fatalf("structured adapter dereference = (%q, %d)", *result, substitutions)
	}
	if substitutions := config.Dereference(); substitutions != 1 {
		t.Fatalf("structured adapter changed %d values, want 1", substitutions)
	}
	if greeting := config.Select("greeting"); greeting == nil || greeting.GetString() != "hello Ada" {
		t.Fatal("structured adapter did not dereference its own object")
	}

	merge := NewStructuredConfig()
	merge.PrepareObject().SetObjectProperty("enabled", data.NewBoolean(true))
	config.MergeConfig(merge)
	if enabled := config.Select("enabled"); enabled == nil || !enabled.GetBoolean() {
		t.Fatal("structured adapter did not merge structured values")
	}

	clone := config.CloneConfig()
	clone.Select("profile.name").SetString("Grace")
	if name := config.Select("profile.name"); name == nil || name.GetString() != "Ada" {
		t.Fatal("structured adapter clone shares nested values")
	}

	if config.GetDataValue() == nil || !config.HasAll("greeting", "enabled") {
		t.Fatal("structured adapter did not expose its DataValue state")
	}
	if missing := config.GetMissing("greeting", "missing"); len(missing) != 1 || missing[0] != "missing" {
		t.Fatalf("structured adapter missing selectors = %v", missing)
	}
	if json := config.ToJson(); !strings.Contains(json, `"greeting":"hello Ada"`) {
		t.Fatalf("structured adapter JSON = %s", json)
	}
	if iterator := config.GetIterator(); iterator() == nil {
		t.Fatal("structured adapter returned an empty object iterator")
	}
	if merged := config.Merge(data.NewObject().SetObjectProperty("extra", data.NewInteger(1))); merged.Select("extra") == nil {
		t.Fatal("structured DataValue merge did not add a property")
	}
	if adapted := StructuredConfigFromDataValue(data.NewObject()); adapted.GetDataValue() == nil {
		t.Fatal("StructuredConfigFromDataValue returned no DataValue")
	}
	if adapted := FromDataValue(data.NewObject()).Structured(); adapted.GetDataValue() == nil {
		t.Fatal("Config.Structured returned no DataValue")
	}
}

func TestStructuredConfigDereferenceUsesReferenceDelimiters(t *testing.T) {
	target := NewStructuredConfig()
	target.PrepareObject().SetObjectProperty("greeting", data.NewString("hello [profile.name]"))
	reference := NewStructuredConfig().SetDelimiters('[', ']')
	reference.PrepareObject().SetObjectProperty(
		"profile",
		data.NewObject().SetObjectProperty("name", data.NewString("Ada")),
	)

	if substitutions := target.Dereference(reference); substitutions != 1 {
		t.Fatalf("reference-specific delimiter substitutions = %d, want 1", substitutions)
	}
	if greeting := target.Select("greeting"); greeting == nil || greeting.GetString() != "hello Ada" {
		t.Fatal("dereference did not use the reference configuration's delimiters")
	}
}

func TestStructuredDereferenceStringSupportsSelectorsEnvironmentAndDelimiters(t *testing.T) {
	t.Setenv("GOLIB_STRUCTURED_CONFIG_TEST_ENV", "environment")
	config := FromDataValue(data.NewObject().
		SetObjectProperty("profile", data.NewObject().
			SetObjectProperty("name", data.NewString("Ada"))))

	result, substitutions := config.DereferenceStringWithCount(
		"hello %profile.name% $GOLIB_STRUCTURED_CONFIG_TEST_ENV$",
	)
	if *result != "hello Ada environment" || substitutions != 2 {
		t.Fatalf("got (%q, %d), want (%q, 2)", *result, substitutions, "hello Ada environment")
	}

	config.SetDelimiters('{', '}')
	result, substitutions = config.DereferenceStringWithCount("hello {profile.name}")
	if *result != "hello Ada" || substitutions != 1 {
		t.Fatalf("custom delimiters got (%q, %d)", *result, substitutions)
	}
	result, substitutions = config.DereferenceStringWithCount("unclosed {profile.name")
	if *result != "unclosed {profile.name" || substitutions != 0 {
		t.Fatalf("malformed selector got (%q, %d)", *result, substitutions)
	}
}

func TestDereferenceDataSupportsObjectsArraysAndMultiplePasses(t *testing.T) {
	object := FromDataValue(data.NewObject().
		SetObjectProperty("profile", data.NewObject().
			SetObjectProperty("name", data.NewString("Ada"))).
		SetObjectProperty("greeting", data.NewString("hello %profile.name%")))
	if substitutions := object.DereferenceData(); substitutions != 1 {
		t.Fatalf("object substitutions = %d, want 1", substitutions)
	}
	if greeting := object.DataValue.Select("greeting"); greeting == nil || greeting.GetString() != "hello Ada" {
		t.Fatal("object value was not dereferenced")
	}

	array := FromDataValue(data.NewArray().
		AppendArrayValue(data.NewInteger(333)).
		AppendArrayValue(data.NewString("Earthling %[0]%")))
	if substitutions := array.DereferenceData(); substitutions != 1 {
		t.Fatalf("array substitutions = %d, want 1", substitutions)
	}
	if greeting := array.DataValue.GetArrayValue(1); greeting == nil || greeting.GetString() != "Earthling 333" {
		t.Fatal("array value was not dereferenced against its own contents")
	}

	references := FromDataValue(data.NewObject().
		SetObjectProperty("ref0", data.NewString("%ref1%")).
		SetObjectProperty("ref1", data.NewString("resolved")))
	target := FromDataValue(data.NewObject().
		SetObjectProperty("value", data.NewString("%ref0%")))
	target.SetMaxDepth(1)
	target.DereferenceData(references)
	if value := target.DataValue.Select("value"); value == nil || value.GetString() != "%ref1%" {
		t.Fatal("depth limit did not stop after one pass")
	}
	target.SetMaxDepth(3)
	if substitutions := target.DereferenceData(references); substitutions == 0 {
		t.Fatal("remaining reference was not dereferenced")
	}
	if value := target.DataValue.Select("value"); value == nil || value.GetString() != "resolved" {
		t.Fatal("multiple-pass dereference did not resolve the chain")
	}
}

func TestMergeCloneAndJSONLoadingPreserveStructuredValues(t *testing.T) {
	config := NewConfig()
	config.Set("name", "Ada")
	config.MergeConfig(FromDataValue(data.NewObject().
		SetObjectProperty("limits", data.NewObject().
			SetObjectProperty("retry", data.NewInteger(3)))))

	clone := config.CloneConfig()
	clone.DataValue.Select("limits.retry").SetInteger(4)
	if original := config.DataValue.Select("limits.retry"); original == nil || original.GetInteger() != 3 {
		t.Fatal("CloneConfig did not deep-copy nested values")
	}
	if clone.SetMaxDepth(2).SetDelimiters('{', '}') != clone {
		t.Fatal("structured configuration setters should be chainable")
	}
	if clone.refDepthMax != 2 || clone.refDelimOpener != '{' || clone.refDelimCloser != '}' {
		t.Fatal("CloneConfig did not preserve or update dereference settings")
	}

	jsonString := `{"name":"Grace","limits":{"retry":5},"enabled":true}`
	loaded := NewConfig()
	if err := loaded.LoadFromJsonString(&jsonString); err != nil {
		t.Fatal(err)
	}
	if value := loaded.Get("name"); value == nil || *value != "Grace" {
		t.Fatal("legacy string lookup did not expose a JSON string")
	}
	if value := loaded.GetInt64("limits.retry"); value == nil || *value != 5 {
		t.Fatal("structured integer lookup failed")
	}
	if !loaded.GetBool("enabled") {
		t.Fatal("structured boolean lookup failed")
	}

	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(jsonString), 0600); err != nil {
		t.Fatal(err)
	}
	fromFile := NewConfig()
	if err := fromFile.LoadFromJsonFile(path); err != nil {
		t.Fatal(err)
	}
	if value := fromFile.DataValue.Select("limits.retry"); value == nil || value.GetInteger() != 5 {
		t.Fatal("JSON file loading lost structured values")
	}
}

func TestMergeDataValueSupportsArraysAndReportsTypeMismatch(t *testing.T) {
	config := FromDataValue(data.NewArray().AppendArrayValue(data.NewString("first")))
	config.MergeDataValue(data.NewArray().AppendArrayValue(data.NewString("second")))
	if config.GetArraySize() != 2 || config.GetArrayValue(1).GetString() != "second" {
		t.Fatal("array merge did not append values")
	}

	config.MergeDataValue(data.NewObject())
	if config.GetError() == nil {
		t.Fatal("merging incompatible DataValue types should record an error")
	}
}
