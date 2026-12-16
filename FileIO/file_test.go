package fileio

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	. "github.com/DigiStratum/GoLib/Testing"
)

const TEST_RESOURCE_DIR = "res_test"
const TEST_FILE = "testfile.txt"
const MISSING_FILE = "missingfile.txt"

func TestThat_File_Returns_FileIfc(t *testing.T) {
	// Test
	var sut FileIfc = File(MISSING_FILE)

	// Verify
	ExpectNonNil(sut, t)
}

func TestThat_File_GetPath_Returns_OriginalPath(t *testing.T) {
	// Setup
	sut := File(MISSING_FILE)

	// Test
	actual := sut.GetPath()

	// Verify
	ExpectString(MISSING_FILE, actual, t)
}

/*
// There does not appear to be a code path to inject an error in to system libraries that causes this to fail
// ref: https://stackoverflow.com/questions/16742331/how-to-mock-abstract-filesystem-in-go
func TestThat_File_GetAbsPath_Returns_Error_ForBadFilepath(t *testing.T) {
	// Setup
	sut := File("")

	// Test
	actual, err := sut.GetAbsPath()

	// Verify
	ExpectNil(actual, t)
	ExpectError(err, t)
}
*/

func TestThat_File_GetAbsPath_Returns_GoodPath(t *testing.T) {
	// Setup
	_, filename, _, _ := runtime.Caller(0)
	expected := filepath.Join(filepath.Dir(filename), MISSING_FILE)
	sut := File(filepath.Join(".", MISSING_FILE))

	// Test
	actual, err := sut.GetAbsPath()

	// Verify
	ExpectNonNil(actual, t)
	ExpectNoError(err, t)
	ExpectString(expected, *actual, t)
}

func TestThat_File_Exists_Returns_False_ForMissingFile(t *testing.T) {
	// Setup
	sut := File(MISSING_FILE)

	// Test
	actual := sut.Exists()

	// Verify
	ExpectFalse(actual, t)
}

func TestThat_File_Exists_Returns_True_ForGoodFile(t *testing.T) {
	// Setup
	sut := File(filepath.Join(TEST_RESOURCE_DIR, TEST_FILE))

	// Test
	actual := sut.Exists()

	// Verify
	ExpectTrue(actual, t)
}

func TestThat_File_GetName_Returns_Name_ForGoodFile(t *testing.T) {
	// Setup
	sut := File(filepath.Join(TEST_RESOURCE_DIR, TEST_FILE))

	// Test
	actual, err := sut.GetName()

	// Verify
	ExpectNoError(err, t)
	ExpectNonNil(actual, t)
	ExpectString(TEST_FILE, *actual, t)
}

func TestThat_File_GetName_Returns_Error_ForMissingFile(t *testing.T) {
	// Setup
	sut := File(MISSING_FILE)

	// Test
	actual, err := sut.GetName()

	// Verify
	ExpectError(err, t)
	ExpectNil(actual, t)
}

func TestThat_File_GetSize_Returns_Error_ForMissingFile(t *testing.T) {
	// Setup
	sut := File(MISSING_FILE)

	// Test
	actual, err := sut.GetSize()

	// Verify
	ExpectError(err, t)
	ExpectNil(actual, t)
}

func TestThat_File_GetSize_Returns_Number_ForGoodFile(t *testing.T) {
	// Setup
	sut := File(filepath.Join(TEST_RESOURCE_DIR, TEST_FILE))

	// Test
	actual, err := sut.GetSize()

	// Verify
	ExpectNoError(err, t)
	ExpectNonNil(actual, t)
	ExpectInt64(21, *actual, t)
}

func TestThat_File_GetMode_Returns_Error_ForMissingFile(t *testing.T) {
	// Setup
	sut := File(MISSING_FILE)

	// Test
	actual, err := sut.GetMode()

	// Verify
	ExpectError(err, t)
	ExpectNil(actual, t)
}

func TestThat_File_GetMode_Returns_FileMode_ForGoodFile(t *testing.T) {
	// Setup
	sut := File(filepath.Join(TEST_RESOURCE_DIR, TEST_FILE))

	// Test
	actual, err := sut.GetMode()

	// Verify
	ExpectNoError(err, t)
	ExpectNonNil(actual, t)
}

func TestThat_File_GetModTime_Returns_Error_ForMissingFile(t *testing.T) {
	// Setup
	sut := File(MISSING_FILE)

	// Test
	actual, err := sut.GetModTime()

	// Verify
	ExpectError(err, t)
	ExpectNil(actual, t)
}

func TestThat_File_GetModTime_Returns_Time_ForGoodFile(t *testing.T) {
	// Setup
	sut := File(filepath.Join(TEST_RESOURCE_DIR, TEST_FILE))

	// Test
	actual, err := sut.GetModTime()

	// Verify
	ExpectNoError(err, t)
	ExpectNonNil(actual, t)
}

func TestThat_File_IsDir_Returns_Error_ForMissingFile(t *testing.T) {
	// Setup
	sut := File(MISSING_FILE)

	// Test
	_, err := sut.IsDir()

	// Verify
	ExpectError(err, t)
}

func TestThat_File_IsDir_Returns_True_ForGoodFileDir(t *testing.T) {
	// Setup
	sut := File(".")

	// Test
	actual, err := sut.IsDir()

	// Verify
	ExpectNoError(err, t)
	ExpectTrue(actual, t)
}

func TestThat_File_GetSys_Returns_Error_ForMissingFile(t *testing.T) {
	// Setup
	sut := File(MISSING_FILE)

	// Test
	_, err := sut.GetSys()

	// Verify
	ExpectError(err, t)
}

func TestThat_File_GetSys_Returns_Something_ForGoodFileDir(t *testing.T) {
	// Setup
	sut := File(filepath.Join(TEST_RESOURCE_DIR, TEST_FILE))

	// Test
	actual, err := sut.GetSys()

	// Verify
	ExpectNoError(err, t)
	ExpectNonNil(actual, t)
}

func TestThat_File_ReadWriteCopyRenameAndDelete_Work(t *testing.T) {
	tempDir := t.TempDir()
	path := filepath.Join(tempDir, TEST_FILE)
	sut := File(path)

	ExpectString(TEST_FILE, sut.GetBasename(), t)
	absBasename, err := sut.GetAbsBasename()
	ExpectNoError(err, t)
	ExpectString(TEST_FILE, *absBasename, t)

	if err := sut.Create(); err != nil {
		t.Fatal(err)
	}
	ExpectTrue(sut.Exists(), t)

	content := "first contents"
	if err := sut.WriteString(&content); err != nil {
		t.Fatal(err)
	}
	readString, err := sut.ReadString()
	ExpectNoError(err, t)
	ExpectString(content, *readString, t)

	bytes := []byte{0, 1, 2, 255}
	if err := sut.WriteBytes(&bytes); err != nil {
		t.Fatal(err)
	}
	readBytes, err := sut.ReadBytes()
	ExpectNoError(err, t)
	ExpectInt(len(bytes), len(*readBytes), t)
	for i := range bytes {
		ExpectInt(int(bytes[i]), int((*readBytes)[i]), t)
	}

	fileDestination := File(filepath.Join(tempDir, "copy.txt"))
	if err := fileDestination.Create(); err != nil {
		t.Fatal(err)
	}
	if err := sut.CopyTo(fileDestination.GetPath()); err != nil {
		t.Fatal(err)
	}
	copiedBytes, err := os.ReadFile(fileDestination.GetPath())
	if err != nil {
		t.Fatal(err)
	}
	ExpectInt(len(bytes), len(copiedBytes), t)

	dirDestination := filepath.Join(tempDir, "destination")
	if err := os.Mkdir(dirDestination, 0755); err != nil {
		t.Fatal(err)
	}
	if err := sut.CopyTo(dirDestination); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dirDestination, TEST_FILE)); err != nil {
		t.Fatal(err)
	}

	renamedPath := filepath.Join(tempDir, "renamed.txt")
	if err := sut.Rename(renamedPath); err != nil {
		t.Fatal(err)
	}
	ExpectString(renamedPath, sut.GetPath(), t)
	ExpectTrue(sut.Exists(), t)
	if err := sut.Delete(); err != nil {
		t.Fatal(err)
	}
	ExpectFalse(sut.Exists(), t)
}

func TestThat_File_CopyTo_ReturnsErrorForInvalidSourceOrDestination(t *testing.T) {
	tempDir := t.TempDir()
	if err := File(filepath.Join(tempDir, "source.txt")).CopyTo(tempDir); err == nil {
		t.Fatal("expected an error for a missing source file")
	}

	sourcePath := filepath.Join(tempDir, "source.txt")
	content := "source"
	if err := File(sourcePath).WriteString(&content); err != nil {
		t.Fatal(err)
	}
	if err := File(sourcePath).CopyTo(filepath.Join(tempDir, "missing-destination")); err == nil {
		t.Fatal("expected an error for a missing destination")
	}
}

func TestFileReadCreateRenameAndDeleteErrorPaths(t *testing.T) {
	tempDir := t.TempDir()
	missingPath := filepath.Join(tempDir, "missing.txt")
	missing := File(missingPath)

	if value, err := missing.ReadString(); err == nil || value != nil {
		t.Fatalf("ReadString() = (%v, %v), want an error and nil value", value, err)
	}
	if value, err := missing.ReadBytes(); err == nil || value != nil {
		t.Fatalf("ReadBytes() = (%v, %v), want an error and nil value", value, err)
	}
	if err := missing.Delete(); err != nil {
		t.Fatalf("Delete() for a missing file = %v, want nil", err)
	}
	if err := missing.Rename(filepath.Join(tempDir, "renamed.txt")); err != nil {
		t.Fatalf("Rename() for a missing file = %v, want nil", err)
	}

	if err := File(filepath.Join(tempDir, "missing-parent", "file.txt")).Create(); err == nil {
		t.Fatal("Create() should fail when the parent directory does not exist")
	}

	sourcePath := filepath.Join(tempDir, "source.txt")
	content := "contents"
	source := File(sourcePath)
	if err := source.WriteString(&content); err != nil {
		t.Fatal(err)
	}
	if err := source.Create(); err != nil {
		t.Fatalf("Create() for an existing file = %v, want nil", err)
	}

	destination := filepath.Join(tempDir, "missing-parent", "renamed.txt")
	if err := source.Rename(destination); err == nil {
		t.Fatal("Rename() should fail when the destination parent does not exist")
	}
	if source.GetPath() != sourcePath || !source.Exists() {
		t.Fatal("failed Rename() changed or removed the source file")
	}
}
