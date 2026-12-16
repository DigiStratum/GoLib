package objectstoredynamo

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	cfg "github.com/DigiStratum/GoLib/Config"
	obj "github.com/DigiStratum/GoLib/Object"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
)

func dynamoConfig() *cfg.Config {
	config := cfg.NewConfig()
	config.Set("awsregion", "us-east-1")
	config.Set("tablename", "objects")
	config.Set("primarykey", "path")
	return config
}

func TestDynamoStoreRequiresConfiguration(t *testing.T) {
	store := NewObjectStoreDynamo()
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
}

func TestDynamoStoreUsesCacheAndReportsUnavailableService(t *testing.T) {
	store := NewObjectStoreDynamo()
	if err := store.Configure(dynamoConfig()); err != nil {
		t.Fatal(err)
	}
	service, err := store.getDynamoService()
	if err != nil || service == nil {
		t.Fatalf("getDynamoService() = (%v, %v)", service, err)
	}
	if cachedService, err := store.getDynamoService(); err != nil || cachedService != service {
		t.Fatalf("getDynamoService should reuse its client: (%v, %v)", cachedService, err)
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
	if exists, err := store.HasObject("item"); err != nil || !exists {
		t.Fatalf("cached HasObject = (%v, %v), want true", exists, err)
	}
	if exists, err := store.HasObject("not-cached"); err != nil || exists {
		t.Fatalf("uncached HasObject = (%v, %v), want false", exists, err)
	}
	if err := store.PutObject("item", expected); err == nil || !strings.Contains(err.Error(), "Not Yet Implemented") {
		t.Fatalf("PutObject error = %v, want explicit unimplemented error", err)
	}

	store.awsHelper = nil
	if _, err := store.GetObject("uncached"); err == nil {
		t.Fatal("GetObject without an AWS helper should return an error rather than panic")
	}
}

func TestDynamoStoreFetchesAndDeserializesObject(t *testing.T) {
	const serializedObject = "ser[j64:T2JqZWN0:ImZldGNoZWQi]"
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if got := r.Header.Get("X-Amz-Target"); got != "DynamoDB_20120810.GetItem" {
			t.Errorf("DynamoDB target = %q", got)
		}
		w.Header().Set("Content-Type", "application/x-amz-json-1.0")
		_, _ = fmt.Fprintf(w, `{"Item":{"Key":{"S":"item"},"Content":{"S":%q}}}`, serializedObject)
	}))
	defer server.Close()

	store := NewObjectStoreDynamo()
	if err := store.Configure(dynamoConfig()); err != nil {
		t.Fatal(err)
	}
	awsSession, err := session.NewSession(&aws.Config{
		Endpoint:    aws.String(server.URL),
		Region:      aws.String("us-east-1"),
		Credentials: credentials.NewStaticCredentials("test", "test", ""),
	})
	if err != nil {
		t.Fatal(err)
	}
	store.awsDynamoDB = dynamodb.New(awsSession)

	object, err := store.GetObject("item")
	if err != nil {
		t.Fatal(err)
	}
	if content := object.GetContent(); content == nil || *content != "fetched" {
		t.Fatalf("fetched content = %v, want fetched", content)
	}
	if _, err := store.GetObject("item"); err != nil {
		t.Fatal(err)
	}
	if requests != 1 {
		t.Fatalf("DynamoDB request count = %d, want one cached read", requests)
	}
}
