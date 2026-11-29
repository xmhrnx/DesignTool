package sketch

import (
	"fmt"

	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// blendModes maps Sketch blend modes to the model's; normal stays empty.
var blendModes = map[int]model.BlendMode{
	0: "", 1: model.BlendDarken, 2: model.BlendMultiply, 4: model.BlendLighten,
	5: model.BlendScreen, 7: model.BlendOverlay,
}

// appearance copies opacity, blending, fills, borders, shadows, blur
// and the winding rule of the layer's style. n must already be sized.
func (c *converter) appearance(n *model.Node, l *wire.Layer) {
	s := l.Style
	if s == nil {
		return
	}
	if cs := s.ContextSettings; cs != nil {
		n.SetOpacity(opacityOf(cs))
		n.BlendMode = c.blendMode(cs.BlendMode)
	}
	n.Fills = c.paints(s.Fills, n.W, n.H)
	c.stroke(n, s)
	n.Effects = c.effects(s)
	if n.Type == model.TypeVector {
		n.EvenOdd = s.WindingRule == wire.WindingEvenOdd
	}
}

// blendMode maps a blend mode, counting unsupported ones.
func (c *converter) blendMode(v int) model.BlendMode {
	bm, ok := blendModes[v]
	if !ok {
		c.count(fmt.Sprintf("%%d layers used blend mode %d, which is not supported; they blend normally", v))
	}
	return bm
}
