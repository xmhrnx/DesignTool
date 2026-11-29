package raster

import (
	"image"
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// contentBounds returns the device pixels n and its visible subtree can
// touch, excluding n's own effects but including its children's.
func (r *renderer) contentBounds(n *model.Node, m geom.Affine) image.Rectangle {
	b := r.extent(n, m, false)
	return image.Rect(
		int(math.Floor(b.X))-1, int(math.Floor(b.Y))-1,
		int(math.Ceil(b.X+b.W))+1, int(math.Ceil(b.Y+b.H))+1,
	)
}

// extent returns the device-space box covered by n and its subtree,
// optionally grown by n's effects.
func (r *renderer) extent(n *model.Node, m geom.Affine, withEffects bool) geom.Rect {
	pad := 0.0
	if anyVisible(n.Strokes) {
		pad += 2 * math.Max(1, n.Stroke.Weight)
	}
	if n.Type == model.TypeText && n.Text != nil {
		pad += n.Text.Style.EffectiveSize()
	}
	box := m.BoundsOf(geom.Rect{X: -pad, Y: -pad, W: n.W + 2*pad, H: n.H + 2*pad})
	b := box
	for _, c := range n.Children {
		if c.Hidden {
			continue
		}
		cb := r.extent(c, m.Mul(c.LocalTransform()), true)
		if n.ClipContent && n.Type.IsFrameLike() {
			cb = intersect(cb, box)
		}
		b = b.Union(cb)
	}
	if withEffects {
		b = b.Inset(float64(effectsOf(n).margin(r.scale)))
	}
	return b
}

// intersect returns the overlap of two rectangles (zero if none).
func intersect(a, b geom.Rect) geom.Rect {
	x0, y0 := math.Max(a.X, b.X), math.Max(a.Y, b.Y)
	x1, y1 := math.Min(a.X+a.W, b.X+b.W), math.Min(a.Y+a.H, b.Y+b.H)
	if x1 <= x0 || y1 <= y0 {
		return geom.Rect{}
	}
	return geom.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}
