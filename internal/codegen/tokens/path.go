package tokens

import "strings"

// splitPath turns "color/bg/primary" into clean token name segments.
func splitPath(prefix, name string) []string {
	parts := []string{}
	if prefix != "" {
		parts = append(parts, segment(prefix))
	}
	for _, p := range strings.Split(name, "/") {
		parts = append(parts, segment(p))
	}
	return parts
}

// segment cleans one name: no braces, dots or leading "$", which the
// format reserves.
func segment(s string) string {
	s = strings.TrimSpace(strings.NewReplacer("{", "", "}", "", ".", "-").Replace(s))
	s = strings.TrimLeft(s, "$")
	if s == "" {
		return "_"
	}
	return s
}

// joinPath writes a path as in alias references.
func joinPath(path []string) string { return strings.Join(path, ".") }
