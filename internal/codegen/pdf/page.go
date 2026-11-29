package pdf

import (
	"fmt"
	"math"

	"designtool/internal/codegen/pdf/content"
	"designtool/internal/codegen/pdf/writer"
	"designtool/internal/geom"
	"designtool/internal/model"
)

// minPageSize keeps pages of empty layers valid.
const minPageSize = 1

// page writes one page showing n at its world position, sized to its
// world bounds, and returns the page object.
func (e *exporter) page(n *model.Node, opts Options, parent writer.Ref) (writer.Ref, error) {
	s := opts.scale()
	area := n.WorldBounds()
	w, h := math.Max(area.W*s, minPageSize), math.Max(area.H*s, minPageSize)
	b := content.New()
	// Map document space (y down) onto the page (y up) at the scale.
	b.Concat(geom.Affine{A: s, D: -s, E: -area.X * s, F: (area.Y + area.H) * s})
	if bg := opts.Background; bg != nil && bg.A > 0 {
		b.Save()
		e.alpha(b, bg.A)
		b.FillRGB(bg.R, bg.G, bg.B)
		b.Rect(area)
		b.Fill(false)
		if err := b.Restore(); err != nil {
			return 0, err
		}
	}
	if p := n.Parent(); p != nil {
		b.Concat(p.WorldTransform())
	}
	if err := e.drawNode(b, n); err != nil {
		return 0, err
	}
	if d := b.Depth(); d != 0 {
		return 0, fmt.Errorf("pdf: page for %s left %d graphics states open", n.ID, d)
	}
	cs, err := writer.NewFlateStream(nil, b.Bytes())
	if err != nil {
		return 0, err
	}
	return e.w.Add(writer.Dict{
		"Type":      writer.Name("Page"),
		"Parent":    parent,
		"MediaBox":  writer.Reals(0, 0, w, h),
		"Resources": e.res.ref,
		"Contents":  e.w.AddStream(cs),
		"Group": writer.Dict{
			"Type": writer.Name("Group"),
			"S":    writer.Name("Transparency"),
			"CS":   writer.Name("DeviceRGB"),
		},
	}), nil
}

// pageNodes returns the nodes that get a page: the visible ones.
func pageNodes(nodes []*model.Node) []*model.Node {
	out := make([]*model.Node, 0, len(nodes))
	for _, n := range nodes {
		if n != nil && !n.Hidden {
			out = append(out, n)
		}
	}
	return out
}
