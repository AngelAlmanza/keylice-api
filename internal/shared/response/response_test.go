package response

import (
	"encoding/json"
	"net/http"
	"testing"

	domainerror "keylice-api/internal/domain/error"
	"keylice-api/internal/shared/logger"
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

func TestHandleDomainErrorMapsActivationLimitToConflict(t *testing.T) {
	logger.Init()
	resp, err := HandleDomainError(&domainerror.BusinessError{
		Entity:  "ACTIVATION",
		Reason:  "MAX_REACHED",
		Message: "maximum number of activations reached for this license",
	})
	if err != nil {
		t.Fatalf("HandleDomainError() error = %v", err)
	}
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusConflict)
	}

	var body Envelope
	if err := json.Unmarshal([]byte(resp.Body), &body); err != nil {
		t.Fatalf("invalid response body: %v", err)
	}
	if body.Code != "ACTIVATION_MAX_REACHED" {
		t.Errorf("code = %q, want %q", body.Code, "ACTIVATION_MAX_REACHED")
	}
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
