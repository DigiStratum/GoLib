package config

import (
	"strings"
	"testing"

	"github.com/DigiStratum/GoLib/Data"
	"github.com/DigiStratum/GoLib/Data/hashmap"
)

func TestConfigReadsStructuredScalarValues(t *testing.T) {
	config := NewConfig()
	config.Set("mapInteger", "17")
	config.Set("mapBoolean", "yes")
	config.DataValue.SetObjectProperty("nested", data.NewObject().
		SetObjectProperty("integer", data.NewString("18")).
		SetObjectProperty("boolean", data.NewBoolean(true)).
		SetObjectProperty("zero", data.NewInteger(0)).
		SetObjectProperty("yes", data.NewString("YES")).
		SetObjectProperty("invalid", data.NewString("not-a-number")).
		SetObjectProperty("float", data.NewFloat(1.5)))

	if value := config.GetInt64("mapInteger"); value == nil || *value != 17 {
		t.Fatal("GetInt64 did not read an integer from the HashMap")
	}
	if value := config.GetInt64("nested.integer"); value == nil || *value != 18 {
		t.Fatal("GetInt64 did not parse a structured integer string")
	}
	if config.GetInt64("nested.invalid") != nil || config.GetInt64("nested.boolean") != nil {
		t.Fatal("GetInt64 accepted a non-integer structured value")
	}
	if !config.GetBool("mapBoolean") || !config.GetBool("nested.boolean") ||
		!config.GetBool("nested.integer") || !config.GetBool("nested.yes") {
		t.Fatal("GetBool did not parse supported HashMap or structured values")
	}
	if config.GetBool("nested.zero") || config.GetBool("nested.invalid") ||
		config.GetBool("nested.float") || config.GetBool("missing") {
		t.Fatal("GetBool accepted a false or unsupported value")
	}
	if value := config.Get("nested.integer"); value == nil || *value != "18" {
		t.Fatal("Get did not return a structured string")
	}
	if config.Get("nested.boolean") != nil {
		t.Fatal("Get returned a non-string structured value")
	}
}

func TestConfigPreservesHashMapCompatibilityOperations(t *testing.T) {
	var config ConfigIfc = NewConfig()
	config.Set("one", "1")
	config.Set("two", "2")
	if !config.HasAll("one", "two") || config.IsEmpty() || config.Size() != 2 {
		t.Fatal("HashMap compatibility checks returned unexpected results")
	}

	keys := []string{"one", "missing"}
	if missing := config.GetMissing(&keys); len(*missing) != 1 || (*missing)[0] != "missing" {
		t.Fatalf("missing keys = %v", *missing)
	}
	if iterator := config.GetIterator(); iterator() == nil {
		t.Fatal("HashMap compatibility iterator returned no entries")
	}

	source := hashmap.NewHashMap()
	source.Set("three", "3")
	config.Merge(source)
	if value := config.Get("three"); value == nil || *value != "3" {
		t.Fatal("HashMap merge did not copy a source entry")
	}
	if json, err := config.ToJson(); err != nil || json == nil || !strings.Contains(*json, `"three":"3"`) {
		t.Fatalf("HashMap JSON output = (%v, %v)", json, err)
	}

	config.Drop("one")
	dropKeys := []string{"two", "three"}
	config.DropSet(&dropKeys)
	if config.Size() != 0 {
		t.Fatal("Drop and DropSet did not remove the requested entries")
	}
	config.Set("four", "4")
	config.DropAll()
	if !config.IsEmpty() {
		t.Fatal("DropAll did not clear the configuration")
	}
}
