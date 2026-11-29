package react

import (
	"strings"

	"designtool/internal/codegen/common/css"
)

// styleObject writes declarations as a JS object literal body, e.g.
// `display: "flex", gap: "8px"`, followed by extra entries.
func styleObject(decls []css.Decl, extra ...string) (string, error) {
	parts := make([]string, 0, len(decls)+len(extra))
	for _, d := range decls {
		v, err := jsString(d.Value)
		if err != nil {
			return "", err
		}
		parts = append(parts, css.ReactKey(d.Prop)+": "+v)
	}
	parts = append(parts, extra...)
	return strings.Join(parts, ", "), nil
}
