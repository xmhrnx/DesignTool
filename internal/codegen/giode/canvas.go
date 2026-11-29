package giode

import (
	"strings"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/geom"
)

// canvas writes a shape as giode.Canvas drawing its path, filled with
// the top-most fill's main color and stroked centered on the outline.
func canvas(el *common.Element, layout []field) (string, error) {
	path, err := common.ShapePath(el.Node)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("giode.Canvas(" + stylesLit(append(layout, opacityFields(el.Style)...)) + ", func(p *giode.Painter) {\n")
	b.WriteString("path := p.Path()\n")
	for _, seg := range path {
		b.WriteString(segment(seg))
	}
	s := el.Style
	if len(s.Backgrounds) > 0 && !common.IsOpenPath(el.Node) {
		b.WriteString("path.Fill(" + color(s.Backgrounds[0].MainColor()) + ")\n")
	}
	if s.Border != nil {
		b.WriteString("path.Stroke(" + format.Num(s.Border.Width) + ", " + color(s.Border.Color) + ")\n")
	}
	b.WriteString("})")
	return b.String(), nil
}

// segment writes one path command.
func segment(s geom.Segment) string {
	pt := func(v geom.Vec) string { return format.Num(v.X) + ", " + format.Num(v.Y) }
	switch s.Kind {
	case geom.SegMove:
		return "path.MoveTo(" + pt(s.Pts[0]) + ")\n"
	case geom.SegLine:
		return "path.LineTo(" + pt(s.Pts[0]) + ")\n"
	case geom.SegQuad:
		return "path.QuadTo(" + pt(s.Pts[0]) + ", " + pt(s.Pts[1]) + ")\n"
	case geom.SegCubic:
		return "path.CubeTo(" + pt(s.Pts[0]) + ", " + pt(s.Pts[1]) + ", " + pt(s.Pts[2]) + ")\n"
	}
	return "path.Close()\n"
}
