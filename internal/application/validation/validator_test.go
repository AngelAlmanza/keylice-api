package validation

import "testing"

func TestUpperSnakeCase(t *testing.T) {
	tests := map[string]string{
		"Name":           "NAME",
		"ProductID":      "PRODUCT_ID",
		"ValidationMode": "VALIDATION_MODE",
		"MaxActivations": "MAX_ACTIVATIONS",
		"HTTPRequestID":  "HTTP_REQUEST_ID",
	}
	for input, expected := range tests {
		if result := upperSnakeCase(input); result != expected {
			t.Fatalf("upperSnakeCase(%q) = %q, want %q", input, result, expected)
		}
	}
}
