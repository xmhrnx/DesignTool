package svg

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/importer/svg/transform"
	"designtool/internal/importer/svg/units"
	"designtool/internal/importer/svg/xmltree"
	"designtool/internal/model"
)

// maxHrefChain bounds gradient href chains so cycles terminate.
const maxHrefChain = 8

// gradientPaint builds a paint from the <linearGradient> or
// <radialGradient> with the given id. box and ctm place a bounding-box
// gradient on the shape.
func (c *converter) gradientPaint(id string, box geom.Rect, ctm geom.Affine) (model.Paint, bool) {
	el := c.byID[id]
	if el == nil || (el.Name != "linearGradient" && el.Name != "radialGradient") {
		return model.Paint{}, false
	}
	chain := c.hrefChain(el)
	stops := c.stops(chain)
	if len(stops) == 0 {
		return model.Paint{}, false
	}
	if el.Name == "radialGradient" {
		return model.Paint{Type: model.PaintRadial, Stops: stops}, true
	}
	attr := func(name, def string) string {
		for _, e := range chain {
			if e.Has(name) {
				return e.Attr(name)
			}
		}
		return def
	}
	userSpace := attr("gradientUnits", "objectBoundingBox") == "userSpaceOnUse"
	coord := func(name, def string, ref float64) float64 {
		v := attr(name, def)
		if userSpace {
			return units.LengthOr(v, ref, 0)
		}
		return units.Fraction(v, 0)
	}
	d := geom.Vec{
		X: coord("x2", "100%", c.viewW) - coord("x1", "0%", c.viewW),
		Y: coord("y2", "0%", c.viewH) - coord("y1", "0%", c.viewH),
	}
	if t := attr("gradientTransform", ""); t != "" {
		gt, err := transform.Parse(t)
		if err != nil {
			c.warnf("gradient %q: %v", id, err)
		}
		d = transform.Linear(gt, d)
	}
	if !userSpace {
		d = geom.Vec{X: d.X * box.W, Y: d.Y * box.H}
	}
	d = transform.Linear(ctm, d)
	return model.Paint{Type: model.PaintLinear, Stops: stops, Angle: cssAngle(d)}, true
}

// cssAngle converts a direction to a CSS gradient angle: 0 points up,
// 90 right, 180 down.
func cssAngle(d geom.Vec) float64 {
	if d.X == 0 && d.Y == 0 {
		return 90
	}
	a := math.Atan2(d.X, -d.Y) * 180 / math.Pi
	if a < 0 {
		a += 360
	}
	return math.Round(a*1000) / 1000
}

// hrefChain returns el followed by the gradients it inherits from.
func (c *converter) hrefChain(el *xmltree.Element) []*xmltree.Element {
	chain := []*xmltree.Element{el}
	for len(chain) < maxHrefChain {
		ref := c.byID[trimHash(chain[len(chain)-1].Attr("href"))]
		if ref == nil || (ref.Name != "linearGradient" && ref.Name != "radialGradient") {
			break
		}
		chain = append(chain, ref)
	}
	return chain
}

// stops reads the <stop>s of the first gradient in chain that has any.
func (c *converter) stops(chain []*xmltree.Element) []model.ColorStop {
	for _, g := range chain {
		var out []model.ColorStop
		last := 0.0
		for _, s := range g.Elements() {
			if s.Name != "stop" {
				continue
			}
			st := c.computeStyle(s, nil)
			col, err := model.ParseColor(st.get("stop-color", "black"))
			if err != nil {
				c.warnf("stop color %q: %v; using black", st.get("stop-color", ""), err)
				col = model.Black
			}
			col.A *= st.opacity("stop-opacity")
			pos := min(1, max(last, units.Fraction(s.Attr("offset"), 0)))
			last = pos
			out = append(out, model.ColorStop{Position: pos, Color: col})
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
}

// trimHash turns "#id" into "id"; other references give "".
func trimHash(href string) string {
	if len(href) > 1 && href[0] == '#' {
		return href[1:]
	}
	return ""
}
