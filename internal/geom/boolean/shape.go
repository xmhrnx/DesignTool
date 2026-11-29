package boolean

import "designtool/internal/geom"

// Shape is one operand: a path filled with a fill rule. Open subpaths are
// closed implicitly, as when filling.
type Shape struct {
	Path geom.Path
	Rule FillRule
}
