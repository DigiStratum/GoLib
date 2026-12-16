package testing

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"unsafe"
)

func TestExpectationHelpersAcceptMatchingValues(t *testing.T) {
	if !ExpectUnequal("expected", "actual", t) ||
		!ExpectEqual(42, 42, t) ||
		!ExpectFloat(float32(1.25005), float32(1.25), t) ||
		!ExpectFloat(float32(1.25), float32(1.25005), t) {
		t.Fatal("a matching expectation returned false")
	}

	if !ExpectEmptyString("", t) ||
		!ExpectNonEmptyString("value", t) ||
		!ExpectString("value", "value", t) ||
		!ExpectInt(1, 1, t) ||
		!ExpectInt64(2, 2, t) ||
		!ExpectBool(true, true, t) ||
		!ExpectTrue(true, t) ||
		!ExpectFalse(false, t) ||
		!ExpectFloat64(3.5, 3.50005, t) {
		t.Fatal("a deprecated compatibility expectation returned false")
	}

	if !ExpectError(errors.New("expected"), t) ||
		!ExpectNoError(nil, t) ||
		!ExpectMatch(`^value-\d+$`, "value-42", t) {
		t.Fatal("an error or pattern expectation returned false")
	}

	var nilMap map[string]string
	var nilSlice []string
	var nilFunction func()
	var nilChannel chan int
	var nilUnsafePointer unsafe.Pointer
	if !ExpectNil(nil, t) ||
		!ExpectNil(nilMap, t) ||
		!ExpectNil(nilSlice, t) ||
		!ExpectNil(nilFunction, t) ||
		!ExpectNil(nilChannel, t) ||
		!ExpectNil(nilUnsafePointer, t) {
		t.Fatal("ExpectNil should recognize nil interfaces and typed nils")
	}
	if !ExpectNonNil("value", t) || !ExpectNonNil(0, t) {
		t.Fatal("ExpectNonNil rejected a non-nil value")
	}

	func() {
		defer ExpectPanic(t)
		panic("expected")
	}()
}

func TestExpectationFailureProbe(t *testing.T) {
	if os.Getenv("GOLIB_TESTING_EXPECT_FAILURES") != "1" {
		return
	}

	ExpectUnequal("same", "same", t)
	ExpectEqual(1, 2, t)
	ExpectFloat(1.0, 1.1, t)
	ExpectPanic(t)
	ExpectNil("not nil", t)
	ExpectNonNil((*int)(nil), t)
	var nilMap map[string]string
	ExpectNonNil(nilMap, t)
	ExpectError(nil, t)
	ExpectNoError(errors.New("unexpected"), t)
	ExpectMatch("[", "value", t)
}

func TestExpectationHelpersReportFailures(t *testing.T) {
	command := exec.Command(os.Args[0], "-test.run=^TestExpectationFailureProbe$")
	command.Env = append(os.Environ(), "GOLIB_TESTING_EXPECT_FAILURES=1")
	output, err := command.CombinedOutput()
	if err == nil {
		t.Fatalf("failure probe unexpectedly passed:\n%s", output)
	}

	for _, diagnostic := range []string{
		"ExpectUnequal:",
		"ExpectEqual:",
		"ExpectFloat:",
		"Expect: Panic, Actual: Nope!",
		"Expect: nil, Actual: non-nil",
		"Expect: non-nil, Actual: nil",
		"Expect: error, Actual: nil error",
		"Expect: nil error, Actual: error(",
		"Expect: pattern [",
	} {
		if !strings.Contains(string(output), diagnostic) {
			t.Errorf("failure output missing %q:\n%s", diagnostic, output)
		}
	}
}
