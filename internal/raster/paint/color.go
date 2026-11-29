package paint

import "designtool/internal/model"

// Color is a premultiplied RGBA color with channels in [0, 1].
type Color [4]float32

// Premul converts a straight-alpha model color, multiplied by opacity, to
// a premultiplied Color.
func Premul(c model.Color, opacity float64) Color {
	a := float32(clamp01(c.A * opacity))
	return Color{float32(clamp01(c.R)) * a, float32(clamp01(c.G)) * a, float32(clamp01(c.B)) * a, a}
}

// lerp interpolates between two premultiplied colors.
func lerp(a, b Color, t float32) Color {
	return Color{
		a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t,
		a[2] + (b[2]-a[2])*t, a[3] + (b[3]-a[3])*t,
	}
}

// clamp01 limits v to [0, 1].
func clamp01(v float64) float64 { return max(0, min(1, v)) }
