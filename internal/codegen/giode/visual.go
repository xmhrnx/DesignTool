package giode

import (
	"strconv"

	"math"
	"strings"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
)

// boxFields writes the container, paint, border, radius, shadow,
// opacity and clipping fields of a box.
func boxFields(el *common.Element) []field {
	s := el.Style
	var f []field
	f = append(f, flexFields(s.Flex)...)
	f = append(f, backgroundFields(s.Backgrounds)...)
	if b := s.Border; b != nil {
		f = append(f, field{"BorderWidth", dp(max(1, b.Width))}, field{"BorderColor", color(b.Color)})
	}
	f = append(f, radiusFields(s)...)
	for _, sh := range s.Shadows {
		if sh.Inset {
			continue
		}
		f = append(f, field{"BoxShadow", "giode.BoxShadow{X: " + dp(sh.X) + ", Y: " + dp(sh.Y) +
			", Blur: " + dp(sh.Blur) + ", Spread: " + dp(sh.Spread) + ", Color: " + color(sh.Color) + "}"})
		break
	}
	if s.Clip {
		f = append(f, field{"Overflow", "giode.OverflowHidden"})
	}
	return append(f, opacityFields(s)...)
}

// flexFields writes an auto layout container's fields. The direction
// comes from choosing giode.Row or giode.Stack.
func flexFields(fl *common.Flex) []field {
	if fl == nil {
		return nil
	}
	var f []field
	if fl.Gap != 0 {
		f = append(f, field{"Gap", dp(fl.Gap)})
	}
	if fl.Grid {
		f = append(f, field{"GridColumns", strconv.Quote("repeat(" + strconv.Itoa(max(1, fl.Columns)) + ", 1fr)")})
		if fl.CounterGap != 0 {
			f = append(f, field{"RowGap", dp(fl.CounterGap)})
		}
		if p := fl.Padding; p != [4]float64{} {
			f = append(f, field{"Padding", "giode.Inset{Top: " + dp(p[0]) + ", Right: " + dp(p[1]) +
				", Bottom: " + dp(p[2]) + ", Left: " + dp(p[3]) + "}"})
		}
		return append(f, field{"Align", align(fl.Align)})
	}
	if p := fl.Padding; p != [4]float64{} {
		f = append(f, field{"Padding", "giode.Inset{Top: " + dp(p[0]) + ", Right: " + dp(p[1]) +
			", Bottom: " + dp(p[2]) + ", Left: " + dp(p[3]) + "}"})
	}
	f = append(f, field{"Justify", justify(fl.Justify)}, field{"Align", align(fl.Align)})
	wrap := "giode.WrapNoWrap"
	if fl.Wrap {
		wrap = "giode.WrapWrap"
	}
	return append(f, field{"Wrap", wrap})
}

// backgroundFields writes the bottom-most solid fill as Background and
// the top-most gradient as BackgroundGradient. Image fills are skipped:
// Giode takes decoded images, not data.
func backgroundFields(bgs []common.Background) []field {
	var f []field
	for i := len(bgs) - 1; i >= 0; i-- {
		if bgs[i].Kind == common.BgSolid {
			f = append(f, field{"Background", color(bgs[i].Color)})
			break
		}
	}
	for _, b := range bgs {
		if b.Kind == common.BgLinear || b.Kind == common.BgRadial {
			f = append(f, field{"BackgroundGradient", gradient(b)})
			break
		}
	}
	return f
}

// gradient writes giode.Linear for evenly spread stops, an explicit
// LinearGradient otherwise. Radial gradients fall back to linear.
func gradient(b common.Background) string {
	angle := format.Num(b.Angle)
	n := len(b.Stops)
	even := n > 1
	for i, st := range b.Stops {
		if math.Abs(st.Position-float64(i)/float64(max(1, n-1))) > 1e-6 {
			even = false
		}
	}
	if even {
		cols := make([]string, n)
		for i, st := range b.Stops {
			cols[i] = color(st.Color)
		}
		return "giode.Linear(" + angle + ", " + strings.Join(cols, ", ") + ")"
	}
	stops := make([]string, n)
	for i, st := range b.Stops {
		stops[i] = "{Offset: " + format.Num(st.Position) + ", Color: " + color(st.Color) + "}"
	}
	return "&giode.LinearGradient{Angle: " + angle + ", Stops: []giode.ColorStop{" + strings.Join(stops, ", ") + "}}"
}

// radiusFields writes BorderRadius, or BorderRadii for mixed corners.
func radiusFields(s common.Style) []field {
	if !s.HasRadius() {
		return nil
	}
	r := s.Radii
	if s.UniformRadius() {
		return []field{{"BorderRadius", dp(r[0])}}
	}
	return []field{{"BorderRadii", "giode.Corners{TopLeft: " + dp(r[0]) + ", TopRight: " + dp(r[1]) +
		", BottomRight: " + dp(r[2]) + ", BottomLeft: " + dp(r[3]) + "}"}}
}

// opacityFields writes Opacity; zero opacity, which Giode reads as
// unset, hides the element instead.
func opacityFields(s common.Style) []field {
	switch {
	case s.Opacity <= 0:
		return []field{{"Visibility", "giode.VisibilityHidden"}}
	case s.Opacity < 1:
		return []field{{"Opacity", format.Num(s.Opacity)}}
	}
	return nil
}
