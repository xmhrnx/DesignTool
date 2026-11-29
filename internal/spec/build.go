package spec

import (
	"fmt"
	"strings"

	"designtool/internal/model"
)

// Resolver looks up the components and variables a spec refers to.
type Resolver interface {
	ComponentID(nameOrID string) (string, bool)
	VariableID(nameOrID string) (string, bool)
}

// DocResolver resolves names against a document.
type DocResolver struct{ Doc *model.Document }

// Build turns a spec into a detached layer tree (no IDs). Errors name
// the path of the offending layer.
func Build(s Node, r Resolver) (*model.Node, error) {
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
		n.ComponentID, n.SourceID, n.PropValues = id, id, s.Props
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

func applySize(n *model.Node, s Node, parent *model.Node) error {
	w, sw, err := size(s.Width)
	if err != nil {
		return fmt.Errorf("width: %w", err)
	}
	h, sh, err := size(s.Height)
	if err != nil {
		return fmt.Errorf("height: %w", err)
	}
	if sw == model.SizingFixed {
		n.W = w
	}
	if sh == model.SizingFixed {
		n.H = h
	}
	n.LayoutChild.SizingH, n.LayoutChild.SizingV = sw, sh
	if s.Grow && parent != nil && parent.Layout != nil {
		if parent.Layout.Mode == model.LayoutHorizontal {
			n.LayoutChild.SizingH = model.SizingFill
		} else {
			n.LayoutChild.SizingV = model.SizingFill
		}
	}
	n.LayoutChild.Absolute = s.Absolute
	// Frames with auto layout and no explicit size hug their content.
	if s.Layout != "" {
		if s.Width == nil {
			n.LayoutChild.SizingH = model.SizingHug
		}
		if s.Height == nil {
			n.LayoutChild.SizingV = model.SizingHug
		}
	}
	if n.Type == model.TypeText && n.Text != nil {
		switch {
		case sw == model.SizingFixed && sh == model.SizingFixed:
			n.Text.AutoResize = model.TextFixed
		case sw == model.SizingFixed || sw == model.SizingFill:
			n.Text.AutoResize = model.TextAutoHeight
		}
	}
	return nil
}

func applyPaint(n *model.Node, s Node) error {
	if s.Fill != nil {
		f, err := fills(s.Fill)
		if err != nil {
			return fmt.Errorf("fill: %w", err)
		}
		n.Fills = f
	}
	if s.Stroke != "" {
		c, err := model.ParseColor(s.Stroke)
		if err != nil {
			return fmt.Errorf("stroke: %w", err)
		}
		n.Strokes = []model.Paint{model.Solid(c)}
		n.Stroke.Weight = 1
		if n.Type != model.TypeLine && n.Type != model.TypeVector {
			n.Stroke.Align = model.StrokeInside
		}
	}
	if s.StrokeW > 0 {
		n.Stroke.Weight = s.StrokeW
	}
	if s.StrokeAt != "" {
		n.Stroke.Align = model.StrokeAlign(strings.ToUpper(s.StrokeAt))
	}
	r, err := numbers(s.Radius)
	if err != nil {
		return fmt.Errorf("radius: %w", err)
	}
	switch len(r) {
	case 1:
		n.CornerRadius = r[0]
	case 4:
		n.CornerRadii = &[4]float64{r[0], r[1], r[2], r[3]}
	case 0:
	default:
		return fmt.Errorf("radius: want 1 or 4 numbers")
	}
	fx, err := shadows(s.Shadow)
	if err != nil {
		return err
	}
	n.Effects = fx
	if s.Blur > 0 {
		n.Effects = append(n.Effects, model.Effect{Type: model.EffectLayerBlur, Radius: s.Blur})
	}
	if s.Clip != nil {
		n.ClipContent = *s.Clip
	} else if n.Type == model.TypeFrame || n.Type == model.TypeComponent {
		n.ClipContent = s.Layout == ""
	}
	return nil
}

func applyLayout(n *model.Node, s Node) error {
	if s.Layout == "" {
		return nil
	}
	l := &model.AutoLayout{Mode: model.LayoutVertical}
	switch strings.ToLower(s.Layout) {
	case "row", "horizontal", "h":
	case "column", "col", "vertical", "v", "stack":
		l.Mode = model.LayoutVertical
	case "grid":
		l.Mode, l.Columns, l.Rows = model.LayoutGridMode, s.Columns, s.Rows
		if l.Columns <= 0 {
			l.Columns = 2
		}
	default:
		return fmt.Errorf("layout %q: use row, column or grid", s.Layout)
	}
	if strings.HasPrefix(strings.ToLower(s.Layout), "r") || strings.HasPrefix(strings.ToLower(s.Layout), "h") {
		l.Mode = model.LayoutHorizontal
	}
	l.CounterGap = s.RowGap
	if g, ok := s.Gap.(float64); ok && l.Mode == model.LayoutGridMode && s.RowGap == 0 {
		l.CounterGap = g
	}
	switch g := s.Gap.(type) {
	case nil:
	case float64:
		l.Gap = g
	case string:
		if g != "auto" {
			return fmt.Errorf("gap %q: use a number or 'auto'", g)
		}
		l.PrimaryAlign = model.AlignSpaceBetween
	default:
		return fmt.Errorf("gap %v", s.Gap)
	}
	p, err := padding(s.Padding)
	if err != nil {
		return err
	}
	l.Padding = p
	if s.Justify != "" {
		l.PrimaryAlign = align(s.Justify)
	}
	if s.Align != "" {
		l.CounterAlign = align(s.Align)
	}
	l.Wrap = s.Wrap
	n.Layout = l
	return nil
}

func applyText(n *model.Node, s Node) error {
	if n.Type != model.TypeText {
		return nil
	}
	if s.Text != "" {
		n.Text.Characters = s.Text
	}
	st := &n.Text.Style
	if s.FontSize > 0 {
		st.FontSize = s.FontSize
	}
	w, err := weight(s.FontWeight)
	if err != nil {
		return err
	}
	if w > 0 {
		st.FontWeight = w
	}
	if s.Font != "" {
		st.FontFamily = s.Font
	}
	st.Italic = s.Italic
	st.LetterSpacing = s.LetterSpacing
	if s.LineHeight > 0 {
		st.LineHeight = s.LineHeight
		if s.LineHeight < 4 {
			st.LineHeight = s.LineHeight * st.EffectiveSize()
		}
	}
	switch strings.ToLower(s.TextAlign) {
	case "center":
		st.Align = model.TextCenter
	case "right", "end":
		st.Align = model.TextRight
	case "justify":
		st.Align = model.TextJustify
	}
	if s.Color != "" {
		c, err := model.ParseColor(s.Color)
		if err != nil {
			return fmt.Errorf("color: %w", err)
		}
		n.Fills = []model.Paint{model.Solid(c)}
	}
	if n.Name == "" {
		n.Name = n.Text.Characters
		if r := []rune(n.Name); len(r) > 32 {
			n.Name = string(r[:32]) + "…"
		}
	}
	return nil
}

// ComponentID finds a main component by ID or name.
func (d DocResolver) ComponentID(s string) (string, bool) {
	if n := d.Doc.Node(s); n != nil && n.Type == model.TypeComponent {
		return n.ID, true
	}
	for _, c := range d.Doc.Components() {
		if strings.EqualFold(c.Name, s) {
			return c.ID, true
		}
	}
	return "", false
}

// VariableID finds a variable by ID or name.
func (d DocResolver) VariableID(s string) (string, bool) {
	if v := d.Doc.Variable(s); v != nil {
		return v.ID, true
	}
	return "", false
}
