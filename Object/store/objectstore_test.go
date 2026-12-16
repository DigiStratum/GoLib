package store

import (
	"testing"

	obj "github.com/DigiStratum/GoLib/Object"
	objc "github.com/DigiStratum/GoLib/Object/collection"
)

func TestObjectStoreGetAndHasObject(t *testing.T) {
	collection := objc.NewObjectCollection()
	expected := obj.NewObject()
	content := "stored"
	expected.SetContent(&content)
	if err := collection.PutObject("docs/readme", expected); err != nil {
		t.Fatal(err)
	}

	store := NewObjectStorePreloaded(collection)
	if !store.HasObject("docs/readme") {
		t.Fatal("HasObject should find the preloaded object")
	}
	actual, err := store.GetObject("docs/readme")
	if err != nil || actual != expected {
		t.Fatalf("GetObject = (%v, %v), want preloaded object", actual, err)
	}
	if actual, err := store.GetObject("missing"); err != nil || actual != nil {
		t.Fatalf("GetObject(missing) = (%v, %v), want (nil, nil)", actual, err)
	}
}

func TestObjectStorePreloadedNilStartsEmpty(t *testing.T) {
	store := NewObjectStorePreloaded(nil)
	if store == nil {
		t.Fatal("NewObjectStorePreloaded(nil) returned nil")
	}
	if store.HasObject("missing") {
		t.Fatal("new store should not contain objects")
	}
}

func TestMutableObjectStorePutObject(t *testing.T) {
	store := NewMutableObjectStore()
	object := obj.NewObject()
	content := "mutable"
	object.SetContent(&content)

	if err := store.PutObject("entry", object); err != nil {
		t.Fatal(err)
	}
	if !store.HasObject("entry") {
		t.Fatal("HasObject should find a newly stored object")
	}
	actual, err := store.GetObject("entry")
	if err != nil || actual != object {
		t.Fatalf("GetObject = (%v, %v), want stored object", actual, err)
	}
	if err := store.PutObject("nil", nil); err == nil {
		t.Fatal("PutObject(nil) should return an error")
	}
}

func TestNewObjectStoreConfigFromJSONObject(t *testing.T) {
	store := NewMutableObjectStore()
	object := obj.NewObject()
	jsonContent := `{"appName":"example","timeout":"30"}`
	object.SetContent(&jsonContent)
	if err := store.PutObject("config/app", object); err != nil {
		t.Fatal(err)
	}

	config, err := NewObjectStoreConfig(&store.ObjectStore, "config/app")
	if err != nil {
		t.Fatal(err)
	}
	if actual := config.Get("appName"); actual == nil || *actual != "example" {
		t.Fatalf("appName = %v, want example", actual)
	}
	if actual := config.Get("timeout"); actual == nil || *actual != "30" {
		t.Fatalf("timeout = %v, want 30", actual)
	}
}

func TestNewObjectStoreConfigRejectsMissingOrInvalidContent(t *testing.T) {
	if _, err := NewObjectStoreConfig(nil, "config"); err == nil {
		t.Fatal("nil object store should return an error")
	}
	store := NewMutableObjectStore()
	if _, err := NewObjectStoreConfig(&store.ObjectStore, "missing"); err == nil {
		t.Fatal("missing config object should return an error")
	}

	noContent := obj.NewObject()
	if err := store.PutObject("no-content", noContent); err != nil {
		t.Fatal(err)
	}
	if _, err := NewObjectStoreConfig(&store.ObjectStore, "no-content"); err == nil {
		t.Fatal("config object without content should return an error")
	}

	invalidObject := obj.NewObject()
	invalidJSON := `{"bad":`
	invalidObject.SetContent(&invalidJSON)
	if err := store.PutObject("invalid", invalidObject); err != nil {
		t.Fatal(err)
	}
	if _, err := NewObjectStoreConfig(&store.ObjectStore, "invalid"); err == nil {
		t.Fatal("invalid JSON should return an error")
	}
}
