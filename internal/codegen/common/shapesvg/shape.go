package shapesvg

import (
	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/naming"
	"designtool/internal/codegen/common/svgdom"
)

// Shape is a path to draw with a style's paints, in the layer's own
// coordinates.
type Shape struct {
	// D is the SVG path data.
	D string
	// W and H are the layer size, for gradients and image patterns.
	W, H float64
	// EvenOdd selects the even-odd fill rule.
	EvenOdd bool
	// Open marks a path with no fill area (a line).
	Open bool
}

// Draw returns the elements painting sh with st's backgrounds and
// border: a <defs> first when paints need one, then the fill paths
// bottom-most first, then the stroke. ids names defs uniquely.
func Draw(sh Shape, st common.Style, ids *naming.Namer) []*svgdom.Node {
	defs := svgdom.El("defs")
	var out []*svgdom.Node
	if !sh.Open {
		for i := len(st.Backgrounds) - 1; i >= 0; i-- {
			fill := paintRef(st.Backgrounds[i], sh.W, sh.H, defs, ids)
			p := svgdom.El("path", "d", sh.D, "fill", fill)
			if sh.EvenOdd {
				p.Set("fill-rule", "evenodd")
			}
			out = append(out, p)
		}
	}
	if st.Border != nil {
		out = stroke(sh, st.Border, out, defs, ids)
	}
	if len(defs.Children) > 0 {
		out = append([]*svgdom.Node{defs}, out...)
	}
	return out
}
