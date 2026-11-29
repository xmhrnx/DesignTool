package svg

import (
	"designtool/internal/codegen/common/format"
	"designtool/internal/geom"
)

// transformAttr writes m as an SVG transform, "" for identity.
func transformAttr(m geom.Affine) string {
	if m == geom.Identity {
		return ""
	}
	if m.A == 1 && m.B == 0 && m.C == 0 && m.D == 1 {
		return "translate(" + format.Num(m.E) + " " + format.Num(m.F) + ")"
	}
	return "matrix(" + format.Num(m.A) + " " + format.Num(m.B) + " " + format.Num(m.C) + " " +
		format.Num(m.D) + " " + format.Num(m.E) + " " + format.Num(m.F) + ")"
}
