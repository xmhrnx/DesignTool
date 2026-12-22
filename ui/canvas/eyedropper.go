package canvas

import (
	"designtool/internal/model"
	"designtool/ui/theme"
)

// Background returns the displayed page color, including the dark theme.
func (c *Canvas) Background() model.Color {
	bg := c.ed.Page().Background
	if theme.Dark() && bg == model.DefaultCanvas {
		return darkCanvas
	}
	return bg
}

// OnColorPicked registers feedback for the eyedropper.
func (c *Canvas) OnColorPicked(fn func(hex string, applied bool, err error)) { c.onColorPicked = fn }

// ColorPicked reports a sample and whether it was applied to any layer.
func (c *Canvas) ColorPicked(color model.Color, applied bool, err error) {
	if c.onColorPicked != nil {
		c.onColorPicked(color.Hex(), applied, err)
	}
}
