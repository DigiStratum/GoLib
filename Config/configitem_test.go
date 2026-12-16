package config

import (
	"errors"
	"testing"

	"github.com/DigiStratum/GoLib/Data"
)

func TestConfigItemCaptureUsesExplicitValueAndDefault(t *testing.T) {
	var captured []string
	item := NewConfigItem("setting").CaptureWith(func(value string) error {
		captured = append(captured, value)
		return nil
	})

	value := "provided"
	if err := item.Capture(&value); err != nil {
		t.Fatal(err)
	}
	item.SetDefault("fallback")
	if err := item.Capture(nil); err != nil {
		t.Fatal(err)
	}
	if len(captured) != 2 || captured[0] != "provided" || captured[1] != "fallback" {
		t.Fatalf("unexpected captured values: %v", captured)
	}
}

func TestConfigItemCaptureHandlesOptionalRequiredAndMissingCapture(t *testing.T) {
	called := false
	optional := NewConfigItem("optional").CaptureWith(func(string) error {
		called = true
		return nil
	})
	if err := optional.Capture(nil); err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("optional item without a value should not invoke its capture function")
	}

	required := NewConfigItem("required").SetRequired().CaptureWith(func(string) error {
		return nil
	})
	if err := required.Capture(nil); err == nil {
		t.Fatal("expected a missing required value to return an error")
	}
	if !required.IsRequired() {
		t.Fatal("required flag was not retained")
	}

	if err := NewConfigItem("uncapturable").Capture(nil); err == nil {
		t.Fatal("expected capture without a capture function to return an error")
	}
}

func TestConfigItemCapturePropagatesCallbackError(t *testing.T) {
	expected := errors.New("capture failed")
	item := NewConfigItem("setting").CaptureWith(func(string) error {
		return expected
	})
	value := "value"
	if err := item.Capture(&value); !errors.Is(err, expected) {
		t.Fatalf("Capture() error = %v, want %v", err, expected)
	}
}

func TestConfigItemSubsetCaptureAndValidation(t *testing.T) {
	item := NewConfigItem("settings")
	if err := item.CaptureSubset(NewConfig()); err == nil {
		t.Fatal("expected subset capture without a callback to fail")
	}

	captured := false
	item.CaptureSubsetWith(func(config ConfigIfc) error {
		captured = config.Has("child")
		return nil
	})
	subset := NewConfig()
	subset.Set("child", "value")
	if err := item.CaptureSubset(subset); err != nil {
		t.Fatal(err)
	}
	if !captured {
		t.Fatal("subset capture callback did not receive the config")
	}

	if item.Validate("anything") {
		t.Fatal("an item without a validator must not validate")
	}
	item.ValidateWith(func(value string) bool { return value == "accepted" })
	if !item.Validate("accepted") || item.Validate("rejected") {
		t.Fatal("validator did not return the callback result")
	}
}

func TestConfigItemDataValueCaptureDefaultAndValidation(t *testing.T) {
	var captured data.DataValueIfc
	item := NewConfigItem("count").
		SetRequired().
		SetDataDefault(data.NewInteger(7)).
		CaptureDataWith(func(value data.DataValueIfc) error {
			captured = value
			return nil
		})
	if err := item.CaptureData(nil); err != nil {
		t.Fatal(err)
	}
	if captured == nil || !captured.IsInteger() || captured.GetInteger() != 7 {
		t.Fatal("DataValue default was not captured")
	}

	provided := data.NewInteger(12)
	if err := item.CaptureData(provided); err != nil {
		t.Fatal(err)
	}
	if captured.GetInteger() != 12 {
		t.Fatal("provided DataValue was not captured")
	}

	validator := NewConfigItem("count").ValidateDataWith(func(value data.DataValueIfc) error {
		if value == nil || !value.IsInteger() || value.GetInteger() < 0 {
			return errors.New("expected a non-negative integer")
		}
		return nil
	})
	if err := validator.ValidateData(data.NewInteger(-1)); err == nil {
		t.Fatal("expected invalid DataValue to fail validation")
	}
	if err := validator.ValidateData(data.NewInteger(1)); err != nil {
		t.Fatal(err)
	}
	if err := NewConfigItem("uncapturable").CaptureData(nil); err == nil {
		t.Fatal("expected missing DataValue capture callback to fail")
	}
	if err := NewConfigItem("unvalidated").ValidateData(data.NewString("x")); err == nil {
		t.Fatal("expected missing DataValue validator to fail")
	}
}
