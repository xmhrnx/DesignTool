package css

import (
	"strings"

	"designtool/internal/codegen/common/naming"
)

// Rule writes "selector { prop: value; ... }" with one declaration per
// line.
func Rule(selector string, decls []Decl) string {
	var b strings.Builder
	b.WriteString(selector + " {\n")
	for _, d := range decls {
		b.WriteString("  " + d.Prop + ": " + d.Value + ";\n")
	}
	b.WriteString("}\n")
	return b.String()
}

// ReactKey turns a CSS property into its React style key:
// "-webkit-background-clip" -> "WebkitBackgroundClip".
func ReactKey(prop string) string {
	vendor := strings.HasPrefix(prop, "-")
	parts := strings.Split(strings.TrimPrefix(prop, "-"), "-")
	for i := range parts {
		if (i > 0 || vendor) && parts[i] != "" {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

// ModeAttr is the data-mode attribute value for a layer's variable
// modes: kebab-case names separated by spaces, "" for none.
func ModeAttr(modes []string) string {
	out := make([]string, len(modes))
	for i, m := range modes {
		out[i] = naming.KebabCase(m)
	}
	return strings.Join(out, " ")
}
