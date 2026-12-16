package http

import "testing"

func TestHelperSingularizesPostDataAndSkipsEmptyValues(t *testing.T) {
	body := NewHttpRequestBodyBuilder().
		Set("name", "first", "second").
		Set("empty")

	values := NewHelper().SingularizePostData(body.GetHttpRequestBody())
	if len(values) != 1 || values["name"] != "first" {
		t.Fatalf("SingularizePostData() = %v, want only the first non-empty value", values)
	}
}

func TestHelperMimetypeUsesExtensionOrBinaryFallback(t *testing.T) {
	helper := NewHelper()
	if actual := helper.GetMimetype("/assets/site.html"); actual != "text/html; charset=utf-8" {
		t.Fatalf("HTML MIME type = %q", actual)
	}
	if actual := helper.GetMimetype("/download"); actual != "application/octet-stream" {
		t.Fatalf("extensionless MIME type = %q", actual)
	}
	if actual := helper.GetMimetype("/download.unknown-extension"); actual != "application/octet-stream" {
		t.Fatalf("unknown MIME type = %q", actual)
	}
}
