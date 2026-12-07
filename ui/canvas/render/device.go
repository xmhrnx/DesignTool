package render

import (
	"image"
	"math"

	"gioui.org/op"
	"gioui.org/op/clip"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// Recordings are made in device pixels at one zoom, and drawn moved by
// the pan only. Gio draws a rectangle clip with no coverage pass and no
// atlas space only when no scale or rotation is in effect, so layers
// push their transform around what needs it (paths, gradients, text)
// and give rectangles in whole device pixels with none in effect.

// cur is the current layer's transform to device pixels.
func (pt *painter) cur() geom.Affine { return pt.dev.Mul(pt.m) }

// inLayer runs fn with the current layer's coordinates in effect.
func (pt *painter) inLayer(fn func()) {
	t := op.Affine(affine(pt.cur())).Push(pt.ops)
	fn()
	t.Pop()
}

// pushRect clips to r, in the current layer's coordinates.
func (pt *painter) pushRect(r geom.Rect) clip.Stack {
	m := pt.cur()
	if m.B == 0 && m.C == 0 {
		d := m.BoundsOf(r)
		return clip.Rect{
			Min: image.Pt(int(math.Round(d.X)), int(math.Round(d.Y))),
			Max: image.Pt(int(math.Round(d.X+d.W)), int(math.Round(d.Y+d.H))),
		}.Push(pt.ops)
	}
	return pt.pushPath(geom.RoundRectPath(r, [4]float64{}))
}

// pushPath clips to p's fill, in the current layer's coordinates.
func (pt *painter) pushPath(p geom.Path) clip.Stack {
	t := op.Affine(affine(pt.cur())).Push(pt.ops)
	st := clip.Outline{Path: pathSpec(pt.ops, p)}.Op().Push(pt.ops)
	t.Pop()
	return st
}

// pushStroke clips to p stroked w wide, in the current layer's
// coordinates.
func (pt *painter) pushStroke(spec func() clip.PathSpec, w float64) clip.Stack {
	t := op.Affine(affine(pt.cur())).Push(pt.ops)
	st := clip.Stroke{Path: spec(), Width: float32(w)}.Op().Push(pt.ops)
	t.Pop()
	return st
}

// pushShape clips to n's outline: as a rectangle when it is one, or
// when its corners round by less than a pixel at the recording's zoom.
func (pt *painter) pushShape(n *model.Node, shape geom.Path) clip.Stack {
	if isRectShape(n) || (pt.scale > 0 && boxLike(n) && maxRadius(n)*pt.scale < 1) {
		return pt.pushRect(geom.Rect{W: n.W, H: n.H})
	}
	return pt.pushPath(shape)
}
