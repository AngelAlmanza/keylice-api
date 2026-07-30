package request

import "testing"

func TestDecodeStrictJSON(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}
	tests := []struct {
		name    string
		body    string
		want    string
		wantErr bool
	}{
		{name: "valid", body: `{"name":"Keylice"}`, want: "Keylice"},
		{name: "unknown field", body: `{"name":"Keylice","key":"client-key"}`, wantErr: true},
		{name: "malformed", body: `{"name":`, wantErr: true},
		{name: "multiple values", body: `{"name":"one"} {"name":"two"}`, wantErr: true},
		{name: "empty", body: ``, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var result payload
			err := DecodeStrictJSON(test.body, &result)
			if (err != nil) != test.wantErr {
				t.Fatalf("DecodeStrictJSON() error = %v, wantErr %v", err, test.wantErr)
			}
			if !test.wantErr && result.Name != test.want {
				t.Fatalf("decoded name = %q, want %q", result.Name, test.want)
			}
		})
	}
}
