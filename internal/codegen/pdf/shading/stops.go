package shading

import (
	"sort"

	"designtool/internal/model"
)

// premulSteps is how many pieces an interval between stops of different
// opacity is cut into, so straight-color interpolation in the PDF
// follows the rasterizer's premultiplied interpolation closely.
const premulSteps = 8

// stop is one gradient stop with a position in [0, 1].
type stop struct {
	pos   float64
	color model.Color
}

// normalize sorts stops (stably, like the rasterizer), clamps positions
// to [0, 1] and adds copies of the end stops at 0 and 1 so the stops
// span the whole domain. It returns nil for no stops.
func normalize(stops []model.ColorStop) []stop {
	if len(stops) == 0 {
		return nil
	}
	s := make([]stop, len(stops))
	for i, cs := range stops {
		s[i] = stop{pos: max(0, min(1, cs.Position)), color: cs.Color}
	}
	sort.SliceStable(s, func(i, j int) bool { return s[i].pos < s[j].pos })
	borrowTransparent(s)
	if s[0].pos > 0 {
		s = append([]stop{{pos: 0, color: s[0].color}}, s...)
	}
	if last := s[len(s)-1]; last.pos < 1 {
		s = append(s, stop{pos: 1, color: last.color})
	}
	return premultiplied(s)
}

// borrowTransparent gives fully transparent stops the color of their
// nearest visible neighbor (the previous one first): in premultiplied
// interpolation their own color never shows.
func borrowTransparent(s []stop) {
	for i := range s {
		if s[i].color.A > 0 {
			continue
		}
		for _, j := range neighbors(i, len(s)) {
			if s[j].color.A > 0 {
				s[i].color = model.Color{R: s[j].color.R, G: s[j].color.G, B: s[j].color.B}
				break
			}
		}
	}
}

// neighbors lists indices around i in [0, n), nearest first, preferring
// earlier ones.
func neighbors(i, n int) []int {
	out := make([]int, 0, n-1)
	for d := 1; d < n; d++ {
		if i-d >= 0 {
			out = append(out, i-d)
		}
		if i+d < n {
			out = append(out, i+d)
		}
	}
	return out
}

// premultiplied cuts every interval whose ends differ in opacity into
// premulSteps pieces whose stops carry the straight color and opacity of
// premultiplied interpolation at that point.
func premultiplied(s []stop) []stop {
	out := make([]stop, 0, len(s))
	for i, cur := range s {
		if i == 0 {
			out = append(out, cur)
			continue
		}
		prev := s[i-1]
		if prev.color.A != cur.color.A && cur.pos > prev.pos {
			for k := 1; k < premulSteps; k++ {
				f := float64(k) / premulSteps
				out = append(out, stop{pos: prev.pos + (cur.pos-prev.pos)*f, color: mixPremul(prev.color, cur.color, f)})
			}
		}
		out = append(out, cur)
	}
	return out
}

// mixPremul interpolates two straight-alpha colors in premultiplied
// space and returns the result as straight alpha.
func mixPremul(a, b model.Color, f float64) model.Color {
	alpha := a.A + (b.A-a.A)*f
	if alpha <= 0 {
		return model.Color{R: a.R + (b.R-a.R)*f, G: a.G + (b.G-a.G)*f, B: a.B + (b.B-a.B)*f}
	}
	ch := func(x, y float64) float64 { return (x*a.A + (y*b.A-x*a.A)*f) / alpha }
	return model.Color{R: ch(a.R, b.R), G: ch(a.G, b.G), B: ch(a.B, b.B), A: alpha}
}

// VaryingAlpha reports whether the stops differ in opacity, which needs a
// soft mask; uniform opacity can be set with a constant alpha instead.
func VaryingAlpha(stops []model.ColorStop) bool {
	for _, s := range stops[min(1, len(stops)):] {
		if s.Color.A != stops[0].Color.A {
			return true
		}
	}
	return false
}

// UniformAlpha returns the shared opacity of the stops (1 for none).
func UniformAlpha(stops []model.ColorStop) float64 {
	if len(stops) == 0 {
		return 1
	}
	return max(0, min(1, stops[0].Color.A))
}
