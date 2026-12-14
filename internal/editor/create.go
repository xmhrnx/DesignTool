package editor

import (
	"fmt"
	"strings"

	"designtool/internal/model"
)

// typeNames are the default layer names per kind.
var typeNames = map[model.NodeType]string{
	model.TypeFrame: "Frame", model.TypeGroup: "Group", model.TypeSection: "Section",
	model.TypeRectangle: "Rectangle", model.TypeEllipse: "Ellipse", model.TypeLine: "Line",
	model.TypePolygon: "Polygon", model.TypeStar: "Star", model.TypeVector: "Vector",
	model.TypeText: "Text", model.TypeComponent: "Component", model.TypeComponentSet: "Component set",
	model.TypeInstance: "Instance",
}

// NewNode returns a detached layer of kind t with the defaults the
// tools give new layers. It has no ID until inserted.
func NewNode(t model.NodeType) *model.Node {
	n := &model.Node{Type: t, Name: typeNames[t], W: 100, H: 100}
	switch t {
	case model.TypeFrame, model.TypeComponent:
		n.Fills = []model.Paint{model.Solid(model.White)}
		n.ClipContent = true
	case model.TypeSection:
		n.Fills = []model.Paint{model.SolidHex("#e8e8ec")}
		n.W, n.H = 800, 600
		n.CornerRadius = 4
	case model.TypeComponentSet:
		n.Strokes = []model.Paint{model.SolidHex("#7b61ff")}
		n.Stroke = model.Stroke{Weight: 1, Align: model.StrokeInside, Dashes: []float64{6, 4}}
		n.CornerRadius = 6
	case model.TypeRectangle, model.TypeEllipse, model.TypePolygon, model.TypeStar:
		n.Fills = []model.Paint{model.SolidHex("#d9d9d9")}
		n.PointCount, n.InnerRadius = 3, 0
		if t == model.TypeStar {
			n.PointCount, n.InnerRadius = 5, 0.4
		}
	case model.TypeLine:
		n.H = 0
		n.Strokes = []model.Paint{model.Solid(model.Black)}
		n.Stroke = model.Stroke{Weight: 1, Align: model.StrokeCenter}
	case model.TypeVector:
		n.Strokes = []model.Paint{model.Solid(model.Black)}
		n.Stroke = model.Stroke{Weight: 1, Align: model.StrokeCenter}
	case model.TypeText:
		n.Text = &model.Text{Characters: "Text", Style: model.DefaultTextStyle(), AutoResize: model.TextAutoWidth}
		n.Fills = []model.Paint{model.Solid(model.Black)}
		n.Name = ""
	}
	return n
}

// container is a page or a layer that holds children.
func (e *Editor) containerOf(parent *model.Node) any {
	if parent == nil {
		return e.Page()
	}
	return parent
}

// Insert adds n (and its subtree) under parent at index (-1 appends,
// on top), giving fresh IDs to layers without one or with one in use.
// A nil parent inserts on the current page.
func (e *Editor) Insert(parent *model.Node, index int, n *model.Node) (*model.Node, error) {
	if parent != nil && !parent.Type.IsContainer() {
		return nil, fmt.Errorf("%s %q can't hold layers", parent.Type, parent.Name)
	}
	e.Begin("Insert")
	defer e.Commit()
	e.assignIDs(n)
	if n.Name == "" {
		n.Name = defaultName(n)
	}
	c := e.containerOf(parent)
	e.touchKids(c)
	kids := children(c)
	if index < 0 || index > len(kids) {
		index = len(kids)
	}
	kids = append(kids[:index:index], append([]*model.Node{n}, kids[index:]...)...)
	setChildren(c, kids)
	model.LinkParents([]*model.Node{n})
	n.SetParent(parent)
	page := e.Page()
	if parent != nil {
		page = e.Doc.PageOf(parent.ID)
	}
	e.Doc.Register(n, page)
	e.touchCreated(n)
	model.Walk(n, func(c *model.Node) bool {
		if c.Type == model.TypeInstance && len(c.Children) == 0 && c.ComponentID != "" {
			e.syncInstance(c)
			return false
		}
		return true
	})
	return n, nil
}

// assignIDs gives every layer of the subtree a unique ID.
func (e *Editor) assignIDs(n *model.Node) {
	model.Walk(n, func(c *model.Node) bool {
		if c.ID == "" || e.Doc.Node(c.ID) != nil {
			c.ID = e.Doc.NewID("node")
		}
		return true
	})
}

// freshIDs gives every layer of a copied subtree a new ID, keeping
// instance child IDs in their "instance/source" form.
func (e *Editor) freshIDs(n *model.Node) {
	model.Walk(n, func(c *model.Node) bool {
		if c.Type != model.TypeInstance {
			c.ID = ""
			return true
		}
		oldPrefix := c.ID + "/"
		c.ID = e.Doc.NewID("node")
		model.WalkAll(c.Children, func(child *model.Node) bool {
			// Keep the entire source path, including nested instances.
			source, ok := strings.CutPrefix(child.ID, oldPrefix)
			child.ID = ""
			if ok {
				child.ID = c.ID + "/" + source
			}
			return true
		})
		return false
	})
}

func defaultName(n *model.Node) string {
	if n.Type == model.TypeText && n.Text != nil {
		s := []rune(n.Text.Characters)
		if len(s) > 32 {
			s = append(s[:32], '…')
		}
		if len(s) > 0 {
			return string(s)
		}
	}
	return typeNames[n.Type]
}
