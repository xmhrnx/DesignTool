package shapesvg

import (
	"strings"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/codegen/common/naming"
	"designtool/internal/codegen/common/svgdom"
	"designtool/internal/model"
)

// stroke adds the stroke of sh to out. Inside strokes are drawn twice as
// wide and clipped to the shape; outside strokes twice as wide under the
// fills; open paths always center.
func stroke(sh Shape, b *common.Border, out []*svgdom.Node, defs *svgdom.Node, ids *naming.Namer) []*svgdom.Node {
	color := b.Color.CSS()
	if b.Gradient != nil {
		color = paintRef(*b.Gradient, sh.W, sh.H, defs, ids)
	}
	align := b.Align
	if sh.Open {
		align = model.StrokeCenter
	}
	width := b.Width
	if align != model.StrokeCenter {
		width *= 2
	}
	p := svgdom.El("path", "d", sh.D, "fill", "none", "stroke", color, "stroke-width", format.Num(width))
	addStrokeStyle(p, b)
	switch align {
	case model.StrokeInside:
		id := ids.Unique("clip")
		defs.Add(svgdom.El("clipPath", "id", id).Add(svgdom.El("path", "d", sh.D)))
		p.Set("clip-path", "url(#"+id+")")
	case model.StrokeOutside:
		return append([]*svgdom.Node{p}, out...)
	}
	return append(out, p)
}

// addStrokeStyle writes dashes, caps and joins.
func addStrokeStyle(p *svgdom.Node, b *common.Border) {
	if len(b.Dashes) > 0 {
		parts := make([]string, len(b.Dashes))
		for i, d := range b.Dashes {
			parts[i] = format.Num(d)
		}
		p.Set("stroke-dasharray", strings.Join(parts, " "))
	}
	switch b.Cap {
	case model.CapRound:
		p.Set("stroke-linecap", "round")
	case model.CapSquare:
		p.Set("stroke-linecap", "square")
	}
	switch b.Join {
	case model.JoinRound:
		p.Set("stroke-linejoin", "round")
	case model.JoinBevel:
		p.Set("stroke-linejoin", "bevel")
	}
}
