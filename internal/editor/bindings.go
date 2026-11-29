package editor

import "designtool/internal/model"

// applyAllBindings re-applies every variable binding in the document.
func (e *Editor) applyAllBindings() {
	for _, p := range e.Doc.Pages {
		model.WalkAll(p.Children, func(n *model.Node) bool {
			if len(n.Bindings) > 0 {
				e.applyBindings(n)
			}
			return true
		})
	}
}

// applyBindings writes the resolved values of n's bound variables into
// its fields, so layout, rendering and export see plain values.
func (e *Editor) applyBindings(n *model.Node) {
	for prop, id := range n.Bindings {
		val, _, err := e.Doc.ResolveVariable(id, n)
		if err != nil {
			continue
		}
		next := n.CloneShallow()
		setBound(next, prop, val)
		if !sameBound(n, next, prop) {
			e.touch(n)
			setBound(n, prop, val)
		}
	}
}

func setBound(n *model.Node, prop string, v model.Value) {
	switch prop {
	case model.BindFill:
		if len(n.Fills) == 0 || n.Fills[0].Type != model.PaintSolid {
			n.Fills = append([]model.Paint{model.Solid(v.Color)}, n.Fills...)
		}
		n.Fills[0].Color = v.Color
	case model.BindStroke:
		if len(n.Strokes) == 0 {
			n.Strokes = []model.Paint{model.Solid(v.Color)}
			if n.Stroke.Weight == 0 {
				n.Stroke.Weight = 1
			}
		}
		n.Strokes[0].Color = v.Color
	case model.BindRadius:
		n.CornerRadius, n.CornerRadii = v.Number, nil
	case model.BindGap:
		if n.Layout != nil {
			n.Layout.Gap = v.Number
		}
	case model.BindPadding:
		if n.Layout != nil {
			n.Layout.Padding = model.UniformPadding(v.Number)
		}
	case model.BindOpacity:
		o := v.Number
		if o > 1 {
			o /= 100
		}
		n.SetOpacity(o)
	case model.BindWidth:
		n.W = v.Number
	case model.BindHeight:
		n.H = v.Number
	case model.BindText:
		if n.Text != nil {
			n.Text.Characters = v.String
		}
	case model.BindVisible:
		n.Hidden = !v.Bool
	case model.BindFontSize:
		if n.Text != nil {
			n.Text.Style.FontSize = v.Number
		}
	case model.BindStrokeWeight:
		n.Stroke.Weight = v.Number
	}
}

func sameBound(a, b *model.Node, prop string) bool {
	switch prop {
	case model.BindFill:
		return len(a.Fills) > 0 && len(b.Fills) > 0 && a.Fills[0].Color == b.Fills[0].Color
	case model.BindStroke:
		return len(a.Strokes) > 0 && len(b.Strokes) > 0 && a.Strokes[0].Color == b.Strokes[0].Color
	case model.BindRadius:
		return a.CornerRadius == b.CornerRadius && a.CornerRadii == nil
	case model.BindGap, model.BindPadding:
		return a.Layout == nil || *a.Layout == *b.Layout
	case model.BindOpacity:
		return a.EffectiveOpacity() == b.EffectiveOpacity()
	case model.BindWidth:
		return a.W == b.W
	case model.BindHeight:
		return a.H == b.H
	case model.BindText, model.BindFontSize:
		return a.Text == nil || *a.Text == *b.Text
	case model.BindVisible:
		return a.Hidden == b.Hidden
	case model.BindStrokeWeight:
		return a.Stroke.Weight == b.Stroke.Weight
	}
	return true
}
