package spec

import (
	"maps"
	"strings"

	"designtool/internal/model"
)

// typeNames is the inverse of typeAliases for Describe.
var typeNames = map[model.NodeType]string{
	model.TypeFrame: "frame", model.TypeGroup: "group", model.TypeSection: "section",
	model.TypeRectangle: "rect", model.TypeEllipse: "ellipse", model.TypeLine: "line",
	model.TypePolygon: "polygon", model.TypeStar: "star", model.TypeVector: "vector",
	model.TypeText: "text", model.TypeComponent: "component", model.TypeInstance: "instance",
	model.TypeComponentSet: "componentset",
}

// Describe turns a layer into compact spec form, depth levels deep (0
// for no children, -1 for all). Agents read the tree in this form.
func Describe(n *model.Node, depth int) Node {
	s := Node{
		Type: typeNames[n.Type], Name: n.Name, ID: n.ID, X: round(n.X), Y: round(n.Y),
		Width: describeSize(n.W, n.LayoutChild.SizingH), Height: describeSize(n.H, n.LayoutChild.SizingV),
		Rotation: n.Rotation, Hidden: n.Hidden, Absolute: n.LayoutChild.Absolute,
	}
	if n.Opacity != nil {
		s.Opacity = *n.Opacity
	}
	s.Fill = describeFills(n.Fills)
	if n.Type == model.TypeText && n.Text != nil {
		s.Text, s.FontSize, s.Font = n.Text.Characters, n.Text.Style.FontSize, n.Text.Style.FontFamily
		if w := n.Text.Style.FontWeight; w != 0 && w != 400 {
			s.FontWeight = w
		}
		s.Italic = n.Text.Style.Italic
		s.LetterSpacing = n.Text.Style.LetterSpacing
		if a := n.Text.Style.Align; a != "" && a != model.TextLeft {
			s.TextAlign = strings.ToLower(string(a))
		}
		if len(n.Fills) == 1 && n.Fills[0].Type == model.PaintSolid {
			s.Color, s.Fill = n.Fills[0].Color.Hex(), nil
		}
	}
	if len(n.Strokes) > 0 && n.Strokes[0].Type == model.PaintSolid {
		s.Stroke, s.StrokeW = n.Strokes[0].Color.Hex(), n.Stroke.Weight
	}
	if n.CornerRadii != nil {
		r := *n.CornerRadii
		s.Radius = []float64{r[0], r[1], r[2], r[3]}
	} else if n.CornerRadius != 0 {
		s.Radius = n.CornerRadius
	}
	if n.HasAutoLayout() {
		l := n.Layout
		s.Layout = "column"
		switch l.Mode {
		case model.LayoutHorizontal:
			s.Layout = "row"
		case model.LayoutGridMode:
			s.Layout, s.Columns, s.Rows = "grid", l.Columns, l.Rows
		}
		s.RowGap = l.CounterGap
		if l.Gap != 0 {
			s.Gap = l.Gap
		}
		if p := l.Padding; p != (model.Padding{}) {
			s.Padding = []float64{p.Top, p.Right, p.Bottom, p.Left}
		}
		s.Justify, s.Align, s.Wrap = alignName(l.PrimaryAlign), alignName(l.CounterAlign), l.Wrap
	}
	if n.Type == model.TypeInstance {
		s.Component, s.Props = n.ComponentID, maps.Clone(n.PropValues)
	}
	if len(n.Bindings) > 0 {
		s.Bind = maps.Clone(n.Bindings)
	}
	if n.Type == model.TypeVector {
		s.Path = n.PathData
	}
	if depth != 0 && n.Type != model.TypeInstance {
		for _, c := range n.Children {
			s.Children = append(s.Children, Describe(c, depth-1))
		}
	}
	return s
}

func describeSize(v float64, s model.Sizing) any {
	switch s {
	case model.SizingHug:
		return "hug"
	case model.SizingFill:
		return "fill"
	}
	return round(v)
}

func describeFills(ps []model.Paint) any {
	if len(ps) == 0 {
		return nil
	}
	var out []any
	for _, p := range ps {
		switch p.Type {
		case model.PaintSolid:
			out = append(out, p.Color.Hex())
		case model.PaintLinear, model.PaintRadial:
			stops := make([]any, len(p.Stops))
			for i, st := range p.Stops {
				stops[i] = st.Color.Hex()
			}
			kind := "linear"
			if p.Type == model.PaintRadial {
				kind = "radial"
			}
			out = append(out, map[string]any{"type": kind, "angle": p.Angle, "stops": stops})
		case model.PaintImage:
			out = append(out, map[string]any{"type": "image", "imageRef": p.ImageRef})
		}
	}
	if len(out) == 1 {
		return out[0]
	}
	return out
}

func alignName(a model.LayoutAlign) string {
	switch a {
	case model.AlignCenter:
		return "center"
	case model.AlignEnd:
		return "end"
	case model.AlignSpaceBetween:
		return "between"
	case model.AlignStretch:
		return "stretch"
	}
	return ""
}

func round(f float64) float64 { return float64(int64(f*100+0.5*sign(f))) / 100 }

func sign(f float64) float64 {
	if f < 0 {
		return -1
	}
	return 1
}
