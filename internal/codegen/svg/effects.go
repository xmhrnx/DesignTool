package svg

import (
	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/codegen/common/svgdom"
)

// filterRegion lets shadows and blurs extend past the layer's box.
var filterRegion = []string{"x", "-50%", "y", "-50%", "width", "200%", "height", "200%"}

// shadowFilter adds a filter with the drop shadows to parent and returns
// its id, "" when there are none. Spread is not representable and inner
// shadows are skipped.
func (r *renderer) shadowFilter(parent *svgdom.Node, shadows []common.Shadow) string {
	var drops []*svgdom.Node
	for _, sh := range shadows {
		if sh.Inset {
			continue
		}
		rgb := sh.Color
		rgb.A = 1
		drops = append(drops, svgdom.El("feDropShadow", "dx", format.Num(sh.X), "dy", format.Num(sh.Y),
			"stdDeviation", format.Num(sh.Blur/2), "flood-color", rgb.Hex(), "flood-opacity", format.Num(sh.Color.A)))
	}
	if len(drops) == 0 {
		return ""
	}
	id := r.ids.Unique("shadow")
	f := svgdom.El("filter", append([]string{"id", id}, filterRegion...)...)
	parent.Add(svgdom.El("defs").Add(f.Add(drops...)))
	return id
}

// blurFilter adds a Gaussian blur filter to parent and returns its id.
func (r *renderer) blurFilter(parent *svgdom.Node, radius float64) string {
	id := r.ids.Unique("blur")
	f := svgdom.El("filter", append([]string{"id", id}, filterRegion...)...)
	f.Add(svgdom.El("feGaussianBlur", "stdDeviation", format.Num(radius/2)))
	parent.Add(svgdom.El("defs").Add(f))
	return id
}
