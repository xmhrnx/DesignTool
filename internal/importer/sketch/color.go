package sketch

import (
	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// toColor converts a Sketch color; nil is black.
func toColor(c *wire.Color) model.Color {
	if c == nil {
		return model.Black
	}
	return model.Color{R: c.Red, G: c.Green, B: c.Blue, A: c.Alpha}
}

// opacityOf reads the opacity of context settings, 1 when unset.
func opacityOf(cs *wire.ContextSettings) float64 {
	if cs == nil || cs.Opacity == nil {
		return 1
	}
	return *cs.Opacity
}
