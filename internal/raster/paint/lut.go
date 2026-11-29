package paint

import (
	"sort"

	"designtool/internal/model"
)

// lutSize is the number of precomputed colors along a gradient.
const lutSize = 256

// lut maps a gradient parameter in [0, 1] to a precomputed color.
type lut [lutSize]Color

// newLUT samples gradient stops (interpolated in premultiplied space)
// with the paint opacity applied.
func newLUT(stops []model.ColorStop, opacity float64) *lut {
	s := append([]model.ColorStop(nil), stops...)
	sort.SliceStable(s, func(i, j int) bool { return s[i].Position < s[j].Position })
	var l lut
	if len(s) == 0 {
		return &l
	}
	j := 0
	for i := range l {
		t := float64(i) / (lutSize - 1)
		for j < len(s)-1 && s[j+1].Position < t {
			j++
		}
		switch {
		case t <= s[0].Position:
			l[i] = Premul(s[0].Color, opacity)
		case j >= len(s)-1:
			l[i] = Premul(s[len(s)-1].Color, opacity)
		default:
			a, b := s[j], s[j+1]
			f := 0.0
			if d := b.Position - a.Position; d > 0 {
				f = (t - a.Position) / d
			}
			l[i] = lerp(Premul(a.Color, opacity), Premul(b.Color, opacity), float32(clamp01(f)))
		}
	}
	return &l
}

// at returns the color for parameter t, clamped to [0, 1].
func (l *lut) at(t float64) Color {
	switch {
	case t <= 0:
		return l[0]
	case t >= 1:
		return l[lutSize-1]
	}
	return l[int(t*(lutSize-1)+0.5)]
}
