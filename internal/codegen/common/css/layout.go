package css

import (
	"strings"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/model"
)

// position writes position, offsets and flex-child properties.
func (c Context) position(el *common.Element, d []Decl) []Decl {
	s := el.Style
	switch s.Position {
	case common.PosAbsolute:
		d = append(d, Decl{"position", "absolute"}, Decl{"left", format.Px(s.X)}, Decl{"top", format.Px(s.Y)})
	case common.PosFlow:
		if s.Container {
			d = append(d, Decl{"position", "relative"})
		}
		if s.InGrid {
			if s.Width.Mode == model.SizingFill {
				d = append(d, Decl{"justify-self", "stretch"})
			}
			if s.Height.Mode == model.SizingFill {
				d = append(d, Decl{"align-self", "stretch"})
			}
			return d
		}
		if s.Grow {
			d = append(d, Decl{"flex", "1 1 0"}, Decl{"min-width", "0"})
		} else {
			d = append(d, Decl{"flex-shrink", "0"})
		}
		if s.Stretch {
			d = append(d, Decl{"align-self", "stretch"})
		}
	default:
		if s.Container {
			d = append(d, Decl{"position", "relative"})
		}
	}
	return d
}

// size writes width, height and their limits.
func (c Context) size(s common.Style, d []Decl) []Decl {
	if s.Width.Fixed() {
		d = append(d, Decl{"width", c.length(s.Width.Value, s.Width.Var)})
	}
	if s.Height.Fixed() {
		d = append(d, Decl{"height", c.length(s.Height.Value, s.Height.Var)})
	}
	limits := []struct {
		prop string
		v    float64
	}{{"min-width", s.MinW}, {"max-width", s.MaxW}, {"min-height", s.MinH}, {"max-height", s.MaxH}}
	for _, l := range limits {
		if l.v > 0 {
			d = append(d, Decl{l.prop, format.Px(l.v)})
		}
	}
	return d
}

// transform writes rotation and flips; CSS rotates around the center
// clockwise, like the model.
func transform(s common.Style, d []Decl) []Decl {
	var parts []string
	if s.Rotation != 0 {
		parts = append(parts, "rotate("+format.Num(s.Rotation)+"deg)")
	}
	if s.FlipX || s.FlipY {
		sx, sy := "1", "1"
		if s.FlipX {
			sx = "-1"
		}
		if s.FlipY {
			sy = "-1"
		}
		parts = append(parts, "scale("+sx+", "+sy+")")
	}
	if len(parts) > 0 {
		d = append(d, Decl{"transform", strings.Join(parts, " ")})
	}
	return d
}
