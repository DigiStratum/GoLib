package config

import (
	"errors"
	"testing"

	"github.com/DigiStratum/GoLib/Data"
)

func TestConfigurableStartCapturesRequiredDefaultAndSubsetConfig(t *testing.T) {
	var capturedRequired, capturedDefault string
	var capturedSubset ConfigIfc

	required := NewConfigItem("required").SetRequired().CaptureWith(func(value string) error {
		capturedRequired = value
		return nil
	})
	defaulted := NewConfigItem("optional").
		SetDefault("fallback").
		CaptureWith(func(value string) error {
			capturedDefault = value
			return nil
		})
	subset := NewConfigItem("server.").CaptureSubsetWith(func(config ConfigIfc) error {
		capturedSubset = config
		return nil
	})

	sut := NewConfigurable(required).AddConfigItems(defaulted, subset)
	if sut.GetConfig() != nil {
		t.Fatal("configuration must not be exposed before Start")
	}
	if !sut.HasMissingConfigs() || len(sut.GetMissingConfigs()) != 1 || sut.GetMissingConfigs()[0] != "required" {
		t.Fatal("required config was not reported missing")
	}
	if err := sut.Start(); err == nil {
		t.Fatal("expected Start to reject missing required config")
	}

	config := NewConfig()
	config.Set("required", "provided")
	config.Set("server.host", "localhost")
	config.Set("server.port", "8080")
	if err := sut.Configure(config); err != nil {
		t.Fatal(err)
	}
	if sut.HasMissingConfigs() {
		t.Fatal("required config should be present")
	}
	if err := sut.Start(); err != nil {
		t.Fatal(err)
	}
	if !sut.IsStarted() || sut.GetConfig() == nil {
		t.Fatal("successful Start should expose the captured config")
	}
	if capturedRequired != "provided" || capturedDefault != "fallback" {
		t.Fatalf("unexpected captured values: required=%q optional=%q", capturedRequired, capturedDefault)
	}
	if capturedSubset == nil {
		t.Fatal("subset callback was not invoked")
	}
	if host := capturedSubset.Get("host"); host == nil || *host != "localhost" {
		t.Fatal("subset callback did not receive stripped keys")
	}
	if err := sut.Configure(NewConfig()); err == nil {
		t.Fatal("configuration must be immutable after Start")
	}
	if err := sut.Start(); err != nil {
		t.Fatalf("repeated Start should be idempotent: %v", err)
	}
}

func TestConfigurableRejectsNilConfig(t *testing.T) {
	sut := NewConfigurable()
	if err := sut.Configure(nil); err == nil {
		t.Fatal("expected nil configuration to be rejected")
	}
}

func TestConfigurableValidationAndCaptureErrorsPreventStart(t *testing.T) {
	validation := NewConfigItem("number").
		ValidateWith(func(value string) bool { return value == "42" })
	sut := NewConfigurable(validation)
	config := NewConfig()
	config.Set("number", "not-a-number")
	if err := sut.Configure(config); err != nil {
		t.Fatal(err)
	}
	if err := sut.Start(); err == nil {
		t.Fatal("expected invalid config to prevent Start")
	}
	if sut.IsStarted() {
		t.Fatal("invalid configuration must not start")
	}

	expected := errors.New("capture failed")
	capturing := NewConfigItem("capture").CaptureWith(func(string) error {
		return expected
	})
	sut = NewConfigurable(capturing)
	config = NewConfig()
	config.Set("capture", "value")
	if err := sut.Configure(config); err != nil {
		t.Fatal(err)
	}
	if err := sut.Start(); !errors.Is(err, expected) {
		t.Fatalf("Start() error = %v, want %v", err, expected)
	}
	if sut.IsStarted() {
		t.Fatal("capture failure must not start")
	}
}

func TestStructuredConfigurableCapturesSelectedDataValues(t *testing.T) {
	var capturedPort, capturedDefault data.DataValueIfc
	required := NewConfigItem("service.port").
		SetRequired().
		ValidateDataWith(func(value data.DataValueIfc) error {
			if value == nil || !value.IsInteger() || value.GetInteger() < 1 {
				return errors.New("invalid port")
			}
			return nil
		}).
		CaptureDataWith(func(value data.DataValueIfc) error {
			capturedPort = value
			return nil
		})
	defaulted := NewConfigItem("service.timeout").
		SetDataDefault(data.NewInteger(30)).
		CaptureDataWith(func(value data.DataValueIfc) error {
			capturedDefault = value
			return nil
		})

	var sut StructuredConfigurableIfc = NewConfigurable().
		DeclareConfigItems(required, defaulted)
	if sut.GetDataConfig() != nil {
		t.Fatal("structured config must not be exposed before Start")
	}
	provided := data.NewObject().SetObjectProperty("service",
		data.NewObject().SetObjectProperty("port", data.NewInteger(8080)))
	if err := sut.ConfigureData(provided); err != nil {
		t.Fatal(err)
	}
	if sut.HasMissingConfigs() {
		t.Fatal("nested required selector was reported missing")
	}
	if err := sut.Start(); err != nil {
		t.Fatal(err)
	}
	if capturedPort == nil || capturedPort.GetInteger() != 8080 {
		t.Fatal("structured selector value was not captured")
	}
	if capturedDefault == nil || capturedDefault.GetInteger() != 30 {
		t.Fatal("structured default value was not captured")
	}
	if sut.GetDataConfig() == nil || !sut.GetDataConfig().IsObject() {
		t.Fatal("started structured config was not exposed")
	}
	if err := sut.ConfigureData(data.NewObject()); err == nil {
		t.Fatal("structured config must be immutable after Start")
	}
}

func TestStructuredConfigurableCanResetWithNilDataValue(t *testing.T) {
	sut := NewConfigurable()
	if err := sut.ConfigureData(data.NewObject()); err != nil {
		t.Fatal(err)
	}
	if err := sut.ConfigureData(nil); err != nil {
		t.Fatal(err)
	}
	if sut.config == nil || sut.config.IsValid() {
		t.Fatal("nil structured config should reset to an empty DataValue")
	}
}
