package shapesvg

import (
	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/codegen/common/naming"
	"designtool/internal/codegen/common/svgdom"
	"designtool/internal/model"
)

// paintRef returns the fill or stroke attribute value for b, adding a
// gradient or pattern to defs when needed.
func paintRef(b common.Background, w, h float64, defs *svgdom.Node, ids *naming.Namer) string {
	switch b.Kind {
	case common.BgLinear:
		id := ids.Unique("gradient")
		defs.Add(Linear(id, b, w, h))
		return "url(#" + id + ")"
	case common.BgRadial:
		id := ids.Unique("gradient")
		defs.Add(radial(id, b, w, h))
		return "url(#" + id + ")"
	case common.BgImage:
		id := ids.Unique("pattern")
		defs.Add(pattern(id, b, w, h))
		return "url(#" + id + ")"
	}
	return b.Color.CSS()
}

// Linear builds a userSpaceOnUse <linearGradient> matching the CSS
// gradient across a w×h box.
func Linear(id string, b common.Background, w, h float64) *svgdom.Node {
	p0, p1 := common.GradientLine(b.Angle, w, h)
	g := svgdom.El("linearGradient", "id", id, "gradientUnits", "userSpaceOnUse",
		"x1", format.Num(p0.X), "y1", format.Num(p0.Y), "x2", format.Num(p1.X), "y2", format.Num(p1.Y))
	return g.Add(stops(b.Stops)...)
}

func radial(id string, b common.Background, w, h float64) *svgdom.Node {
	g := svgdom.El("radialGradient", "id", id, "gradientUnits", "userSpaceOnUse",
		"cx", format.Num(w/2), "cy", format.Num(h/2), "r", format.Num(max(w, h)/2))
	return g.Add(stops(b.Stops)...)
}

func stops(list []model.ColorStop) []*svgdom.Node {
	out := make([]*svgdom.Node, len(list))
	for i, st := range list {
		r, g, b, _ := st.Color.Bytes()
		c := model.Color{R: float64(r) / 255, G: float64(g) / 255, B: float64(b) / 255, A: 1}
		out[i] = svgdom.El("stop", "offset", format.Num(st.Position), "stop-color", c.Hex())
		if st.Color.A < 1 {
			out[i].Set("stop-opacity", format.Num(st.Color.A))
		}
	}
	return out
}

func pattern(id string, b common.Background, w, h float64) *svgdom.Node {
	aspect := "xMidYMid slice"
	switch b.ScaleMode {
	case model.ScaleFit:
		aspect = "xMidYMid meet"
	case model.ScaleStretch:
		aspect = "none"
	}
	return svgdom.El("pattern", "id", id, "patternUnits", "userSpaceOnUse",
		"width", format.Num(w), "height", format.Num(h)).Add(
		svgdom.El("image", "href", b.ImageURI, "width", format.Num(w), "height", format.Num(h),
			"preserveAspectRatio", aspect))
}
