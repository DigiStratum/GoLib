package dependencies

import (
	"strings"
	"testing"

	. "github.com/DigiStratum/GoLib/Testing"
)

// NewDependencyInjectable()
func TestThat_NewDependencyInjectable_ReturnsSomething_WithoutArguments(t *testing.T) {
	// Setup
	var sut DependencyInjectableIfc

	// Test
	sut = NewDependencyInjectable()

	// Verify
	if !ExpectNonNil(sut, t) {
		return
	}
}

// IsStarted()
func TestThat_DependencyInjectable_IsStarted_ReturnsFalse_BeforeStarted(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()

	// Test
	actual := sut.IsStarted()

	// Verify
	if !ExpectFalse(actual, t) {
		return
	}
}

// Start()
func TestThat_DependencyInjectable_Start_ReturnsNoError_WhenNoRequiredDeps(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()

	// Test
	err := sut.Start()
	actual := sut.IsStarted()

	// Verify
	if !ExpectNoError(err, t) {
		return
	}
	if !ExpectTrue(actual, t) {
		return
	}
}

func TestThat_DependencyInjectable_Start_ReturnsNoError_WhenDepsOptional(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("optionaldep"),
	)

	// Test
	err := sut.Start()
	actual := sut.IsStarted()

	// Verify
	if !ExpectNoError(err, t) {
		return
	}
	if !ExpectTrue(actual, t) {
		return
	}
}

func TestThat_DependencyInjectable_Start_ReturnsError_WhenMissingRequiredDeps(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("requireddep").SetRequired(),
	)

	// Test
	err := sut.Start()
	actual := sut.IsStarted()

	// Verify
	if !ExpectError(err, t) {
		return
	}
	if !ExpectFalse(actual, t) {
		return
	}
}

func TestThat_DependencyInjectable_Start_ReturnsNoError_WhenRequiredDepsInjected(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("requireddep").SetRequired(),
	)
	var ifc interface{}

	// Test
	sut.InjectDependencies(
		NewDependencyInstance("requireddep", ifc),
	)
	err := sut.Start()
	actual := sut.IsStarted()

	// Verify
	if !ExpectNoError(err, t) {
		return
	}
	if !ExpectTrue(actual, t) {
		return
	}
}

// InjectDependencies(depinst ...DependencyInstanceIfc) error
func TestThat_DependencyInjectable_InjectDependencies_ReturnsError_WhenCaptureFuncFails(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("requireddep").SetRequired().CaptureWith(
			func(v interface{}) bool { return false },
		),
	)
	var ifc interface{}

	// Test
	err := sut.InjectDependencies(
		NewDependencyInstance("requireddep", ifc),
	)
	// Also, when the required dependency injection fails, we expect start to fail as well
	startErr := sut.Start()

	// Verify
	if !ExpectError(err, t) {
		return
	}
	if !ExpectError(startErr, t) {
		return
	}
}

func TestThat_DependencyInjectable_InjectDependencies_ReturnsNoError_WhenCaptureFuncWorks(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("requireddep").SetRequired().CaptureWith(
			func(v interface{}) bool { return true },
		),
	)
	var ifc = NewDependencies() // Arbitrary interface to inject, could be anything non-nil

	// Test
	err := sut.InjectDependencies(
		NewDependencyInstance("requireddep", ifc),
	)

	// Verify
	if !ExpectNoError(err, t) {
		return
	}
}

// GetInstance(name string) interface{}
func TestThat_DependencyInjectable_GetInstance_ReturnsNil_ForInvalidDependencyName(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()

	// Test
	actual := sut.GetInstance("bogusdep")

	// Verify
	if !ExpectNil(actual, t) {
		return
	}
}

func TestThat_DependencyInjectable_GetInstance_ReturnsNonNil_ForValidDependencyName(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()

	// Test
	sut.InjectDependencies(
		NewDependencyInstance("depname", sut), // sut is as good as any other interface to use here
	)
	actual := sut.GetInstance("depname")

	// Verify
	if !ExpectNonNil(actual, t) {
		return
	}
}

func TestThat_DependencyInjectable_GetInstance_ReturnsNonNil_ForAnyVariant(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()

	// Test
	sut.InjectDependencies(
		NewDependencyInstance("depname", sut).SetVariant("goodvariant"),
	)
	actual := sut.GetInstance("depname")

	// Verify
	if !ExpectNonNil(actual, t) {
		return
	}
}

// GetInstanceVariant(name, variant string) interface{}
func TestThat_DependencyInjectable_GetInstanceVariant_ReturnsNil_ForInvalidVariant(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()

	// Test
	sut.InjectDependencies(
		NewDependencyInstance("depname", sut),
	)
	actual := sut.GetInstanceVariant("depname", "badvariant")

	// Verify
	if !ExpectNil(actual, t) {
		return
	}
}

func TestThat_DependencyInjectable_GetInstanceVariant_ReturnsNonNil_ForValidVariant(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()

	// Test
	sut.InjectDependencies(
		NewDependencyInstance("depname", sut).SetVariant("goodvariant"),
	)
	actual := sut.GetInstanceVariant("depname", "goodvariant")

	// Verify
	if !ExpectNonNil(actual, t) {
		return
	}
}

// HasAllRequiredDependencies() bool
func TestThat_DependencyInjectable_HasAllRequiredDependencies_ReturnsTrue_ForNoDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()

	// Test
	actual := sut.HasAllRequiredDependencies()

	// Verify
	if !ExpectTrue(actual, t) {
		return
	}
}

func TestThat_DependencyInjectable_HasAllRequiredDependencies_ReturnsTrue_ForOptionalDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("optionaldep"),
	)

	// Test
	actual := sut.HasAllRequiredDependencies()

	// Verify
	if !ExpectTrue(actual, t) {
		return
	}
}

func TestThat_DependencyInjectable_HasAllRequiredDependencies_ReturnsFalse_ForMissingRequiredDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("requireddep").SetRequired(),
	)

	// Test
	actual := sut.HasAllRequiredDependencies()

	// Verify
	if !ExpectFalse(actual, t) {
		return
	}
}

func TestThat_DependencyInjectable_HasAllRequiredDependencies_ReturnsTrue_ForInjectedRequiredDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("requireddep").SetRequired(),
	)
	sut.InjectDependencies(
		NewDependencyInstance("requireddep", sut),
	)

	// Test
	actual := sut.HasAllRequiredDependencies()

	// Verify
	if !ExpectTrue(actual, t) {
		return
	}
}

// GetDeclaredDependencies() DependenciesIfc
func TestThat_DependencyInjectable_GetDeclaredDependencies_ReturnsEmpty_ForNoDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()

	// Test
	actual := sut.GetDeclaredDependencies()

	// Verify
	if !ExpectNonNil(actual, t) {
		return
	}
	if !ExpectInt(0, len(actual.GetAllVariants()), t) {
		return
	}
}

func TestThat_DependencyInjectable_GetDeclaredDependencies_ReturnsExpectedSet_ForDeclaredDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("optionaldep"),
		NewDependency("optionaldep").SetVariant("vname"),
		NewDependency("requireddep").SetRequired(),
		NewDependency("requireddep").SetRequired().SetVariant("vname"),
	)

	// Test & Verify
	actual := sut.GetDeclaredDependencies()
	if !ExpectNonNil(actual, t) {
		return
	}

	actualVariants := actual.GetAllVariants()
	if !ExpectInt(2, len(actualVariants), t) {
		return
	}

	actualOptional, okOptional := actualVariants["optionaldep"]
	if !ExpectTrue(okOptional, t) {
		return
	}
	if !ExpectInt(2, len(actualOptional), t) {
		return
	}
	optionalVariants := strings.Join(actualOptional, ",")
	optionalVariantsOk := (optionalVariants == DEP_VARIANT_DEFAULT+",vname") || (optionalVariants == "vname,"+DEP_VARIANT_DEFAULT)
	if !ExpectTrue(optionalVariantsOk, t) {
		return
	}

	actualRequired, okRequired := actualVariants["requireddep"]
	if !ExpectTrue(okRequired, t) {
		return
	}
	if !ExpectInt(2, len(actualRequired), t) {
		return
	}
	requiredVariants := strings.Join(actualRequired, ",")
	requiredVariantsOk := (requiredVariants == DEP_VARIANT_DEFAULT+",vname") || (requiredVariants == "vname,"+DEP_VARIANT_DEFAULT)
	if !ExpectTrue(requiredVariantsOk, t) {
		return
	}
}

// GetRequiredDependencies() DependenciesIfc
func TestThat_DependencyInjectable_GetRequiredDependencies_ReturnsEmpty_ForNoDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()

	// Test
	actual := sut.GetRequiredDependencies()

	// Verify
	if !ExpectNonNil(actual, t) {
		return
	}
	if !ExpectInt(0, len(actual.GetAllVariants()), t) {
		return
	}
}

func TestThat_DependencyInjectable_GetReuiredDependencies_ReturnsExpectedSet_ForRequiredDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("optionaldep"),
		NewDependency("optionaldep").SetVariant("vname"),
		NewDependency("requireddep").SetRequired(),
		NewDependency("requireddep").SetRequired().SetVariant("vname"),
	)

	// Test & Verify
	actual := sut.GetRequiredDependencies()
	if !ExpectNonNil(actual, t) {
		return
	}

	actualVariants := actual.GetAllVariants()
	if !ExpectInt(1, len(actualVariants), t) {
		return
	}

	actualRequired, okRequired := actualVariants["requireddep"]
	if !ExpectTrue(okRequired, t) {
		return
	}
	if !ExpectInt(2, len(actualRequired), t) {
		return
	}
	requiredVariants := strings.Join(actualRequired, ",")
	requiredVariantsOk := (requiredVariants == DEP_VARIANT_DEFAULT+",vname") || (requiredVariants == "vname,"+DEP_VARIANT_DEFAULT)
	if !ExpectTrue(requiredVariantsOk, t) {
		return
	}
}

// GetOptionalDependencies() DependenciesIfc
func TestThat_DependencyInjectable_GetOptionalDependencies_ReturnsEmpty_ForNoDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()

	// Test
	actual := sut.GetOptionalDependencies()

	// Verify
	if !ExpectNonNil(actual, t) {
		return
	}
	if !ExpectInt(0, len(actual.GetAllVariants()), t) {
		return
	}
}

func TestThat_DependencyInjectable_GetOptionalDependencies_ReturnsExpectedSet_ForOptionalDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("optionaldep"),
		NewDependency("optionaldep").SetVariant("vname"),
		NewDependency("requireddep").SetRequired(),
		NewDependency("requireddep").SetRequired().SetVariant("vname"),
	)

	// Test & Verify
	actual := sut.GetOptionalDependencies()
	if !ExpectNonNil(actual, t) {
		return
	}

	actualVariants := actual.GetAllVariants()
	if !ExpectInt(1, len(actualVariants), t) {
		return
	}

	actualOptional, okOptional := actualVariants["optionaldep"]
	if !ExpectTrue(okOptional, t) {
		return
	}
	if !ExpectInt(2, len(actualOptional), t) {
		return
	}
	optionalVariants := strings.Join(actualOptional, ",")
	optionalVariantsOk := (optionalVariants == DEP_VARIANT_DEFAULT+",vname") || (optionalVariants == "vname,"+DEP_VARIANT_DEFAULT)
	if !ExpectTrue(optionalVariantsOk, t) {
		return
	}
}

// GetInjectedDependencies() DependenciesIfc

func TestThat_DependencyInjectable_GetInjectedDependencies_ReturnsEmpty_ForNoDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()

	// Test
	actual := sut.GetInjectedDependencies()

	// Verify
	if !ExpectNonNil(actual, t) {
		return
	}
	if !ExpectInt(0, len(actual.GetAllVariants()), t) {
		return
	}
}

func TestThat_DependencyInjectable_GetInjectedDependencies_ReturnsExpectedSet_ForInjectedDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()
	sut.InjectDependencies(
		NewDependencyInstance("requireddep", sut),
		NewDependencyInstance("requireddep", sut).SetVariant("vname"),
	)

	// Test
	actual := sut.GetInjectedDependencies()

	// Verify
	if !ExpectNonNil(actual, t) {
		return
	}
	actualVariants := actual.GetAllVariants()
	if !ExpectInt(1, len(actualVariants), t) {
		return
	}

	actualInjected, okInjected := actualVariants["requireddep"]
	if !ExpectTrue(okInjected, t) {
		return
	}
	if !ExpectInt(2, len(actualInjected), t) {
		return
	}
	injectedVariants := strings.Join(actualInjected, ",")
	injectedVariantsOk := (injectedVariants == DEP_VARIANT_DEFAULT+",vname") || (injectedVariants == "vname,"+DEP_VARIANT_DEFAULT)
	if !ExpectTrue(injectedVariantsOk, t) {
		return
	}
}

// GetMissingDependencies() DependenciesIfc
func TestThat_DependencyInjectable_GetMissingDependencies_ReturnsEmpty_ForNoDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()

	// Test
	actual := sut.GetMissingDependencies()

	// Verify
	if !ExpectNonNil(actual, t) {
		return
	}
	if !ExpectInt(0, len(actual.GetAllVariants()), t) {
		return
	}
}

func TestThat_DependencyInjectable_GetMissingDependencies_ReturnsEmptySet_ForOptionalDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("optionaldep"),
		NewDependency("optionaldep").SetVariant("vname"),
	)

	// Test
	actual := sut.GetMissingDependencies()

	// Verify
	if !ExpectNonNil(actual, t) {
		return
	}
	actualVariants := actual.GetAllVariants()
	if !ExpectInt(0, len(actualVariants), t) {
		return
	}
}

func TestThat_DependencyInjectable_GetMissingDependencies_ReturnsExpectedSet_ForRequiredDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("optionaldep"),
		NewDependency("optionaldep").SetVariant("vname"),
		NewDependency("requireddep").SetRequired(),
		NewDependency("requireddep").SetRequired().SetVariant("vname"),
	)

	// Test
	actual := sut.GetMissingDependencies()

	// Verify
	if !ExpectNonNil(actual, t) {
		return
	}
	actualVariants := actual.GetAllVariants()
	if !ExpectInt(1, len(actualVariants), t) {
		return
	}

	actualMissing, okMissing := actualVariants["requireddep"]
	if !ExpectTrue(okMissing, t) {
		return
	}
	if !ExpectInt(2, len(actualMissing), t) {
		return
	}
	missingVariants := strings.Join(actualMissing, ",")
	missingVariantsOk := (missingVariants == DEP_VARIANT_DEFAULT+",vname") || (missingVariants == "vname,"+DEP_VARIANT_DEFAULT)
	if !ExpectTrue(missingVariantsOk, t) {
		return
	}
}

func TestThat_DependencyInjectable_GetMissingDependencies_ReturnsEmptySet_ForInjectedDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("optionaldep"),
		NewDependency("optionaldep").SetVariant("vname"),
		NewDependency("requireddep").SetRequired(),
		NewDependency("requireddep").SetRequired().SetVariant("vname"),
	)
	sut.InjectDependencies(
		NewDependencyInstance("requireddep", sut),
		NewDependencyInstance("requireddep", sut).SetVariant("vname"),
	)

	// Test
	actual := sut.GetMissingDependencies()

	// Verify
	if !ExpectNonNil(actual, t) {
		return
	}
	actualVariants := actual.GetAllVariants()
	if !ExpectInt(0, len(actualVariants), t) {
		return
	}
}

// GetUnknownDependencies() DependenciesIfc
func TestThat_DependencyInjectable_GetUnknownDependencies_ReturnsEmpty_ForNoDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable()

	// Test
	actual := sut.GetUnknownDependencies()

	// Verify
	if !ExpectNonNil(actual, t) {
		return
	}
	if !ExpectInt(0, len(actual.GetAllVariants()), t) {
		return
	}
}

func TestThat_DependencyInjectable_GetUnknownDependencies_ReturnsExpectedSet_ForUnknownDependencies(t *testing.T) {
	// Setup
	sut := NewDependencyInjectable(
		NewDependency("optionaldep"),
		NewDependency("optionaldep").SetVariant("vname"),
		NewDependency("requireddep").SetRequired(),
		NewDependency("requireddep").SetRequired().SetVariant("vname"),
	)
	sut.InjectDependencies(
		NewDependencyInstance("unknowndep", sut),
		NewDependencyInstance("unknowndep", sut).SetVariant("vname"),
		NewDependencyInstance("requireddep", sut),
		NewDependencyInstance("requireddep", sut).SetVariant("vname"),
		NewDependencyInstance("optionaldep", sut),
		NewDependencyInstance("optionaldep", sut).SetVariant("vname"),
	)

	// Test
	actual := sut.GetUnknownDependencies()

	// Verify
	if !ExpectNonNil(actual, t) {
		return
	}
	actualVariants := actual.GetAllVariants()
	if !ExpectInt(1, len(actualVariants), t) {
		return
	}

	actualUnknown, okUnknown := actualVariants["unknowndep"]
	if !ExpectTrue(okUnknown, t) {
		return
	}
	if !ExpectInt(2, len(actualUnknown), t) {
		return
	}
	unknownVariants := strings.Join(actualUnknown, ",")
	unknownVariantsOk := (unknownVariants == DEP_VARIANT_DEFAULT+",vname") || (unknownVariants == "vname,"+DEP_VARIANT_DEFAULT)
	if !ExpectTrue(unknownVariantsOk, t) {
		return
	}
}

func TestThat_DependencyInjectable_AddDeclaredDependencies_AddsAndClassifiesDeclarations(t *testing.T) {
	sut := NewDependencyInjectable()
	required := NewDependency("database").SetRequired().SetVariant("primary")
	optional := NewDependency("logger")

	if actual := sut.AddDeclaredDependencies(required, optional); actual != sut {
		t.Fatal("AddDeclaredDependencies should return the injectable")
	}

	declared := sut.GetDeclaredDependencies()
	if !declared.HasVariant("database", "primary") || !declared.HasVariant("logger", DEP_VARIANT_DEFAULT) {
		t.Fatalf("declared dependencies = %#v", declared.GetAllVariants())
	}
	if !sut.GetRequiredDependencies().HasVariant("database", "primary") {
		t.Fatal("added required dependency was not classified as required")
	}
	if !sut.GetOptionalDependencies().HasVariant("logger", DEP_VARIANT_DEFAULT) {
		t.Fatal("added optional dependency was not classified as optional")
	}
}

func TestThat_DependencyInjectable_ReturnsInjectedInstancesByRequirement(t *testing.T) {
	sut := NewDependencyInjectable(
		NewDependency("database").SetRequired(),
		NewDependency("database").SetRequired().SetVariant("replica"),
		NewDependency("logger"),
		NewDependency("logger").SetVariant("structured"),
	)

	requiredDefault := &struct{ name string }{"database-default"}
	requiredReplica := &struct{ name string }{"database-replica"}
	optionalDefault := &struct{ name string }{"logger-default"}
	optionalStructured := &struct{ name string }{"logger-structured"}
	unknownDefault := &struct{ name string }{"unknown-default"}
	unknownVariant := &struct{ name string }{"unknown-variant"}

	if err := sut.InjectDependencies(
		NewDependencyInstance("database", requiredDefault),
		NewDependencyInstance("database", requiredReplica).SetVariant("replica"),
		NewDependencyInstance("logger", optionalDefault),
		NewDependencyInstance("logger", optionalStructured).SetVariant("structured"),
		NewDependencyInstance("unlisted", unknownDefault),
		NewDependencyInstance("unlisted", unknownVariant).SetVariant("alternate"),
	); err != nil {
		t.Fatal(err)
	}

	checks := []struct {
		name      string
		instances []dependencyInstance
		expected  map[string]interface{}
	}{
		{
			name:      "required",
			instances: sut.GetRequiredDependencyInstances(),
			expected: map[string]interface{}{
				"database:default": requiredDefault,
				"database:replica": requiredReplica,
			},
		},
		{
			name:      "optional",
			instances: sut.GetOptionalDependencyInstances(),
			expected: map[string]interface{}{
				"logger:default":    optionalDefault,
				"logger:structured": optionalStructured,
			},
		},
		{
			name:      "unknown",
			instances: sut.GetUnknownDependencyInstances(),
			expected: map[string]interface{}{
				"unlisted:default":   unknownDefault,
				"unlisted:alternate": unknownVariant,
			},
		},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			if len(check.instances) != len(check.expected) {
				t.Fatalf("got %d instances, want %d", len(check.instances), len(check.expected))
			}
			for _, instance := range check.instances {
				key := instance.GetName() + ":" + instance.GetVariant()
				expected, ok := check.expected[key]
				if !ok {
					t.Errorf("unexpected dependency instance %q", key)
					continue
				}
				if instance.GetInstance() != expected {
					t.Errorf("%s instance = %v, want %v", key, instance.GetInstance(), expected)
				}
			}
		})
	}
}

func TestThat_DependencyInjectable_ReturnsNoInstanceListsWhenEmpty(t *testing.T) {
	sut := NewDependencyInjectable()
	if got := sut.GetRequiredDependencyInstances(); len(got) != 0 {
		t.Errorf("required instances = %v, want none", got)
	}
	if got := sut.GetOptionalDependencyInstances(); len(got) != 0 {
		t.Errorf("optional instances = %v, want none", got)
	}
	if got := sut.GetUnknownDependencyInstances(); len(got) != 0 {
		t.Errorf("unknown instances = %v, want none", got)
	}
}
