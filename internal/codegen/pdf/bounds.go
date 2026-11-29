package pdf

import (
	"math"

	"designtool/internal/codegen/pdf/shape"
	"designtool/internal/geom"
	"designtool/internal/model"
)

// identity is the transform that changes nothing.
var identity = geom.Identity

// extent returns the box, in n's own coordinates, that n and its visible
// subtree can paint, excluding n's own effects but including its
// children's.
func (e *exporter) extent(n *model.Node) (geom.Rect, error) {
	box, err := ownExtent(n)
	if err != nil {
		return geom.Rect{}, err
	}
	frame := box
	clip := n.ClipContent && n.Type.IsFrameLike()
	for _, c := range n.Children {
		if c.Hidden {
			continue
		}
		cb, err := e.extent(c)
		if err != nil {
			return geom.Rect{}, err
		}
		cb = c.LocalTransform().BoundsOf(cb.Inset(effectMargin(c)))
		if clip {
			cb = intersect(cb, frame)
		}
		box = box.Union(cb)
	}
	return box, nil
}

// ownExtent is the box n's own fills and strokes can cover.
func ownExtent(n *model.Node) (geom.Rect, error) {
	pad := 0.0
	if anyVisible(n.Strokes) {
		pad += 2 * math.Max(1, n.Stroke.Weight)
	}
	if n.Type == model.TypeText && n.Text != nil {
		pad += n.Text.Style.EffectiveSize()
	}
	box := geom.Rect{W: n.W, H: n.H}
	if n.Type == model.TypeVector || n.Type == model.TypeText {
		sh, err := shape.Of(n)
		if err != nil {
			return geom.Rect{}, err
		}
		if sh != nil && len(sh.Path) > 0 {
			box = box.Union(sh.Path.Bounds())
		}
	}
	return box.Inset(pad), nil
}

// effectMargin is how far n's drop shadows reach beyond its content.
func effectMargin(n *model.Node) float64 {
	m := 0.0
	for _, fx := range dropShadowsOf(n) {
		reach := math.Max(math.Abs(fx.OffsetX), math.Abs(fx.OffsetY)) + math.Max(0, fx.Spread) + math.Max(0, fx.Radius)
		m = math.Max(m, reach+1)
	}
	return m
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
