package template

import (
	"testing"

	obj "github.com/DigiStratum/GoLib/Object"
	objs "github.com/DigiStratum/GoLib/Object/store"
	osm "github.com/DigiStratum/GoLib/Object/store/objectstoremanager"
)

func newTemplateManager(t *testing.T, content *string) *osm.ObjectStoreManager {
	t.Helper()
	objectStore := objs.NewMutableObjectStore()
	object := obj.NewObject()
	object.SetContent(content)
	if err := objectStore.PutObject("private/en/templates/welcome.mustache", object); err != nil {
		t.Fatal(err)
	}
	manager := osm.NewObjectStoreManager()
	manager.AddObjectStore(objectStore)
	return manager
}

func TestHydrateTemplateRendersAndCachesTemplate(t *testing.T) {
	content := "Hello {{name}}!"
	templates := NewTemplates(newTemplateManager(t, &content))
	data := map[string]string{"name": "Ada"}

	rendered, err := templates.HydrateTemplate("welcome", "en", &data)
	if err != nil {
		t.Fatal(err)
	}
	if *rendered != "Hello Ada!" {
		t.Fatalf("rendered template = %q", *rendered)
	}

	data["name"] = "Grace"
	rendered, err = templates.HydrateTemplate("welcome", "en", &data)
	if err != nil {
		t.Fatal(err)
	}
	if *rendered != "Hello Grace!" {
		t.Fatalf("cached template render = %q", *rendered)
	}
}

func TestHydrateTemplateReportsMissingOrEmptyTemplates(t *testing.T) {
	missing := NewTemplates(osm.NewObjectStoreManager())
	data := map[string]string{}
	if _, err := missing.HydrateTemplate("missing", "en", &data); err == nil {
		t.Fatal("missing template should return an error")
	}

	emptyContent := (*string)(nil)
	templates := NewTemplates(newTemplateManager(t, emptyContent))
	if _, err := templates.HydrateTemplate("welcome", "en", &data); err == nil {
		t.Fatal("template without content should return an error")
	}
}

func TestHydrateTemplateReportsParseErrors(t *testing.T) {
	invalid := "{{#unclosed}}"
	templates := NewTemplates(newTemplateManager(t, &invalid))
	data := map[string]string{}
	if _, err := templates.HydrateTemplate("welcome", "en", &data); err == nil {
		t.Fatal("invalid mustache template should return an error")
	}
}
