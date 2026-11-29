package giode

import (
	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/model"
)

// fillSize is Giode's "expand to fill" width or height.
const fillSize = "-1"

// layoutFields places and sizes el in its parent: position, offsets,
// size, flex grow and rotation.
func layoutFields(el *common.Element) []field {
	s := el.Style
	var f []field
	if s.Position == common.PosAbsolute {
		// Giode measures offsets from the parent's content box.
		f = append(f, field{"Position", "giode.PositionAbsolute"},
			field{"Top", offset(s.Y - s.ParentPadding[0])}, field{"Left", offset(s.X - s.ParentPadding[3])})
	}
	f = append(f, sizeFields(el)...)
	limits := []struct {
		name string
		v    float64
	}{{"MinWidth", s.MinW}, {"MaxWidth", s.MaxW}, {"MinHeight", s.MinH}, {"MaxHeight", s.MaxH}}
	for _, l := range limits {
		if l.v > 0 {
			f = append(f, field{l.name, dp(l.v)})
		}
	}
	if s.Rotation != 0 {
		f = append(f, field{"Transform", "giode.Transform{Rotate: " + format.Num(s.Rotation) + "}"})
	}
	return f
}

// sizeFields writes Width and Height: fixed dp, -1 to fill across the
// parent's main axis, FlexGrow along it, nothing to hug.
func sizeFields(el *common.Element) []field {
	s := el.Style
	mainIsWidth := false
	inGrid := false
	if p := el.Node.Parent(); p != nil && p.HasAutoLayout() {
		mainIsWidth = p.Layout.Mode == model.LayoutHorizontal
		inGrid = p.Layout.IsGrid()
	}
	var f []field
	grow := false
	axes := []struct {
		name   string
		size   common.Size
		isMain bool
	}{{"Width", s.Width, mainIsWidth}, {"Height", s.Height, !mainIsWidth}}
	for _, a := range axes {
		switch a.size.Mode {
		case model.SizingFixed:
			f = append(f, field{a.name, dp(a.size.Value)})
		case model.SizingFill:
			if a.isMain && s.Position == common.PosFlow && !inGrid {
				grow = true
			} else {
				f = append(f, field{a.name, fillSize})
			}
		}
	}
	if grow {
		f = append(f, field{"FlexGrow", "1"})
	}
	return f
}
