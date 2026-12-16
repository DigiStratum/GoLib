package http

import "testing"

func TestHttpRequestBodyGetAndSize(t *testing.T) {
	empty := NewHttpRequestBodyBuilder().GetHttpRequestBody()
	if !empty.IsEmpty() || empty.Size() != 0 || empty.Get("missing") != nil {
		t.Fatal("empty request body returned unexpected data")
	}

	body := NewHttpRequestBodyBuilder().
		Set("a", "1", "22").
		Set("empty").
		GetHttpRequestBody()
	if body.IsEmpty() || !body.Has("a") || body.Get("empty") == nil {
		t.Fatal("request body did not preserve its keys")
	}
	if size := body.Size(); size != 9 {
		t.Fatalf("request body size = %d, want 9", size)
	}
}
