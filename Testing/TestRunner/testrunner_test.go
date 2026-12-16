package TestRunner

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFixtureFile(t *testing.T, root, name, content string) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func makeGoTestModule(t *testing.T, failing bool) string {
	t.Helper()
	root := t.TempDir()
	writeFixtureFile(t, root, "go.mod", "module fixture.test/project\n\ngo 1.20\n")
	writeFixtureFile(t, root, "fixture.go", "package fixture\n")
	testBody := "package fixture\nimport \"testing\"\nfunc TestFixture(t *testing.T) {}\n"
	if failing {
		testBody = "package fixture\nimport \"testing\"\nfunc TestFixture(t *testing.T) { t.Fatal(\"fixture failure\") }\n"
	}
	writeFixtureFile(t, root, "fixture_test.go", testBody)
	return root
}

func TestFindGoDirectoriesAndTestPackages(t *testing.T) {
	root := t.TempDir()
	writeFixtureFile(t, root, "root.go", "package root\n")
	writeFixtureFile(t, root, "pkg/pkg.go", "package pkg\n")
	writeFixtureFile(t, root, "pkg/pkg_test.go", "package pkg\n")
	writeFixtureFile(t, root, "vendor/ignored.go", "package ignored\n")
	writeFixtureFile(t, root, "_generated/ignored.go", "package ignored\n")

	runner := NewTestRunner(DefaultOptions())
	dirs, err := runner.FindGoDirectories(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) != 2 || !containsDirectory(dirs, root) || !containsDirectory(dirs, filepath.Join(root, "pkg")) {
		t.Fatalf("Go directories = %v", dirs)
	}

	packages, err := runner.FindTestPackages(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(packages) != 1 || packages[0] != filepath.Join(root, "pkg") {
		t.Fatalf("test packages = %v", packages)
	}
	if _, err := runner.FindTestPackages(filepath.Join(root, "missing")); err == nil {
		t.Fatal("finding test packages in a missing root should return an error")
	}

	if _, err := runner.FindGoDirectories(filepath.Join(root, "missing")); err == nil {
		t.Fatal("walking a missing root should return an error")
	}
}

func containsDirectory(dirs []string, expected string) bool {
	for _, dir := range dirs {
		if dir == expected {
			return true
		}
	}
	return false
}

func TestTestRunnerOptionsResultsAndNilReceivers(t *testing.T) {
	if options := NewTestRunner(nil).GetOptions(); options == nil || options.Count != 1 || !options.Verbose {
		t.Fatalf("default options = %#v", options)
	}
	var runner *TestRunner
	if runner.GetOptions() != nil || runner.HasFailures() {
		t.Fatal("nil receiver should have no options or failures")
	}
	if _, err := runner.FindGoDirectories("."); err == nil {
		t.Fatal("FindGoDirectories on nil receiver should return an error")
	}
	if _, err := runner.FindTestPackages("."); err == nil {
		t.Fatal("FindTestPackages on nil receiver should return an error")
	}
	if err := runner.RunVet(nil); err == nil {
		t.Fatal("RunVet on nil receiver should return an error")
	}
	if err := runner.RunTests(nil); err == nil {
		t.Fatal("RunTests on nil receiver should return an error")
	}
	if passed, err := runner.RunTestPackages(nil); err == nil || passed {
		t.Fatal("RunTestPackages on nil receiver should return an error")
	}
	if err := runner.RunAll("."); err == nil {
		t.Fatal("RunAll on nil receiver should return an error")
	}
	runner.PrintSummary(0)
}

func TestTestRunnerExecutesVetAndTestsAndRecordsResults(t *testing.T) {
	root := makeGoTestModule(t, false)
	runner := NewTestRunner(&Options{Count: 1})
	if err := runner.RunVet([]string{root}); err != nil {
		t.Fatal(err)
	}
	if len(runner.VetResults) != 1 || !runner.VetResults[0].Success {
		t.Fatalf("vet results = %#v", runner.VetResults)
	}
	if err := runner.RunTests([]string{root}); err != nil {
		t.Fatal(err)
	}
	if len(runner.TestResults) != 1 || !runner.TestResults[0].Success {
		t.Fatalf("test results = %#v", runner.TestResults)
	}
	if runner.HasFailures() {
		t.Fatal("successful runs should not be reported as failures")
	}
	runner.PrintSummary(runner.TestResults[0].Time)
}

func TestTestRunnerSkipVetParallelTestsAndFailures(t *testing.T) {
	root := makeGoTestModule(t, false)
	skipVet := NewTestRunner(&Options{SkipVet: true})
	if err := skipVet.RunVet([]string{root}); err != nil || len(skipVet.VetResults) != 0 {
		t.Fatalf("SkipVet result = (%v, %#v)", err, skipVet.VetResults)
	}

	parallel := NewTestRunner(&Options{Parallel: true, Count: 1})
	if err := parallel.RunTests([]string{root, root}); err != nil {
		t.Fatal(err)
	}
	if len(parallel.TestResults) != 2 {
		t.Fatalf("parallel result count = %d, want 2", len(parallel.TestResults))
	}

	failedRoot := makeGoTestModule(t, true)
	failed := NewTestRunner(&Options{Count: 1})
	if err := failed.RunTests([]string{failedRoot}); err == nil {
		t.Fatal("failing test package should return an error")
	}
	if !failed.HasFailures() || len(failed.TestResults) != 1 || failed.TestResults[0].Success {
		t.Fatalf("failure results = %#v", failed.TestResults)
	}

	failedVet := NewTestRunner(&Options{FailFast: true})
	if err := failedVet.RunVet([]string{filepath.Join(failedRoot, "missing")}); err == nil {
		t.Fatal("failing vet command should return an error")
	}
	if !failedVet.HasFailures() {
		t.Fatal("vet failure should be reflected by HasFailures")
	}
	failedVet.PrintSummary(0)

	nonFailFastVet := NewTestRunner(&Options{})
	if err := nonFailFastVet.RunVet([]string{filepath.Join(failedRoot, "missing")}); err == nil {
		t.Fatal("RunVet should report failures when FailFast is disabled too")
	}

	failFastTests := NewTestRunner(&Options{FailFast: true, Count: 1})
	if err := failFastTests.RunTests([]string{failedRoot, failedRoot}); err == nil {
		t.Fatal("FailFast RunTests should return after the first failed directory")
	}
	if len(failFastTests.TestResults) != 1 {
		t.Fatalf("FailFast recorded %d results, want 1", len(failFastTests.TestResults))
	}
}

func TestTestRunnerRunTestPackagesAndRunAll(t *testing.T) {
	root := makeGoTestModule(t, false)
	runner := NewTestRunner(&Options{SkipVet: true, Count: 1})
	if passed, err := runner.RunTestPackages([]string{root}); err != nil || !passed {
		t.Fatalf("RunTestPackages = (%v, %v)", passed, err)
	}
	if passed, err := runner.RunTestPackages(nil); err != nil || !passed {
		t.Fatalf("RunTestPackages(empty) = (%v, %v)", passed, err)
	}
	withVet := NewTestRunner(&Options{Count: 1})
	if passed, err := withVet.RunTestPackages([]string{root}); err != nil || !passed {
		t.Fatalf("RunTestPackages with vet = (%v, %v)", passed, err)
	}
	failedRoot := makeGoTestModule(t, true)
	if passed, err := runner.RunTestPackages([]string{failedRoot}); err != nil || passed {
		t.Fatalf("failing RunTestPackages = (%v, %v)", passed, err)
	}
	failedAll := NewTestRunner(&Options{SkipVet: true, Count: 1})
	if err := failedAll.RunAll(failedRoot); err == nil {
		t.Fatal("RunAll should return an error when tests fail")
	}

	runAll := NewTestRunner(&Options{SkipVet: true, Count: 1})
	if err := runAll.RunAll(root); err != nil {
		t.Fatal(err)
	}
	if len(runAll.TestResults) != 1 || !runAll.TestResults[0].Success {
		t.Fatalf("RunAll results = %#v", runAll.TestResults)
	}
	if err := runAll.RunAll(filepath.Join(root, "missing")); err == nil {
		t.Fatal("RunAll on a missing root should return an error")
	}
}
