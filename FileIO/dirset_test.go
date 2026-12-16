package fileio

import "testing"

func TestDirSetIteratorReturnsDirectoriesInInsertionOrder(t *testing.T) {
	set := NewDirSet()
	iterator := set.GetIterator()
	if iterator() != nil {
		t.Fatal("empty directory set iterator should return nil")
	}

	firstPath := t.TempDir()
	secondPath := t.TempDir()
	set.AddDir(firstPath)
	set.AddDir(secondPath)
	iterator = set.GetIterator()

	first, ok := iterator().(*dir)
	if !ok || first.path != firstPath {
		t.Fatal("iterator did not return the first directory")
	}
	second, ok := iterator().(*dir)
	if !ok || second.path != secondPath {
		t.Fatal("iterator did not return the second directory")
	}
	if iterator() != nil {
		t.Fatal("directory set iterator should return nil after the final entry")
	}
}
