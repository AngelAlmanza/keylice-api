package response

import (
	"net/http"
	"testing"
)

func TestJSONResponseIncludesCORSHeaders(t *testing.T) {
	resp, err := JSONResponse(http.StatusOK, Envelope{Data: "ok"})
	if err != nil {
		t.Fatalf("JSONResponse() error = %v", err)
	}

	assertCORSHeaders(t, resp.Headers)
}

func TestNoContentIncludesCORSHeaders(t *testing.T) {
	resp := NoContent()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("NoContent() status = %d, want %d", resp.StatusCode, http.StatusNoContent)
	}

	assertCORSHeaders(t, resp.Headers)
}

func assertCORSHeaders(t *testing.T, headers map[string]string) {
	t.Helper()
	want := map[string]string{
		"Content-Type":                 "application/json",
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET,POST,PATCH,DELETE,OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type,Authorization",
	}

	for name, value := range want {
		if got := headers[name]; got != value {
			t.Errorf("header %q = %q, want %q", name, got, value)
		}
	}
}
