package spec

import (
	"fmt"
	"maps"

	"designtool/internal/model"
)

// Build turns a spec into a detached layer tree (no IDs). Errors name
// the path of the offending layer.
func Build(s Node, r Resolver) (*model.Node, error) {
	if r == nil {
		r = DocResolver{}
	}
	return build(s, r, nil, s.Type)
}

func build(s Node, r Resolver, parent *model.Node, path string) (*model.Node, error) {
	t, err := NodeType(s.Type)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	n := defaults(t)
	n.Name, n.X, n.Y, n.Rotation, n.Hidden = s.Name, s.X, s.Y, s.Rotation, s.Hidden
	if s.Opacity > 0 {
		n.SetOpacity(s.Opacity)
	}
	if err := applySize(n, s, parent); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := applyPaint(n, s); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := applyLayout(n, s); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := applyText(n, s); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if s.Points > 0 {
		n.PointCount = s.Points
	}
	if s.Inner > 0 {
		n.InnerRadius = s.Inner
	}
	if s.Path != "" {
		n.PathData = s.Path
	}
	n.Constraints = model.Constraints{H: constraint(s.ConstrainH), V: constraint(s.ConstrainV)}
	if t == model.TypeInstance {
		id, ok := r.ComponentID(s.Component)
		if !ok {
			return nil, fmt.Errorf("%s: component %q not found", path, s.Component)
		}
		n.ComponentID, n.SourceID, n.PropValues = id, id, maps.Clone(s.Props)
	}
	for prop, v := range s.Bind {
		id, ok := r.VariableID(v)
		if !ok {
			return nil, fmt.Errorf("%s: variable %q not found", path, v)
		}
		if n.Bindings == nil {
			n.Bindings = map[string]string{}
		}
		n.Bindings[prop] = id
	}
	for i, c := range s.Children {
		if !t.IsContainer() || t == model.TypeInstance {
			return nil, fmt.Errorf("%s: a %s can't have children", path, s.Type)
		}
		child, err := build(c, r, n, fmt.Sprintf("%s.children[%d](%s)", path, i, c.Type))
		if err != nil {
			return nil, err
		}
		n.Children = append(n.Children, child)
		child.SetParent(n)
	}
	return n, nil
}

// defaults mirrors the editor's new-layer defaults without importing it.
func defaults(t model.NodeType) *model.Node {
	n := &model.Node{Type: t, W: 100, H: 100}
	switch t {
	case model.TypeFrame, model.TypeComponent:
		n.Fills = []model.Paint{model.Solid(model.White)}
	case model.TypeRectangle, model.TypeEllipse, model.TypePolygon, model.TypeStar:
		n.Fills = []model.Paint{model.SolidHex("#d9d9d9")}
		n.PointCount = 3
		if t == model.TypeStar {
			n.PointCount, n.InnerRadius = 5, 0.4
		}
	case model.TypeLine, model.TypeVector:
		n.Strokes = []model.Paint{model.Solid(model.Black)}
		n.Stroke = model.Stroke{Weight: 1, Align: model.StrokeCenter}
		if t == model.TypeLine {
			n.H = 0
		}
	case model.TypeText:
		n.Text = &model.Text{Characters: "Text", Style: model.DefaultTextStyle(), AutoResize: model.TextAutoWidth}
		n.Fills = []model.Paint{model.Solid(model.MustColor("#111111"))}
	}
	return n
}
