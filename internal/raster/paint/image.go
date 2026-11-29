package paint

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// Image is a shader that samples a texture bilinearly.
type Image struct {
	tex     *Texture
	m       geom.Affine // device pixel center -> texel coordinates
	wrap    wrapMode
	opacity float32
}

// NewImage builds an image shader for a w×h box placing the texture by
// the paint's scale mode: FILL/CROP cover the box, FIT is contained,
// STRETCH distorts to the box and TILE repeats at natural size.
func NewImage(p model.Paint, tex *Texture, w, h float64, toLocal geom.Affine) *Image {
	iw, ih := tex.Size()
	fw, fh := float64(iw), float64(ih)
	var local geom.Affine // box -> texel
	wrap := wrapClamp
	switch p.ScaleMode {
	case model.ScaleStretch:
		local = geom.Scale(fw/math.Max(w, 1e-9), fh/math.Max(h, 1e-9))
	case model.ScaleTile:
		local, wrap = geom.Identity, wrapRepeat
	case model.ScaleFit:
		s := math.Min(w/fw, h/fh)
		local = fitAffine(s, w, h, fw, fh)
		wrap = wrapNone
	default: // FILL, CROP
		s := math.Max(w/fw, h/fh)
		local = fitAffine(s, w, h, fw, fh)
	}
	return &Image{tex: tex, m: local.Mul(toLocal), wrap: wrap, opacity: float32(clamp01(p.EffectiveOpacity()))}
}

// fitAffine maps box coordinates to texels for an image scaled by s and
// centered in a w×h box.
func fitAffine(s, w, h, iw, ih float64) geom.Affine {
	if s <= 0 {
		return geom.Identity
	}
	ox, oy := (w-iw*s)/2, (h-ih*s)/2
	return geom.Scale(1/s, 1/s).Mul(geom.Translate(-ox, -oy))
}

// Shade writes sampled image colors for a run of pixels.
func (s *Image) Shade(x, y int, dst []Color) {
	p := s.m.Apply(geom.Vec{X: float64(x) + 0.5, Y: float64(y) + 0.5})
	for i := range dst {
		c := s.sample(p.X-0.5, p.Y-0.5)
		for k := range c {
			c[k] *= s.opacity
		}
		dst[i] = c
		p.X += s.m.A
		p.Y += s.m.B
	}
}

// sample returns the bilinear interpolation around texel (u, v).
func (s *Image) sample(u, v float64) Color {
	w, h := s.tex.Size()
	if s.wrap == wrapNone && (u < -0.5 || v < -0.5 || u > float64(w)-0.5 || v > float64(h)-0.5) {
		return Color{}
	}
	x0, y0 := math.Floor(u), math.Floor(v)
	fx, fy := float32(u-x0), float32(v-y0)
	ix, iy := int(x0), int(y0)
	c00 := s.tex.texel(s.coord(ix, w), s.coord(iy, h))
	c10 := s.tex.texel(s.coord(ix+1, w), s.coord(iy, h))
	c01 := s.tex.texel(s.coord(ix, w), s.coord(iy+1, h))
	c11 := s.tex.texel(s.coord(ix+1, w), s.coord(iy+1, h))
	return lerp(lerp(c00, c10, fx), lerp(c01, c11, fx), fy)
}

// coord maps an integer texel coordinate into [0, n) by the wrap mode.
func (s *Image) coord(i, n int) int {
	if s.wrap == wrapRepeat {
		i %= n
		if i < 0 {
			i += n
		}
		return i
	}
	return max(0, min(n-1, i))
}
