package prototype

import (
	"testing"

	objf "github.com/DigiStratum/GoLib/Object/field"
)

func TestObjectPrototypeCreatesObjectsWithDefinedFields(t *testing.T) {
	prototype := NewObjectPrototype()
	prototype.SetFieldType("name", objf.NewObjectFieldTypeFromOFType(objf.OFT_TEXTUAL))

	object := prototype.NewObject()
	if !object.HasField("name") {
		t.Fatal("prototype-created object is missing its defined field")
	}
	if actual := object.GetFieldType("name"); actual == nil || actual.GetType() != objf.OFT_TEXTUAL {
		t.Fatalf("prototype field type = %v", actual)
	}
}
