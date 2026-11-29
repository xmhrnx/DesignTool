package giode

import "strings"

// field is one field of a giode.Styles literal.
type field struct {
	name, value string
}

// stylesLit writes a giode.Styles composite literal, one field per line
// when there are several.
func stylesLit(fields []field) string {
	if len(fields) == 0 {
		return "giode.Styles{}"
	}
	if len(fields) <= 2 {
		parts := make([]string, len(fields))
		for i, f := range fields {
			parts[i] = f.name + ": " + f.value
		}
		return "giode.Styles{" + strings.Join(parts, ", ") + "}"
	}
	var b strings.Builder
	b.WriteString("giode.Styles{\n")
	for _, f := range fields {
		b.WriteString(f.name + ": " + f.value + ",\n")
	}
	b.WriteString("}")
	return b.String()
}
