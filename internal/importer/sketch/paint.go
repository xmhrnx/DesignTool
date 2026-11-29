package sketch

import (
	"fmt"

	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// patternModes maps pattern fill modes to image scale modes.
var patternModes = map[int]model.ScaleMode{
	wire.PatternTile: model.ScaleTile, wire.PatternFill: model.ScaleFill,
	wire.PatternStretch: model.ScaleStretch, wire.PatternFit: model.ScaleFit,
}

// imagePlaceholder stands in for images that could not be read.
var imagePlaceholder = model.MustColor("#d9d9d9")

// paints converts fills (or the paint part of borders) on a w×h box.
// Disabled fills are kept hidden.
func (c *converter) paints(in []wire.Fill, w, h float64) []model.Paint {
	var out []model.Paint
	for _, f := range in {
		p, ok := c.paint(f, w, h)
		if !ok {
			continue
		}
		p.Hidden = !f.IsEnabled
		switch op := opacityOf(f.ContextSettings); {
		case op <= 0:
			p.Hidden = true
		case op < 1:
			p.Opacity = op
		}
		out = append(out, p)
	}
	return out
}

// paint converts one fill; ok is false for fills that are skipped.
func (c *converter) paint(f wire.Fill, w, h float64) (model.Paint, bool) {
	switch f.FillType {
	case wire.FillColor:
		return model.Solid(toColor(f.Color)), true
	case wire.FillGradient:
		if f.Gradient == nil {
			c.count("%d gradient fills had no gradient and were skipped")
			return model.Paint{}, false
		}
		return c.gradient(*f.Gradient, w, h), true
	case wire.FillPattern:
		hash, ok := c.image(f.Image)
		if !ok {
			return model.Solid(imagePlaceholder), true
		}
		mode, known := patternModes[f.PatternFillType]
		if !known {
			mode = model.ScaleFill
		}
		return model.Paint{Type: model.PaintImage, ImageRef: hash, ScaleMode: mode}, true
	case wire.FillNoise:
		c.count("%d noise fills are not supported and were skipped")
		return model.Paint{}, false
	default:
		c.count(fmt.Sprintf("%%d fills of type %d were skipped", f.FillType))
		return model.Paint{}, false
	}
}
