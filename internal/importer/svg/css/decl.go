// Package css parses the small subset of CSS found in SVG files:
// declaration lists (style="...") and style sheets with element, class,
// id and universal selectors.
package css

import "strings"

// Decl is one "name: value" declaration.
type Decl struct {
	Name      string
	Value     string
	Important bool
}

// ParseDeclarations reads "fill: red; stroke: blue !important". Names
// are lowercased; malformed entries are skipped.
func ParseDeclarations(s string) []Decl {
	var out []Decl
	for _, part := range strings.Split(stripComments(s), ";") {
		name, value, found := strings.Cut(part, ":")
		if !found {
			continue
		}
		name = strings.ToLower(strings.TrimSpace(name))
		value = strings.TrimSpace(value)
		if name == "" || value == "" {
			continue
		}
		d := Decl{Name: name, Value: value}
		if i := strings.Index(strings.ToLower(value), "!important"); i >= 0 {
			d.Value, d.Important = strings.TrimSpace(value[:i]), true
		}
		out = append(out, d)
	}
	return out
}

// stripComments removes /* ... */ comments.
func stripComments(s string) string {
	for {
		i := strings.Index(s, "/*")
		if i < 0 {
			return s
		}
		j := strings.Index(s[i+2:], "*/")
		if j < 0 {
			return s[:i]
		}
		s = s[:i] + " " + s[i+2+j+2:]
	}
}
