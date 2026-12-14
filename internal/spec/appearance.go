package spec

import (
	"fmt"
	"strings"

	"designtool/internal/model"
)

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
