package TestRunner

import (
	"path/filepath"
	"testing"
)

func TestProjectRunnerFindFilesHonorsIgnoredDirectories(t *testing.T) {
	root := t.TempDir()
	writeFixtureFile(t, root, "pkg/runtests.go", "package main\n")
	writeFixtureFile(t, root, "vendor/runtests.go", "package main\n")

	files, err := FindFiles(root, "runtests.go", []string{"vendor"})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0] != filepath.Join(root, "pkg", "runtests.go") {
		t.Fatalf("FindFiles() = %v", files)
	}
	if _, err := FindFiles(filepath.Join(root, "missing"), "runtests.go", nil); err == nil {
		t.Fatal("FindFiles on a missing root should return an error")
	}
}

func TestRunProjectTestsRunsLegacyScriptsAndReportsResults(t *testing.T) {
	root := t.TempDir()
	writeFixtureFile(t, root, "first/t", "exit 0\n")
	writeFixtureFile(t, root, "second/t", "exit 0\n")

	config := &ProjectRunnerConfig{
		RootDir:          root,
		Parallel:         true,
		UseLegacyScripts: true,
		Verbose:          false,
		ProjectName:      "fixture",
	}
	results, err := RunProjectTests(config)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("result count = %d, want 2", len(results))
	}
	for _, result := range results {
		if !result.Success || result.Error != nil {
			t.Errorf("unexpected result: %#v", result)
		}
	}
	if HasTestFailures(results) || HasTestFailures(nil) {
		t.Fatal("successful or empty results should not report failures")
	}
	PrintTestSummary(results, 0)
}

func TestRunProjectTestsReturnsScriptFailures(t *testing.T) {
	root := t.TempDir()
	writeFixtureFile(t, root, "package/t", "exit 1\n")

	results, err := RunProjectTests(&ProjectRunnerConfig{
		RootDir:          root,
		UseLegacyScripts: true,
		Verbose:          false,
	})
	if err == nil {
		t.Fatal("failing legacy script should return an error")
	}
	if len(results) != 1 || results[0].Success || results[0].Error == nil {
		t.Fatalf("failure results = %#v", results)
	}
	if !HasTestFailures(results) {
		t.Fatal("failed result should be detected")
	}
	PrintTestSummary(results, 0)
}

func TestRunProjectTestsRejectsNilAndUnwalkableConfig(t *testing.T) {
	if _, err := RunProjectTests(nil); err == nil {
		t.Fatal("nil config should return an error")
	}
	_, err := RunProjectTests(&ProjectRunnerConfig{
		RootDir:          filepath.Join(t.TempDir(), "missing"),
		UseLegacyScripts: true,
	})
	if err == nil {
		t.Fatal("unwalkable root should return an error")
	}
}

func TestDefaultProjectConfig(t *testing.T) {
	config := DefaultProjectConfig("fixture")
	if config == nil || config.ProjectName != "fixture" || config.RootDir == "" {
		t.Fatalf("default project config = %#v", config)
	}
	if config.CoverageMode != "atomic" || config.UseLegacyScripts {
		t.Fatalf("unexpected defaults: %#v", config)
	}
}

func TestRunProjectTestsUsesGoRunner(t *testing.T) {
	root := t.TempDir()
	writeFixtureFile(t, root, "child/runtests.go", "package main\nfunc main() {}\n")

	results, err := RunProjectTests(&ProjectRunnerConfig{
		RootDir:     root,
		Verbose:     false,
		ProjectName: "fixture",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || !results[0].Success || results[0].Package != "child" {
		t.Fatalf("Go runner results = %#v", results)
	}
}
