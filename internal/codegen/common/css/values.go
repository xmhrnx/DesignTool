package css

import (
	"designtool/internal/codegen/common/format"
	"designtool/internal/model"
)

// varRef returns "var(--name)" for a bound variable, "" when unbound or
// unknown.
func (c Context) varRef(id string) string {
	if id == "" {
		return ""
	}
	if name, ok := c.VarNames[id]; ok {
		return "var(--" + name + ")"
	}
	return ""
}

// color writes a color, preferring its variable.
func (c Context) color(col model.Color, varID string) string {
	if v := c.varRef(varID); v != "" {
		return v
	}
	return col.CSS()
}

// length writes a px length, preferring its (unitless) variable.
func (c Context) length(f float64, varID string) string {
	if v := c.varRef(varID); v != "" {
		return "calc(" + v + " * 1px)"
	}
	return format.Px(f)
}

// number writes a unitless number, preferring its variable.
func (c Context) number(f float64, varID string) string {
	if v := c.varRef(varID); v != "" {
		return v
	}
	return format.Num(f)
}
