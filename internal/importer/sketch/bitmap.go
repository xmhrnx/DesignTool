package sketch

import (
	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// bitmap paints the layer's image under its other fills, stretched to
// the box as Sketch draws it.
func (c *converter) bitmap(n *model.Node, l *wire.Layer) {
	p := model.Solid(imagePlaceholder)
	if hash, ok := c.image(l.Image); ok {
		p = model.Paint{Type: model.PaintImage, ImageRef: hash, ScaleMode: model.ScaleStretch}
	}
	n.Fills = append([]model.Paint{p}, n.Fills...)
}
