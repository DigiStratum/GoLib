package objectstores3

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	cloud "github.com/DigiStratum/GoLib/Cloud/aws"
	cfg "github.com/DigiStratum/GoLib/Config"
	obj "github.com/DigiStratum/GoLib/Object"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
)

type testAWSHelper struct {
	cloud.AWSHelperIfc
	awsSession *session.Session
}

func (r testAWSHelper) GetSession() (*session.Session, error) {
	return r.awsSession, nil
}

func s3Config() *cfg.Config {
	config := cfg.NewConfig()
	config.Set("awsregion", "us-east-1")
	config.Set("s3bucket", "test-bucket")
	config.Set("s3folder", "objects")
	return config
}

func TestS3StoreRequiresConfiguration(t *testing.T) {
	store := NewObjectStoreS3()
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

func TestS3StoreUsesCacheAndReportsUnavailableService(t *testing.T) {
	store := NewObjectStoreS3()
	if err := store.Configure(s3Config()); err != nil {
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
	if exists, err := store.HasObject("item"); err != nil || !exists {
		t.Fatalf("cached HasObject = (%v, %v), want true", exists, err)
	}
	if err := store.PutObject("item", expected); err == nil || !strings.Contains(err.Error(), "Not Yet Implemented") {
		t.Fatalf("PutObject error = %v, want explicit unimplemented error", err)
	}

	store.awsHelper = nil
	if _, err := store.GetObject("uncached"); err == nil {
		t.Fatal("GetObject without an AWS helper should return an error rather than panic")
	}
	if _, err := store.HasObject("uncached"); err == nil {
		t.Fatal("HasObject without an AWS helper should return an error rather than panic")
	}
}

func TestS3StoreFetchesObjectsAndChecksMetadata(t *testing.T) {
	const serializedObject = "ser[j64:T2JqZWN0:ImZldGNoZWQi]"
	requests := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.Method + " " + r.URL.Path
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusOK)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/missing") {
			w.WriteHeader(http.StatusNotFound)
			_, _ = fmt.Fprint(w, `<Error><Code>NoSuchKey</Code><Message>missing</Message></Error>`)
			return
		}
		w.Header().Set("Content-Length", fmt.Sprint(len(serializedObject)))
		_, _ = fmt.Fprint(w, serializedObject)
	}))
	defer server.Close()

	awsSession, err := session.NewSession(&aws.Config{
		Endpoint:         aws.String(server.URL),
		Region:           aws.String("us-east-1"),
		Credentials:      credentials.NewStaticCredentials("test", "test", ""),
		S3ForcePathStyle: aws.Bool(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	store := NewObjectStoreS3()
	if err := store.Configure(s3Config()); err != nil {
		t.Fatal(err)
	}
	store.awsHelper = testAWSHelper{awsSession: awsSession}

	object, err := store.GetObject("item")
	if err != nil {
		t.Fatal(err)
	}
	if content := object.GetContent(); content == nil || *content != "fetched" {
		t.Fatalf("fetched content = %v, want fetched", content)
	}
	if exists, err := store.HasObject("missing"); err != nil || !exists {
		t.Fatalf("HeadObject result = (%v, %v), want exists", exists, err)
	}
	if _, err := store.GetObject("missing"); err == nil {
		t.Fatal("GetObject should surface a missing-key response")
	}

	expectedRequests := []string{
		"GET /test-bucket/objects/item",
		"HEAD /test-bucket/objects/missing",
		"GET /test-bucket/objects/missing",
	}
	for _, expected := range expectedRequests {
		select {
		case actual := <-requests:
			if actual != expected {
				t.Fatalf("request = %q, want %q", actual, expected)
			}
		default:
			t.Fatalf("missing expected request %q", expected)
		}
	}
}
