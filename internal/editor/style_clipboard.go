package editor

import (
	"slices"

	"designtool/internal/model"
	"designtool/internal/shape"
)

// appearance holds resolved values only. In particular, copying the style
// of a large frame must not keep its children, text or path data alive.
type appearance struct {
	fills, strokes                 []model.Paint
	stroke                         model.Stroke
	effects                        []model.Effect
	opacity                        float64
	blend                          model.BlendMode
	radius                         float64
	radii                          *[4]float64
	text                           *model.TextStyle
	hasCorners, hasFill, hasStroke bool
}

func copyPaints(paints []model.Paint) []model.Paint {
	out := slices.Clone(paints)
	for i := range out {
		out[i].Stops = slices.Clone(out[i].Stops)
		out[i].ColorVar = ""
	}
	return out
}

func copyStroke(stroke model.Stroke) model.Stroke {
	stroke.Dashes = slices.Clone(stroke.Dashes)
	return stroke
}

func copyRadii(radii *[4]float64) *[4]float64 {
	if radii == nil {
		return nil
	}
	result := *radii
	return &result
}

func supportsCorners(t model.NodeType) bool {
	return t.IsFrameLike() || t == model.TypeRectangle
}

// CanCopyStyle reports whether there is a single source layer.
func (e *Editor) CanCopyStyle() bool {
	return len(e.selection) == 1 && e.Node(e.selection[0]) != nil
}

// CopyStyle saves the appearance of one layer, independently of Copy.
func (e *Editor) CopyStyle() {
	if !e.CanCopyStyle() {
		return
	}
	n := e.Node(e.selection[0])
	a := &appearance{
		opacity: n.EffectiveOpacity(), blend: n.BlendMode, effects: slices.Clone(n.Effects),
		hasCorners: supportsCorners(n.Type), radius: n.CornerRadius, radii: copyRadii(n.CornerRadii),
		hasFill:   n.Type != model.TypeGroup && !shape.IsOpenPath(n),
		hasStroke: n.Type != model.TypeGroup,
		fills:     copyPaints(n.Fills), strokes: copyPaints(n.Strokes), stroke: copyStroke(n.Stroke),
	}
	if n.Text != nil {
		style := n.Text.Style
		a.text = &style
	}
	e.appearance = a
}

// CanPasteStyle reports whether any selected layer is editable.
func (e *Editor) CanPasteStyle() bool {
	if e.appearance == nil {
		return false
	}
	for _, id := range e.selection {
		if StyleEditable(e.Node(id)) {
			return true
		}
	}
	return false
}

// StyleEditable reports whether n exists and neither it nor any ancestor is locked.
func StyleEditable(n *model.Node) bool {
	for p := n; p != nil; p = p.Parent() {
		if p.Locked {
			return false
		}
	}
	return n != nil
}

// PasteStyle applies the saved appearance to the selection in one undo
// step. Bindings on untouched properties (e.g. width and text) survive.
func (e *Editor) PasteStyle() {
	if !e.CanPasteStyle() {
		return
	}
	e.Begin("Paste style")
	defer e.Commit()
	for _, id := range e.selection {
		n := e.Node(id)
		if StyleEditable(n) {
			e.touch(n)
			e.appearance.apply(n)
		}
	}
}

func (a *appearance) apply(n *model.Node) {
	bindings := len(n.Bindings)
	n.SetOpacity(a.opacity)
	n.BlendMode = a.blend
	n.Effects, n.EffectStyleID = slices.Clone(a.effects), ""
	delete(n.Bindings, model.BindOpacity)
	for _, prop := range []string{"opacity", "blendMode", "effects", "effectStyleId"} {
		n.MarkOverride(prop)
	}

	// Open paths have only a stroke. A fill-only source shouldn't
	// erase their only visible paint, or a line erase a text fill.
	open := shape.IsOpenPath(n)
	if a.hasFill && !open && n.Type != model.TypeGroup && (n.Text == nil || len(a.fills) > 0) {
		n.Fills, n.FillStyleID = copyPaints(a.fills), ""
		delete(n.Bindings, model.BindFill)
		n.MarkOverride("fills")
		n.MarkOverride("fillStyleId")
	}
	if a.hasStroke && n.Type != model.TypeGroup && (!open || len(a.strokes) > 0 && a.stroke.Weight > 0) {
		n.Strokes, n.Stroke = copyPaints(a.strokes), copyStroke(a.stroke)
		delete(n.Bindings, model.BindStroke)
		delete(n.Bindings, model.BindStrokeWeight)
		n.MarkOverride("strokes")
		n.MarkOverride("stroke")
	}
	if a.hasCorners && supportsCorners(n.Type) {
		n.CornerRadius, n.CornerRadii = a.radius, copyRadii(a.radii)
		delete(n.Bindings, model.BindRadius)
		n.MarkOverride("cornerRadius")
		n.MarkOverride("cornerRadii")
	}
	if a.text != nil && n.Text != nil {
		n.Text.Style, n.Text.StyleID = *a.text, ""
		delete(n.Bindings, model.BindFontSize)
		n.MarkOverride("text")
	}
	if len(n.Bindings) != bindings {
		n.MarkOverride("bindings")
	}
}
