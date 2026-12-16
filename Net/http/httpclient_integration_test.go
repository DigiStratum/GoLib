package http

import (
	"errors"
	"io"
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	cfg "github.com/DigiStratum/GoLib/Config"
)

func TestHttpClientSendsRequestBodyAndConvertsResponse(t *testing.T) {
	requestBody := `{"query":"status"}`
	responseBody := `{"result":"ok"}`
	receivedRequest := make(chan struct {
		body    string
		headers []string
	}, 1)
	server := httptest.NewServer(stdhttp.HandlerFunc(func(writer stdhttp.ResponseWriter, request *stdhttp.Request) {
		body, _ := io.ReadAll(request.Body)
		receivedRequest <- struct {
			body    string
			headers []string
		}{body: string(body), headers: request.Header.Values("X-Request")}
		writer.Header().Add("X-Response", "accepted")
		writer.Header().Add("X-Response", "processed")
		writer.WriteHeader(201)
		_, _ = io.WriteString(writer, responseBody)
	}))
	defer server.Close()

	client := NewHttpClient()
	if err := client.Start(); err != nil {
		t.Fatal(err)
	}
	request := NewHttpRequestBuilder(METHOD_POST, server.URL).
		SetBody(&requestBody).
		SetHeaders(NewHttpHeadersBuilder().
			Set("Content-Type", "application/json").
			Set("X-Request", "one", "two").
			GetHttpHeaders()).
		GetHttpRequest()

	response, err := client.GetRequestResponse(request)
	if err != nil {
		t.Fatal(err)
	}
	requestCapture := <-receivedRequest
	if requestCapture.body != requestBody {
		t.Fatalf("server received request body %q, want %q", requestCapture.body, requestBody)
	}
	if len(requestCapture.headers) != 2 || requestCapture.headers[0] != "one" || requestCapture.headers[1] != "two" {
		t.Fatalf("server received X-Request values %v", requestCapture.headers)
	}
	if response.GetStatus() != STATUS_CREATED {
		t.Fatalf("response status = %v, want %v", response.GetStatus(), STATUS_CREATED)
	}
	if body := response.GetBody(); body == nil || *body != responseBody {
		t.Fatalf("response body = %v, want %q", body, responseBody)
	}
	if values := response.GetHeaders().Get("X-Response"); values == nil || len(*values) != 2 ||
		(*values)[0] != "accepted" || (*values)[1] != "processed" {
		t.Fatalf("response header X-Response = %v", values)
	}
}

func TestHttpClientEncodesFormBodyData(t *testing.T) {
	server := httptest.NewServer(stdhttp.HandlerFunc(func(writer stdhttp.ResponseWriter, request *stdhttp.Request) {
		if err := request.ParseForm(); err != nil {
			t.Errorf("ParseForm() error = %v", err)
			return
		}
		if got := request.PostForm["tag"]; len(got) != 2 || got[0] != "one" || got[1] != "two" {
			t.Errorf("received form tags = %v, want [one two]", got)
		}
		if got := request.Header.Get("Content-Type"); got != "application/x-www-form-urlencoded" {
			t.Errorf("Content-Type = %q", got)
		}
	}))
	defer server.Close()

	client := NewHttpClient()
	if err := client.Start(); err != nil {
		t.Fatal(err)
	}
	body := NewHttpRequestBodyBuilder().Set("tag", "one", "two").GetHttpRequestBody()
	request := NewHttpRequestBuilder(METHOD_POST, server.URL).SetBodyData(body).GetHttpRequest()
	if _, err := client.GetRequestResponse(request); err != nil {
		t.Fatal(err)
	}
}

func TestHttpClientRejectsResponseBodyExceedingConfiguredLimit(t *testing.T) {
	server := httptest.NewServer(stdhttp.HandlerFunc(func(writer stdhttp.ResponseWriter, _ *stdhttp.Request) {
		_, _ = io.WriteString(writer, strings.Repeat("x", 1025))
	}))
	defer server.Close()

	client := NewHttpClient()
	config := cfg.NewConfig()
	config.Set("maxBodyLenKb", "1")
	if err := client.Configure(config); err != nil {
		t.Fatal(err)
	}
	if err := client.Start(); err != nil {
		t.Fatal(err)
	}

	request := NewHttpRequestBuilder(METHOD_GET, server.URL).GetHttpRequest()
	if response, err := client.GetRequestResponse(request); err == nil || response != nil {
		t.Fatalf("GetRequestResponse() = (%v, %v), want body-size error", response, err)
	}
}

func TestHttpClientEnforcesLimitForUnknownResponseLength(t *testing.T) {
	server := httptest.NewServer(stdhttp.HandlerFunc(func(writer stdhttp.ResponseWriter, _ *stdhttp.Request) {
		writer.WriteHeader(200)
		writer.(stdhttp.Flusher).Flush()
		_, _ = io.WriteString(writer, strings.Repeat("x", 1025))
	}))
	defer server.Close()

	client := NewHttpClient()
	config := cfg.NewConfig()
	config.Set("maxBodyLenKb", "1")
	if err := client.Configure(config); err != nil {
		t.Fatal(err)
	}
	if err := client.Start(); err != nil {
		t.Fatal(err)
	}

	request := NewHttpRequestBuilder(METHOD_GET, server.URL).GetHttpRequest()
	if response, err := client.GetRequestResponse(request); err == nil || response != nil {
		t.Fatalf("GetRequestResponse() = (%v, %v), want body-size error", response, err)
	}
}

func TestHttpClientStartReportsInvalidConfiguration(t *testing.T) {
	client := NewHttpClient()
	config := cfg.NewConfig()
	config.Set("requestTimeout", "invalid-duration")
	if err := client.Configure(config); err != nil {
		t.Fatal(err)
	}
	if err := client.Start(); err == nil {
		t.Fatal("Start() should report an invalid request timeout")
	}
}

func TestHttpClientReturnsTransportErrors(t *testing.T) {
	server := httptest.NewServer(stdhttp.HandlerFunc(func(stdhttp.ResponseWriter, *stdhttp.Request) {}))
	serverURL := server.URL
	server.Close()

	client := NewHttpClient()
	if err := client.Start(); err != nil {
		t.Fatal(err)
	}
	request := NewHttpRequestBuilder(METHOD_GET, serverURL).GetHttpRequest()
	if response, err := client.GetRequestResponse(request); err == nil || response != nil {
		t.Fatalf("GetRequestResponse() = (%v, %v), want a transport error", response, err)
	}
}

func TestHttpClientReturnsResponseReadErrors(t *testing.T) {
	expectedError := errors.New("read failed")
	client := &HttpClient{maxBodyLenKb: 1}
	response := &stdhttp.Response{
		StatusCode:    200,
		ContentLength: -1,
		Body:          failingReadCloser{err: expectedError},
	}
	if result, err := client.toHttpResponse(response); !errors.Is(err, expectedError) || result != nil {
		t.Fatalf("toHttpResponse() = (%v, %v), want the response read error", result, err)
	}
}

type failingReadCloser struct {
	err error
}

func (r failingReadCloser) Read([]byte) (int, error) {
	return 0, r.err
}

func (r failingReadCloser) Close() error {
	return nil
}
