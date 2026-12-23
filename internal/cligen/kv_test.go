package cligen

import (
	"maps"
	"testing"
)

func TestSetStringMap(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
		want map[string]string
	}{
		{"one pair", "FifoQueue=true", map[string]string{"FifoQueue": "true"}},
		{"several pairs", "A=1, B=x=y,C=", map[string]string{"A": "1", "B": "x=y", "C": ""}},
		{"JSON", ` {"A":"1","B":"{\"c\":[1,2]}"}`, map[string]string{"A": "1", "B": `{"c":[1,2]}`}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got map[string]string
			if err := SetStringMap(&got, tt.raw); err != nil {
				t.Fatalf("SetStringMap(%q): %v", tt.raw, err)
			}

			if !maps.Equal(got, tt.want) {
				t.Errorf("SetStringMap(%q) = %v, want %v", tt.raw, got, tt.want)
			}
		})
	}
}

func TestSetStringMap_Invalid(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"{bad", "A", "=1", "A=1,", "A=1,A=2", `Policy={"a":["b"]}`, `A="x,y"`} {
		var got map[string]string
		if err := SetStringMap(&got, raw); err == nil {
			t.Errorf("SetStringMap(%q) = %v, want an error", raw, got)
		}
	}
}
