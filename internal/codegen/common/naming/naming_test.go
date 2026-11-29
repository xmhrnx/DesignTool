package naming

import "testing"

func TestCases(t *testing.T) {
	tests := []struct {
		in, pascal, camel, kebab string
	}{
		{"Card / Title", "CardTitle", "cardTitle", "card-title"},
		{"primaryButton", "PrimaryButton", "primaryButton", "primary-button"},
		{"2 columns", "N2Columns", "n2Columns", "x-2-columns"},
		{"", "Layer", "layer", "layer"},
		{"type", "Type", "type_", "type"},
		{"Café menü", "CafMen", "cafMen", "caf-men"},
	}
	for _, tt := range tests {
		if got := PascalCase(tt.in); got != tt.pascal {
			t.Errorf("PascalCase(%q) = %q, want %q", tt.in, got, tt.pascal)
		}
		if got := CamelCase(tt.in); got != tt.camel {
			t.Errorf("CamelCase(%q) = %q, want %q", tt.in, got, tt.camel)
		}
		if got := KebabCase(tt.in); got != tt.kebab {
			t.Errorf("KebabCase(%q) = %q, want %q", tt.in, got, tt.kebab)
		}
	}
}

func TestNamerUnique(t *testing.T) {
	n := NewNamer("-")
	n.Reserve("root")
	tests := []struct{ in, want string }{
		{"card", "card"}, {"card", "card-2"}, {"root", "root-2"}, {"card", "card-3"},
	}
	for _, tt := range tests {
		if got := n.Unique(tt.in); got != tt.want {
			t.Errorf("Unique(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
