package http

import "testing"

func TestHttpRequestMethodConversionsAndIdempotence(t *testing.T) {
	tests := []struct {
		name       string
		method     HttpRequestMethod
		idempotent bool
	}{
		{name: "GET", method: METHOD_GET, idempotent: true},
		{name: "POST", method: METHOD_POST},
		{name: "DELETE", method: METHOD_DELETE, idempotent: true},
		{name: "PATCH", method: METHOD_PATCH},
		{name: "PUT", method: METHOD_PUT, idempotent: true},
		{name: "HEAD", method: METHOD_HEAD, idempotent: true},
		{name: "OPTIONS", method: METHOD_OPTIONS, idempotent: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if actual := HttpRequestMethodFromString(test.name); actual != test.method {
				t.Fatalf("HttpRequestMethodFromString(%q) = %v, want %v", test.name, actual, test.method)
			}
			if actual := test.method.ToString(); actual != test.name {
				t.Fatalf("ToString() = %q, want %q", actual, test.name)
			}
			if actual := test.method.IsIdempotent(); actual != test.idempotent {
				t.Fatalf("IsIdempotent() = %t, want %t", actual, test.idempotent)
			}
		})
	}

	if HttpRequestMethodFromString("gEt") != METHOD_GET {
		t.Fatal("method parsing should be case-insensitive")
	}
	if HttpRequestMethodFromString("CONNECT") != METHOD_UNKNOWN {
		t.Fatal("unknown method should map to METHOD_UNKNOWN")
	}
	if actual := METHOD_UNKNOWN.ToString(); actual != "UNKNOWN REQUEST METHOD" {
		t.Fatalf("unknown method string = %q", actual)
	}
	if !HttpRequestMethod(999).IsIdempotent() {
		t.Fatal("unknown method should preserve the current non-POST/PATCH idempotence behavior")
	}
}

func TestHttpStatusConversionsForAllSupportedCodes(t *testing.T) {
	tests := []struct {
		code   int
		status HttpStatus
		name   string
	}{
		{100, STATUS_CONTINUE, "CONTINUE"},
		{101, STATUS_SWITCHING_PROTOCOLS, "SWITCHING PROTOCOLS"},
		{200, STATUS_OK, "OK"},
		{201, STATUS_CREATED, "CREATED"},
		{202, STATUS_ACCEPTED, "ACCEPTED"},
		{203, STATUS_NON_AUTHORITATIVE_INFORMATION, "NON-AUTHORITATIVE INFORMATION"},
		{204, STATUS_NO_CONTENT, "NO CONTENT"},
		{205, STATUS_RESET_CONTENT, "RESET CONTENT"},
		{206, STATUS_PARTIAL_CONTENT, "PARTIAL CONTENT"},
		{300, STATUS_MULTIPLE_CHOICES, "MULTIPLE CHOICES"},
		{301, STATUS_MOVED_PERMANENTLY, "MOVED PERMANENTLY"},
		{302, STATUS_FOUND, "FOUND"},
		{303, STATUS_SEE_OTHER, "SEE OTHER"},
		{304, STATUS_NOT_MODIFIED, "NOT MODIFIED"},
		{305, STATUS_USE_PROXY, "USE PROXY"},
		{307, STATUS_TEMPORARY_REDIRECT, "TEMPORARY REDIRECT"},
		{400, STATUS_BAD_REQUEST, "BAD REQUEST"},
		{401, STATUS_UNAUTHORIZED, "UNAUTHORIZED"},
		{403, STATUS_FORBIDDEN, "FORBIDDEN"},
		{404, STATUS_NOT_FOUND, "NOT FOUND"},
		{405, STATUS_METHOD_NOT_ALLOWED, "METHOD NOT ALLOWED"},
		{406, STATUS_NOT_ACCEPTABLE, "NOT ACCEPTABLE"},
		{407, STATUS_PROXY_AUTHENTICATION_REQUIRED, "PROXY AUTHENTICATION REQUIRED"},
		{408, STATUS_REQUEST_TIMEOUT, "REQUEST TIMEOUT"},
		{409, STATUS_CONFLICT, "CONFLICT"},
		{410, STATUS_GONE, "GONE"},
		{411, STATUS_LENGTH_REQUIRED, "LENGTH REQUIRED"},
		{412, STATUS_PRECONDITION_FAILED, "PRECONDITION FAILED"},
		{413, STATUS_REQUEST_ENTITY_TOO_LARGE, "REQUEST ENTITY TOO LARGE"},
		{414, STATUS_REQUEST_URI_TOO_LONG, "REQUEST URI TOO LONG"},
		{415, STATUS_UNSUPPORTED_MEDIA_TYPE, "UNSUPPORTED MEDIA TYPE"},
		{416, STATUS_REQUESTED_RANGE_NOT_SATISFIABLE, "REQUESTED RANGE NOT SATISFIABLE"},
		{417, STATUS_EXPECTATION_FAILED, "EXPECTATION FAILED"},
		{500, STATUS_INTERNAL_SERVER_ERROR, "INTERNAL SERVER ERROR"},
		{501, STATUS_NOT_IMPLEMENTED, "NOT IMPLEMENTED"},
		{502, STATUS_BAD_GATEWAY, "BAD GATEWAY"},
		{503, STATUS_SERVICE_UNAVAILABLE, "SERVICE UNAVAILABLE"},
		{504, STATUS_GATEWAY_TIMEOUT, "GATEWAY TIMEOUT"},
		{505, STATUS_HTTP_VERSION_NOT_SUPPORTED, "HTTP VERSION NOT SUPPORTED"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if actual := HttpStatusFromCode(test.code); actual != test.status {
				t.Fatalf("HttpStatusFromCode(%d) = %v, want %v", test.code, actual, test.status)
			}
			if actual := test.status.GetHttpStatusCode(); actual != test.code {
				t.Fatalf("GetHttpStatusCode() = %d, want %d", actual, test.code)
			}
			if actual := test.status.ToString(); actual != test.name {
				t.Fatalf("ToString() = %q, want %q", actual, test.name)
			}
		})
	}
	if HttpStatusFromCode(999) != STATUS_UNKNOWN {
		t.Fatal("unknown code should map to STATUS_UNKNOWN")
	}
}
