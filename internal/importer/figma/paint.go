package figma

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// imagePlaceholder stands in for image paints, whose pixels are not part
// of the API response.
var imagePlaceholder = model.MustColor("#d9d9d9")

// paints converts fills or strokes. n must already be sized, for
// gradient angles.
func (c *converter) paints(n *model.Node, in []wire.Paint) []model.Paint {
	var out []model.Paint
	for _, p := range in {
		mp, ok := c.paint(n, p)
		if !ok {
			continue
		}
		if !isVisible(p.Visible) {
			mp.Hidden = true
		}
		if p.Opacity != nil {
			switch op := *p.Opacity; {
			case op <= 0:
				mp.Hidden = true
			case op < 1:
				mp.Opacity = op
			}
		}
		out = append(out, mp)
	}
	return out
}

// paint converts one paint; ok is false for unknown types.
func (c *converter) paint(n *model.Node, p wire.Paint) (model.Paint, bool) {
	switch p.Type {
	case "SOLID":
		col := model.Black
		if p.Color != nil {
			col = *p.Color
		}
		return model.Solid(col), true
	case "GRADIENT_LINEAR":
		return model.Paint{Type: model.PaintLinear, Stops: stops(p), Angle: handleAngle(p.GradientHandlePositions, n.W, n.H)}, true
	case "GRADIENT_RADIAL":
		return model.Paint{Type: model.PaintRadial, Stops: stops(p)}, true
	case "GRADIENT_ANGULAR", "GRADIENT_DIAMOND":
		c.count("%d angular/diamond gradients were imported as radial gradients")
		return model.Paint{Type: model.PaintRadial, Stops: stops(p)}, true
	case "IMAGE", "VIDEO", "EMOJI":
		c.count("%d image paints are not included in the API response and were replaced by gray placeholders")
		if p.ImageRef != "" {
			n.Data["figmaImageRef"] = p.ImageRef
		}
		return model.Solid(imagePlaceholder), true
	default:
		c.warnf("paints of type %s were skipped", p.Type)
		return model.Paint{}, false
	}
}

// isVisible reads an optional visible flag, true when absent.
func isVisible(v *bool) bool { return v == nil || *v }

// stops copies gradient stops.
func stops(p wire.Paint) []model.ColorStop {
	out := make([]model.ColorStop, 0, len(p.GradientStops))
	for _, s := range p.GradientStops {
		out = append(out, model.ColorStop{Position: s.Position, Color: s.Color})
	}
	return out
}

// handleAngle turns the first two gradient handles (in 0-1 box
// coordinates) into a CSS angle on a w×h box: 0 up, 90 right, 180 down.
func handleAngle(h []wire.Vector, w, hgt float64) float64 {
	if len(h) < 2 {
		return 180
	}
	d := geom.Vec{X: (h[1].X - h[0].X) * w, Y: (h[1].Y - h[0].Y) * hgt}
	if d.X == 0 && d.Y == 0 {
		return 180
	}
	a := math.Atan2(d.X, -d.Y) * 180 / math.Pi
	if a < 0 {
		a += 360
	}
	return math.Round(a*1000) / 1000
}
