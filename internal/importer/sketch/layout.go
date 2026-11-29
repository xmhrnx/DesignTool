package sketch

import (
	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// groupLayout turns stack layout (and, approximately, smart layout)
// into auto layout. Groups that lay out their children become frames,
// since the model only lays out frame-like layers.
func (c *converter) groupLayout(n *model.Node, l *wire.Layer) {
	g := l.GroupLayout
	if g == nil {
		return
	}
	switch g.Class {
	case "", wire.LayoutFreeform:
		return
	case wire.LayoutFlex:
		n.Layout = flexLayout(l, g)
	case wire.LayoutInferred:
		n.Layout = inferredLayout(l, g)
		c.count("%d smart layout groups were approximated as auto layout")
	default:
		c.warnf("group layouts of class %s were ignored", g.Class)
		return
	}
	if n.Type == model.TypeGroup {
		n.Type = model.TypeFrame
	}
}
