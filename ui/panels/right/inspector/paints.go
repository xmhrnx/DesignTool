package inspector

import (
	"designtool/internal/model"
)

// paintKind names a paint type in the type picker.
var (
	paintLabels = []string{"Solid", "Linear", "Radial", "Image"}
	paintValues = []string{string(model.PaintSolid), string(model.PaintLinear), string(model.PaintRadial), string(model.PaintImage)}
)

// paintColor is the color a paint row edits: the solid color or the
// first gradient stop.
func paintColor(p model.Paint) model.Color {
	if p.Type != model.PaintSolid && len(p.Stops) > 0 {
		return p.Stops[0].Color
	}
	return p.Color
}

// setPaintColor writes the edited color back.
func setPaintColor(p *model.Paint, c model.Color) {
	if p.Type != model.PaintSolid && len(p.Stops) > 0 {
		p.Stops[0].Color = c
		return
	}
	p.Color = c
}

// convertPaint changes a paint's type, keeping its color.
func convertPaint(p model.Paint, t model.PaintType) model.Paint {
	c := paintColor(p)
	switch t {
	case model.PaintSolid:
		return model.Paint{Type: model.PaintSolid, Color: c}
	case model.PaintLinear, model.PaintRadial:
		g := model.LinearGradient(180, c, c.WithAlpha(0))
		g.Type = t
		return g
	case model.PaintImage:
		return model.Paint{Type: model.PaintImage, ScaleMode: model.ScaleFill, ImageRef: p.ImageRef}
	}
	return p
}
