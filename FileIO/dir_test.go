package fileio

import (
	"path/filepath"
	"testing"

	. "github.com/DigiStratum/GoLib/Testing"
)

func TestThat_Dir_ManagesDirectoryContents(t *testing.T) {
	tempDir := t.TempDir()
	path := filepath.Join(tempDir, "root")
	sut := Dir(path)
	ExpectFalse(sut.Exists(), t)

	if err := sut.Create(); err != nil {
		t.Fatal(err)
	}
	ExpectTrue(sut.Exists(), t)

	nestedPath := filepath.Join(path, "nested")
	if err := Dir(nestedPath).Create(); err != nil {
		t.Fatal(err)
	}
	rootFileContent := "root file"
	if err := File(filepath.Join(path, "root.txt")).WriteString(&rootFileContent); err != nil {
		t.Fatal(err)
	}
	nestedFileContent := "nested file"
	if err := File(filepath.Join(nestedPath, "nested.txt")).WriteString(&nestedFileContent); err != nil {
		t.Fatal(err)
	}

	files, err := sut.GetFiles()
	ExpectNoError(err, t)
	ExpectInt(2, files.Len(), t)
	matchingFiles, err := sut.GetMatchingFiles(`nested\.txt$`)
	ExpectNoError(err, t)
	ExpectInt(1, matchingFiles.Len(), t)
	if _, err := sut.GetMatchingFiles("["); err == nil {
		t.Fatal("expected an error for an invalid file pattern")
	}

	directories, err := sut.GetDirs()
	ExpectNoError(err, t)
	ExpectInt(2, directories.Len(), t)
	matchingDirs, err := sut.GetMatchingDirs(`nested$`)
	ExpectNoError(err, t)
	ExpectInt(1, matchingDirs.Len(), t)
	if _, err := sut.GetMatchingDirs("["); err == nil {
		t.Fatal("expected an error for an invalid directory pattern")
	}

	renamedPath := filepath.Join(tempDir, "renamed")
	if err := sut.Rename(renamedPath); err != nil {
		t.Fatal(err)
	}
	ExpectTrue(sut.Exists(), t)
	if err := sut.Delete(); err != nil {
		t.Fatal(err)
	}
	ExpectFalse(sut.Exists(), t)
}

func TestThat_Dir_ReturnsErrorsForMissingPath(t *testing.T) {
	sut := Dir(filepath.Join(t.TempDir(), "missing"))
	if _, err := sut.GetFiles(); err == nil {
		t.Fatal("expected an error when listing a missing directory")
	}
	if _, err := sut.GetDirs(); err == nil {
		t.Fatal("expected an error when listing a missing directory")
	}
	if err := sut.Delete(); err != nil {
		t.Fatal(err)
	}
	if err := sut.Rename(filepath.Join(t.TempDir(), "renamed")); err != nil {
		t.Fatal(err)
	}
	ExpectFalse(sut.Exists(), t)
}

func TestDirCreateAndRenameErrorPaths(t *testing.T) {
	tempDir := t.TempDir()
	existingDirPath := filepath.Join(tempDir, "directory")
	directory := Dir(existingDirPath)
	if err := directory.Create(); err != nil {
		t.Fatal(err)
	}
	if err := directory.Create(); err != nil {
		t.Fatalf("Create() for an existing directory = %v, want nil", err)
	}

	blockingFile := filepath.Join(tempDir, "blocking-file")
	content := "file"
	if err := File(blockingFile).WriteString(&content); err != nil {
		t.Fatal(err)
	}
	if err := Dir(blockingFile).Create(); err == nil {
		t.Fatal("Create() should fail when the path is already a file")
	}

	destination := filepath.Join(tempDir, "missing-parent", "renamed")
	if err := directory.Rename(destination); err == nil {
		t.Fatal("Rename() should fail when the destination parent does not exist")
	}
	if !directory.Exists() {
		t.Fatal("failed Rename() marked the source directory as missing")
	}
}
