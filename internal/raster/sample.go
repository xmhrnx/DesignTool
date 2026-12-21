package raster

import (
	"errors"
	"image"
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/raster/canvas"
	"designtool/internal/raster/paint"
)

// Leave at most a 64-pixel margin around the sampled pixel.
const maxSampleMargin = 64

// SamplePage composites a device pixel centered on at in document
// coordinates. It uses the page background unless opts overrides it.
// Blur and shadow kernels get a small surrounding tile, downsampled
// for very large effects to keep memory independent of the page size.
func SamplePage(doc *model.Document, page *model.Page, at geom.Vec, opts Options) (model.Color, error) {
	if page == nil {
		return model.Color{}, errors.New("raster: nil page")
	}
	bg := page.Background
	if opts.Background != nil {
		bg = *opts.Background
	}
	s := opts.scale()
	margin := sampleMargin(page.Children, at, 1/s)
	if margin*s > maxSampleMargin {
		s = maxSampleMargin / margin
	}
	pad := int(math.Ceil(margin * s))
	dst := canvas.New(image.Rect(0, 0, 1, 1).Inset(-pad))
	dst.Fill(paint.Premul(bg, 1))
	device := geom.Translate(0.5-at.X*s, 0.5-at.Y*s).Mul(geom.Scale(s, s))
	r := newRenderer(doc, s)
	r.sampling = true
	// Reject ordinary layers in page coordinates before constructing
	// transforms. Nested, rotated and styled layers use touchesSample.
	tile := geom.R(at.X, at.Y, 0, 0).Inset((float64(pad) + 0.5) / s)
	for _, n := range page.Children {
		if n.Rotation == 0 && len(n.Children) == 0 && len(n.Effects) == 0 &&
			len(n.Strokes) == 0 && n.Text == nil && !n.Bounds().Intersects(tile) {
			continue
		}
		if err := r.drawNode(n, device.Mul(n.LocalTransform()), dst, nil); err != nil {
			return model.Color{}, err
		}
	}
	c := dst.NRGBA().NRGBAAt(pad, pad)
	return model.RGB(c.R, c.G, c.B).WithAlpha(float64(c.A) / 255), nil
}

// sampleMargin measures how far shadows and blurs near at can reach.
// Distant effects must not lower the resolution of a close-up sample.
func sampleMargin(nodes []*model.Node, at geom.Vec, pixel float64) float64 {
	var margin float64
	for _, n := range nodes {
		if n.Hidden {
			continue
		}
		var children, own float64
		if len(n.Children) > 0 {
			children = sampleMargin(n.Children, at, pixel)
		}
		for _, e := range n.Effects {
			if e.Hidden {
				continue
			}
			reach := math.Abs(e.OffsetX) + math.Abs(e.OffsetY) + math.Abs(e.Spread) + 2*e.Radius
			own = max(own, reach)
		}
		// Include the tile around the point too, since another nearby
		// blur may need these pixels to compute its own color.
		if own > 0 && len(n.Children) == 0 {
			tile := max(maxSampleMargin*pixel, own)
			if !n.WorldBounds().Inset(own + tile + 4*n.Stroke.Weight).Contains(at) {
				continue
			}
		}
		margin = max(margin, children+own)
	}
	return margin
}

// touchesSample rejects distant layers before parsing paths, shaping
// text or decoding fills. Unclipped containers can have overflowing children.
func touchesSample(n *model.Node, m geom.Affine, limit image.Rectangle, scale float64) bool {
	if len(n.Children) > 0 && (!n.ClipContent || !n.Type.IsFrameLike()) {
		return true
	}
	pad := 0.
	if len(n.Strokes) > 0 {
		pad = 4 * max(1, n.Stroke.Weight)
	}
	if n.Text != nil {
		pad += n.Text.Style.EffectiveSize()
	}
	box := m.BoundsOf(geom.R(0, 0, n.W, n.H).Inset(pad))
	if len(n.Effects) > 0 {
		box = box.Inset(float64(effectsOf(n).margin(scale)))
	}
	return box.Intersects(geom.R(float64(limit.Min.X), float64(limit.Min.Y), float64(limit.Dx()), float64(limit.Dy())))
}
