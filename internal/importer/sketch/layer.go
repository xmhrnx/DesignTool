package sketch

import (
	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// nodeTypes maps Sketch layer classes to the model's layer kinds.
var nodeTypes = map[string]model.NodeType{
	"artboard": model.TypeFrame, "group": model.TypeGroup, "shapeGroup": model.TypeVector,
	"rectangle": model.TypeRectangle, "oval": model.TypeEllipse, "triangle": model.TypePolygon,
	"polygon": model.TypePolygon, "star": model.TypeStar, "shapePath": model.TypeVector,
	"text": model.TypeText, "bitmap": model.TypeRectangle,
	"symbolMaster": model.TypeComponent, "symbolInstance": model.TypeInstance,
}

// skippedClasses are layers with nothing to draw.
var skippedClasses = map[string]bool{"slice": true, "MSImmutableHotspotLayer": true}

// layer converts one layer and its subtree; nil for layers that are
// skipped.
func (c *converter) layer(l *wire.Layer) *model.Node {
	if l == nil {
		return nil
	}
	if skippedClasses[l.Class] {
		c.count("%d slices and hotspots were skipped")
		return nil
	}
	t, known := nodeTypes[l.Class]
	if !known {
		c.warnf("layers of class %q were imported as groups or rectangles", l.Class)
		t = model.TypeRectangle
		if len(l.Layers) > 0 {
			t = model.TypeGroup
		}
	}
	n := &model.Node{
		ID: c.doc.NewID("node"), Type: t, Name: l.Name,
		Hidden: !l.Visible(), Locked: l.IsLocked,
		Data: map[string]string{"sketchId": l.ObjectID},
	}
	c.place(n, l)
	n.Constraints = constraints(l.ResizingConstraint)
	c.appearance(n, l)
	c.notes(l)
	c.kind(n, l)
	c.applySharedStyle(n, l)
	c.groupLayout(n, l)
	if n.Type.IsContainer() && n.Type != model.TypeInstance {
		for _, k := range l.Layers {
			if kn := c.layer(k); kn != nil {
				n.Children = append(n.Children, kn)
			}
		}
	}
	return n
}

// kind applies what is particular to the layer's class.
func (c *converter) kind(n *model.Node, l *wire.Layer) {
	switch l.Class {
	case "artboard":
		c.artboard(n, l)
	case "symbolMaster":
		c.artboard(n, l)
		c.symbolMaster(n, l)
	case "symbolInstance":
		c.symbolInstance(n, l)
	case "shapeGroup":
		c.shapeGroup(n, l)
	case "rectangle":
		n.CornerRadius, n.CornerRadii = rectRadii(l)
	case "triangle", "polygon", "star":
		c.polygon(n, l)
	case "shapePath":
		n.PathData = c.outline(l).String()
	case "text":
		c.text(n, l)
	case "bitmap":
		c.bitmap(n, l)
	}
}

// notes counts layer features that are not imported.
func (c *converter) notes(l *wire.Layer) {
	if l.HasClippingMask {
		c.count("%d mask layers were imported as plain layers (masks are not supported)")
	}
	if len(l.Flow) > 0 && string(l.Flow) != "null" {
		c.count("%d prototype links were not imported")
	}
}

// artboard sets what artboards and symbol masters share: clipping and
// the optional background color, below the other fills.
func (c *converter) artboard(n *model.Node, l *wire.Layer) {
	n.ClipContent = true
	if l.HasBackgroundColor && l.BackgroundColor != nil {
		n.Fills = append([]model.Paint{model.Solid(toColor(l.BackgroundColor))}, n.Fills...)
	}
}
