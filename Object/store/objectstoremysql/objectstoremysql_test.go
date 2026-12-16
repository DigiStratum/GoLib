package objectstoremysql

import (
	"testing"

	cfg "github.com/DigiStratum/GoLib/Config"
	obj "github.com/DigiStratum/GoLib/Object"
)

func mysqlConfig() *cfg.Config {
	config := cfg.NewConfig()
	config.Set("dsn", "user:pass@tcp(localhost:3306)/test")
	return config
}

func TestMySQLStoreConfigurationAndCacheBehavior(t *testing.T) {
	store := NewObjectStoreMySQL()
	if _, err := store.GetObject("item"); err == nil {
		t.Fatal("GetObject before Configure should return an error")
	}
	if _, err := store.HasObject("item"); err == nil {
		t.Fatal("HasObject before Configure should return an error")
	}
	if err := store.PutObject("item", obj.NewObject()); err == nil {
		t.Fatal("PutObject before Configure should return an error")
	}
	if err := store.Configure(nil); err == nil {
		t.Fatal("Configure(nil) should return an error")
	}
	if err := store.Configure(cfg.NewConfig()); err == nil {
		t.Fatal("incomplete configuration should return an error")
	}
	if err := store.Configure(mysqlConfig()); err != nil {
		t.Fatal(err)
	}

	expected := obj.NewObject()
	content := "cached"
	expected.SetContent(&content)
	if err := store.readCache.PutObject("item", expected); err != nil {
		t.Fatal(err)
	}
	actual, err := store.GetObject("item")
	if err != nil || actual != expected {
		t.Fatalf("cached GetObject = (%v, %v)", actual, err)
	}
	if exists, err := store.HasObject("item"); err != nil || exists {
		t.Fatalf("HasObject currently reports unimplemented database lookups as (%v, %v)", exists, err)
	}
	if err := store.PutObject("item", expected); err == nil {
		t.Fatal("PutObject should report that database writes are unimplemented")
	}
}

func TestMySQLStoreParsesURLPathAndRejectsMalformedPaths(t *testing.T) {
	store := NewObjectStoreMySQL()
	parsed, err := store.parsePath("user%20spec?name=Ada+Lovelace&empty=")
	if err != nil {
		t.Fatal(err)
	}
	if parsed.ObjectSpecName != "user spec" || parsed.Keys["name"] != "Ada Lovelace" || parsed.Keys["empty"] != "" {
		t.Fatalf("parsed path = %#v", parsed)
	}

	for _, path := range []string{
		"spec?one=1?two=2",
		"%zz?key=value",
		"spec?missing-equals",
		"spec?key=a=b",
		"spec?%zz=value",
		"spec?key=%zz",
	} {
		if _, err := store.parsePath(path); err == nil {
			t.Errorf("parsePath(%q) should return an error", path)
		}
	}
}
