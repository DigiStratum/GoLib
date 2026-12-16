package TestRunner

import (
	"errors"
	"strings"
	"testing"
)

func TestDefaultPackageRunner(t *testing.T) {
	runner := DefaultPackageRunner()
	if runner == nil || runner.Dir == "" || runner.Name == "" || runner.Options == nil {
		t.Fatalf("default package runner = %#v", runner)
	}
	if runner.Options.Count != 1 || !runner.Options.Verbose {
		t.Fatalf("default package options = %#v", runner.Options)
	}
}

func TestRunPackageTestsRunsSetupTestsAndTeardown(t *testing.T) {
	root := makeGoTestModule(t, false)
	setupCalled, teardownCalled := false, false
	runner := &PackageTestRunner{
		Dir:  root,
		Name: "fixture",
		Options: &Options{
			SkipVet: true,
			Count:   1,
		},
		Setup: func() error {
			setupCalled = true
			return nil
		},
		Teardown: func() error {
			teardownCalled = true
			return nil
		},
	}
	if err := RunPackageTests(runner, false, false, false, "", "", false); err != nil {
		t.Fatal(err)
	}
	if !setupCalled || !teardownCalled {
		t.Fatalf("setup called = %v, teardown called = %v", setupCalled, teardownCalled)
	}
}

func TestRunPackageTestsReportsSetupAndTeardownErrors(t *testing.T) {
	root := makeGoTestModule(t, false)
	setupFailure := errors.New("setup problem")
	teardownCalled := false
	err := RunPackageTests(&PackageTestRunner{
		Dir:     root,
		Options: &Options{SkipVet: true},
		Setup:   func() error { return setupFailure },
		Teardown: func() error {
			teardownCalled = true
			return nil
		},
	}, false, true, false, "", "", true)
	if !errors.Is(err, setupFailure) || teardownCalled {
		t.Fatalf("setup error = %v, teardown called = %v", err, teardownCalled)
	}

	teardownFailure := errors.New("teardown problem")
	err = RunPackageTests(&PackageTestRunner{
		Dir:     root,
		Options: &Options{SkipVet: true},
		Teardown: func() error {
			return teardownFailure
		},
	}, false, false, false, "", "", false)
	if !errors.Is(err, teardownFailure) {
		t.Fatalf("teardown error = %v", err)
	}
}

func TestRunPackageTestsPreservesTestAndTeardownFailures(t *testing.T) {
	root := makeGoTestModule(t, true)
	teardownFailure := errors.New("teardown failure")
	err := RunPackageTests(&PackageTestRunner{
		Dir:     root,
		Options: &Options{SkipVet: true, Count: 1},
		Teardown: func() error {
			return teardownFailure
		},
	}, false, false, false, "", "", true)
	if err == nil || !strings.Contains(err.Error(), "tests failed") || !errors.Is(err, teardownFailure) {
		t.Fatalf("combined failure = %v", err)
	}
}
