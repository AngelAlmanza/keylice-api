package routing

import "testing"

func TestDirectID(t *testing.T) {
	tests := []struct {
		path string
		id   string
		ok   bool
	}{
		{path: "/licenses/license-1", id: "license-1", ok: true},
		{path: "/licenses/", ok: false},
		{path: "/licenses/license-1/activations", ok: false},
		{path: "/products/license-1", ok: false},
	}
	for _, test := range tests {
		id, ok := DirectID(test.path, "/licenses/")
		if id != test.id || ok != test.ok {
			t.Fatalf("DirectID(%q) = %q/%v, want %q/%v", test.path, id, ok, test.id, test.ok)
		}
	}
}

func TestNestedID(t *testing.T) {
	tests := []struct {
		path string
		id   string
		ok   bool
	}{
		{path: "/products/product-1/licenses", id: "product-1", ok: true},
		{path: "/products//licenses", ok: false},
		{path: "/products/product-1/other/licenses", ok: false},
		{path: "/licenses/product-1/licenses", ok: false},
	}
	for _, test := range tests {
		id, ok := NestedID(test.path, "/products/", "/licenses")
		if id != test.id || ok != test.ok {
			t.Fatalf("NestedID(%q) = %q/%v, want %q/%v", test.path, id, ok, test.id, test.ok)
		}
	}
}
