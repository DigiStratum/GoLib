package objectstoremanager

import (
	"fmt"
	"testing"

	obj "github.com/DigiStratum/GoLib/Object"
	objs "github.com/DigiStratum/GoLib/Object/store"
)

type failingObjectStore struct{}

func (failingObjectStore) GetObject(string) (*obj.Object, error) {
	return nil, fmt.Errorf("store unavailable")
}

func (failingObjectStore) HasObject(string) bool { return false }

func putObject(t *testing.T, objectStore *objs.MutableObjectStore, path, content string) {
	t.Helper()
	object := obj.NewObject()
	object.SetContent(&content)
	if err := objectStore.PutObject(path, object); err != nil {
		t.Fatal(err)
	}
}

func TestObjectStoreManagerScansInPriorityOrder(t *testing.T) {
	first := objs.NewMutableObjectStore()
	second := objs.NewMutableObjectStore()
	putObject(t, first, "shared", "first")
	putObject(t, second, "shared", "second")

	manager := NewObjectStoreManager()
	manager.AddObjectStore(first)
	manager.AddObjectStore(second)

	if actual := manager.GetObject("shared").GetContent(); actual == nil || *actual != "first" {
		t.Fatalf("GetObject returned %v, want first store's object", actual)
	}
	if manager.GetObject("missing") != nil {
		t.Fatal("GetObject should return nil for a missing object")
	}
}

func TestObjectStoreManagerNamedStoreLookupAndDuplicateNames(t *testing.T) {
	first := objs.NewMutableObjectStore()
	second := objs.NewMutableObjectStore()
	putObject(t, first, "item", "first")
	putObject(t, second, "item", "second")

	manager := NewObjectStoreManager()
	if err := manager.AddNamedObjectStore("first", first); err != nil {
		t.Fatal(err)
	}
	if err := manager.AddNamedObjectStore("second", second); err != nil {
		t.Fatal(err)
	}
	if actual := manager.GetNamedObjectStoreObject("second", "item").GetContent(); actual == nil || *actual != "second" {
		t.Fatalf("named lookup returned %v, want second store's object", actual)
	}
	if manager.GetNamedObjectStoreObject("unknown", "item") != nil {
		t.Fatal("unknown store should return nil")
	}
	if err := manager.AddNamedObjectStore("first", second); err == nil {
		t.Fatal("adding a duplicate store name should return an error")
	}
	if actual := manager.GetNamedObjectStoreObject("first", "item").GetContent(); actual == nil || *actual != "first" {
		t.Fatalf("duplicate registration changed existing mapping: %v", actual)
	}
}

func TestObjectStoreManagerLanguageAndContextLookup(t *testing.T) {
	objectStore := objs.NewMutableObjectStore()
	putObject(t, objectStore, "public/default/page", "default")
	putObject(t, objectStore, "public/context/en/page", "contextualized")
	putObject(t, objectStore, "private/en/page", "private")

	manager := NewObjectStoreManager()
	manager.AddObjectStore(objectStore)

	languages := []string{"fr"}
	if actual := manager.FindMultilingualObject("public", &languages, "page").GetContent(); actual == nil || *actual != "default" {
		t.Fatalf("multilingual fallback returned %v, want default language", actual)
	}
	languages = []string{"en"}
	if actual := manager.FindContextualizedObject("public", "context", &languages, "page").GetContent(); actual == nil || *actual != "contextualized" {
		t.Fatalf("context lookup returned %v", actual)
	}
	contexts := []string{"missing", "context"}
	if actual := manager.FindObject("public", &contexts, &languages, "page").GetContent(); actual == nil || *actual != "contextualized" {
		t.Fatalf("possible-context lookup returned %v", actual)
	}
	if actual := manager.FindPrivateObject("en", "page").GetContent(); actual == nil || *actual != "private" {
		t.Fatalf("private lookup returned %v", actual)
	}
}

func TestObjectStoreManagerFindsTemplatePath(t *testing.T) {
	objectStore := objs.NewMutableObjectStore()
	putObject(t, objectStore, "private/en/templates/welcome.mustache", "Hello")
	manager := NewObjectStoreManager()
	manager.AddObjectStore(objectStore)

	if actual := manager.FindTemplate("en", "welcome").GetContent(); actual == nil || *actual != "Hello" {
		t.Fatalf("template lookup returned %v", actual)
	}
	if manager.FindTemplate("en", "missing") != nil {
		t.Fatal("missing template should return nil")
	}
}

func TestObjectStoreManagerNamedSearchVariants(t *testing.T) {
	objectStore := objs.NewMutableObjectStore()
	putObject(t, objectStore, "public/context/en/page", "context")
	putObject(t, objectStore, "private/en/page", "private")
	putObject(t, objectStore, "private/en/templates/home.mustache", "template")
	putObject(t, objectStore, "assets/en/file", "asset")

	manager := NewObjectStoreManager()
	if err := manager.AddNamedObjectStore("named", objectStore); err != nil {
		t.Fatal(err)
	}
	languages := []string{"en"}
	checks := []struct {
		name string
		got  *obj.Object
		want string
	}{
		{"contextualized", manager.FindNamedObjectStoreContextualizedObject("named", "public", "context", &languages, "page"), "context"},
		{"scoped", manager.FindNamedObjectStoreScopedObject("named", "private", "en", "page"), "private"},
		{"private", manager.FindNamedObjectStorePrivateObject("named", "en", "page"), "private"},
		{"template", manager.FindNamedObjectStoreTemplate("named", "en", "home"), "template"},
		{"multilingual", manager.FindNamedObjectStoreMultilingualObject("named", "assets", &languages, "file"), "asset"},
	}
	for _, check := range checks {
		if check.got == nil || check.got.GetContent() == nil || *check.got.GetContent() != check.want {
			t.Errorf("%s lookup returned %v, want %q", check.name, check.got, check.want)
		}
	}
	if manager.FindObject("public", &[]string{"missing"}, &languages, "page") != nil {
		t.Fatal("FindObject should return nil when no context matches")
	}
}

func TestObjectStoreManagerSkipsStoreErrors(t *testing.T) {
	objectStore := objs.NewMutableObjectStore()
	putObject(t, objectStore, "item", "found")
	manager := NewObjectStoreManager()
	manager.AddObjectStore(failingObjectStore{})
	manager.AddObjectStore(objectStore)

	if actual := manager.GetObject("item"); actual == nil || actual.GetContent() == nil || *actual.GetContent() != "found" {
		t.Fatalf("GetObject did not continue after a store error: %v", actual)
	}
}
