package shading

import (
	"designtool/internal/codegen/pdf/writer"
)

// channels extracts the values a function interpolates from a stop.
type channels func(s stop) []float64

// rgb returns a stop's color channels.
func rgb(s stop) []float64 {
	return []float64{clamp01(s.color.R), clamp01(s.color.G), clamp01(s.color.B)}
}

// alphaOf returns a stop's opacity scaled by opacity.
func alphaOf(opacity float64) channels {
	return func(s stop) []float64 { return []float64{clamp01(s.color.A * opacity)} }
}

// function builds a function over [0, 1] through the stops: a single
// exponential interpolation for two stops, else a stitching function of
// one interpolation per interval.
func function(s []stop, ch channels) writer.Object {
	if len(s) == 1 {
		return interp(s[0], s[0], ch)
	}
	if len(s) == 2 {
		return interp(s[0], s[1], ch)
	}
	fns := make(writer.Array, 0, len(s)-1)
	bounds := make(writer.Array, 0, len(s)-2)
	encode := make(writer.Array, 0, 2*(len(s)-1))
	for i := 0; i+1 < len(s); i++ {
		fns = append(fns, interp(s[i], s[i+1], ch))
		encode = append(encode, writer.Int(0), writer.Int(1))
		if i > 0 {
			bounds = append(bounds, writer.Real(s[i].pos))
		}
	}
	return writer.Dict{
		"FunctionType": writer.Int(3),
		"Domain":       writer.Reals(0, 1),
		"Functions":    fns,
		"Bounds":       bounds,
		"Encode":       encode,
	}
}

// interp builds a linear (N 1) exponential interpolation from a to b.
func interp(a, b stop, ch channels) writer.Dict {
	return writer.Dict{
		"FunctionType": writer.Int(2),
		"Domain":       writer.Reals(0, 1),
		"C0":           writer.Reals(ch(a)...),
		"C1":           writer.Reals(ch(b)...),
		"N":            writer.Int(1),
	}
}

// clamp01 limits v to [0, 1].
func clamp01(v float64) float64 { return max(0, min(1, v)) }
