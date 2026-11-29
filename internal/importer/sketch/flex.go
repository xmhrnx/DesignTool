package sketch

import (
	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// Stack layout settings mapped to the model's.
var (
	flexJustify = map[int]model.LayoutAlign{
		0: model.AlignStart, 1: model.AlignCenter, 2: model.AlignEnd, 3: model.AlignSpaceBetween,
	}
	flexAlign = map[int]model.LayoutAlign{
		0: model.AlignStart, 1: model.AlignCenter, 2: model.AlignEnd, 3: model.AlignStretch,
	}
)

// flexLayout converts a stack layout (flexDirection 0 is horizontal).
// Padding is per side when any side is set, else horizontal/vertical.
func flexLayout(l *wire.Layer, g *wire.GroupLayout) *model.AutoLayout {
	al := &model.AutoLayout{
		Mode:         model.LayoutHorizontal,
		Gap:          g.AllGuttersGap,
		CounterGap:   g.CrossAxisGutterGap,
		PrimaryAlign: alignOr(flexJustify, g.JustifyContent),
		CounterAlign: alignOr(flexAlign, g.AlignItems),
		Wrap:         g.Wraps,
	}
	if g.FlexDirection == 1 {
		al.Mode = model.LayoutVertical
	}
	al.Padding = model.Padding{Top: l.TopPadding, Right: l.RightPadding, Bottom: l.BottomPadding, Left: l.LeftPadding}
	if al.Padding == (model.Padding{}) {
		al.Padding = model.Padding{Top: l.VerticalPadding, Bottom: l.VerticalPadding, Left: l.HorizontalPadding, Right: l.HorizontalPadding}
	}
	return al
}

// alignOr maps an alignment, defaulting to the start.
func alignOr(m map[int]model.LayoutAlign, v int) model.LayoutAlign {
	if a, ok := m[v]; ok {
		return a
	}
	return model.AlignStart
}
