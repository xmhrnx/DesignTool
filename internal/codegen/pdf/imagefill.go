package pdf

import (
	"math"

	"designtool/internal/codegen/pdf/content"
	"designtool/internal/geom"
	"designtool/internal/model"
)

// placedStepFactor spaces the cells of a pattern that shows one placed
// image far enough apart that no repeat is visible.
const placedStepFactor = 16

// imageFill paints an image paint over a region. TILE repeats the image
// at its natural size with a tiling pattern; the other modes clip to the
// region and draw the image placed in the box.
func (e *exporter) imageFill(b *content.Builder, n *model.Node, reg region, p model.Paint) error {
	img, err := e.image(p.ImageRef)
	if err != nil {
		return err
	}
	if p.ScaleMode == model.ScaleTile {
		name, err := e.imagePattern(b, img, p.ScaleMode, n.W, n.H)
		if err != nil {
			return err
		}
		b.Save()
		e.alpha(b, p.EffectiveOpacity())
		b.FillPattern(name)
		if err := reg.paint(b); err != nil {
			return err
		}
		return b.Restore()
	}
	r := placement(p.ScaleMode, n.W, n.H, float64(img.w), float64(img.h))
	for _, clip := range reg.clips() {
		b.Save()
		if err := clip(b); err != nil {
			return err
		}
		e.alpha(b, p.EffectiveOpacity())
		if err := drawImage(b, img, r); err != nil {
			return err
		}
		if err := b.Restore(); err != nil {
			return err
		}
	}
	return nil
}

// imagePattern registers a tiling pattern showing the image as mode
// places it in a w×h box at b's current transformation: repeated at
// natural size for TILE, a single placed copy otherwise.
func (e *exporter) imagePattern(b *content.Builder, img *imageXObject, mode model.ScaleMode, w, h float64) (string, error) {
	iw, ih := float64(img.w), float64(img.h)
	r := geom.Rect{W: iw, H: ih}
	step := [2]float64{iw, ih}
	if mode != model.ScaleTile {
		r = placement(mode, w, h, iw, ih)
		far := placedStepFactor * (math.Max(r.W, w) + math.Max(r.H, h) + 1)
		step = [2]float64{far, far}
	}
	cell := content.New()
	if err := drawImage(cell, img, r); err != nil {
		return "", err
	}
	m := b.CTM()
	ref, err := e.patternStream(cell.Bytes(), [4]float64{r.X, r.Y, r.X + r.W, r.Y + r.H}, step, [6]float64{m.A, m.B, m.C, m.D, m.E, m.F})
	if err != nil {
		return "", err
	}
	return e.res.pattern(ref), nil
}

// placement returns where an iw×ih image goes in a w×h box, like the
// rasterizer: FILL/CROP cover the box centered, FIT is contained
// centered, STRETCH fills the box and TILE starts at natural size at the
// origin.
func placement(mode model.ScaleMode, w, h, iw, ih float64) geom.Rect {
	switch mode {
	case model.ScaleStretch:
		return geom.Rect{W: w, H: h}
	case model.ScaleTile:
		return geom.Rect{W: iw, H: ih}
	}
	s := math.Max(w/iw, h/ih)
	if mode == model.ScaleFit {
		s = math.Min(w/iw, h/ih)
	}
	if s <= 0 || math.IsInf(s, 0) || math.IsNaN(s) {
		return geom.Rect{W: w, H: h}
	}
	return geom.Rect{X: (w - iw*s) / 2, Y: (h - ih*s) / 2, W: iw * s, H: ih * s}
}

// drawImage paints the image into rectangle r of a y-down space, top
// row at the top.
func drawImage(b *content.Builder, img *imageXObject, r geom.Rect) error {
	b.Save()
	b.Concat(geom.Affine{A: r.W, D: -r.H, E: r.X, F: r.Y + r.H})
	b.XObject(img.name)
	return b.Restore()
}
