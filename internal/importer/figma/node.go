package figma

import (
	"strings"

	"designtool/internal/geom"
	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// nodeTypes maps Figma layer types to the model's.
var nodeTypes = map[string]model.NodeType{
	"FRAME": model.TypeFrame, "GROUP": model.TypeGroup, "SECTION": model.TypeSection,
	"RECTANGLE": model.TypeRectangle, "ELLIPSE": model.TypeEllipse, "LINE": model.TypeLine,
	"REGULAR_POLYGON": model.TypePolygon, "STAR": model.TypeStar, "VECTOR": model.TypeVector,
	"BOOLEAN_OPERATION": model.TypeVector, "TEXT": model.TypeText,
	"COMPONENT": model.TypeComponent, "COMPONENT_SET": model.TypeComponentSet,
	"INSTANCE": model.TypeInstance,
}

// node converts one layer and its subtree. parent is the Figma parent
// (nil at the top of a page) and parentWorld maps the parent's
// coordinates to the page.
func (c *converter) node(f *wire.Node, parent *wire.Node, parentWorld geom.Affine) *model.Node {
	if f.Type == "SLICE" {
		return nil
	}
	t, known := nodeTypes[f.Type]
	if !known {
		c.warnf("layers of type %s were imported as plain frames/rectangles", f.Type)
		t = model.TypeRectangle
		if len(f.Children) > 0 {
			t = model.TypeFrame
		}
	}
	if f.Type == "BOOLEAN_OPERATION" && len(f.FillGeometry) == 0 {
		c.count("%d boolean operations had no geometry and were imported as groups")
		t = model.TypeGroup
	}
	n := &model.Node{
		ID: c.doc.NewID("node"), Type: t, Name: f.Name,
		Hidden: !f.IsVisible(), Locked: f.Locked,
		Data: map[string]string{"figmaId": f.ID},
	}
	c.ids[f.ID] = n.ID
	if strings.HasPrefix(f.ID, "I") {
		if i := strings.LastIndexByte(f.ID, ';'); i >= 0 {
			n.SourceID = placeholder + f.ID[i+1:]
		}
	}
	c.place(n, f, parentWorld)
	c.appearance(n, f)
	c.layoutChild(n, f, parent)
	c.frameLayout(n, f)
	c.prototype(n, f)
	if len(f.BoundVariables) > 0 {
		c.count("%d layers had variables bound in Figma; the bindings were not imported")
	}
	switch t {
	case model.TypeText:
		c.text(n, f)
	case model.TypeVector:
		c.vector(n, f)
	case model.TypePolygon, model.TypeStar:
		c.polygon(n, f)
	case model.TypeComponent, model.TypeComponentSet, model.TypeInstance:
		c.component(n, f, parent)
	}
	c.applyStyles(n, f)
	if t.IsContainer() {
		world := parentWorld.Mul(n.LocalTransform())
		for _, k := range f.Children {
			if kn := c.node(k, f, world); kn != nil {
				n.Children = append(n.Children, kn)
			}
		}
	}
	return n
}
