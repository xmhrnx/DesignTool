package pdf

import (
	"fmt"

	"designtool/internal/codegen/pdf/content"
	"designtool/internal/codegen/pdf/shape"
	"designtool/internal/model"
)

// miterLimit matches the rasterizer's stroke miter limit.
const miterLimit = 4

// strokes paints n's strokes. Like the rasterizer, inside and outside
// strokes are drawn at twice the weight and clipped to the shape or to
// its complement; open shapes are always center-stroked.
func (e *exporter) strokes(b *content.Builder, n *model.Node, sh *shape.Shape) error {
	weight := n.Stroke.Weight
	if weight == 0 {
		weight = 1
	}
	align := n.Stroke.Align
	if !sh.Closed {
		align = model.StrokeCenter
	}
	b.Save()
	switch align {
	case model.StrokeInside:
		b.Path(sh.Path, identity)
		b.Clip(sh.EvenOdd)
		weight *= 2
	case model.StrokeOutside:
		b.Rect(sh.Path.Bounds().Inset(2*weight + 1))
		b.Path(sh.Path, identity)
		b.Clip(true)
		weight *= 2
	}
	strokeStyle(b, n.Stroke, weight)
	for _, p := range n.Strokes {
		if err := e.strokePaint(b, n, sh, p); err != nil {
			return err
		}
	}
	return b.Restore()
}

// strokePaint strokes the shape's outline with one paint.
func (e *exporter) strokePaint(b *content.Builder, n *model.Node, sh *shape.Shape, p model.Paint) error {
	if !p.Visible() {
		return nil
	}
	b.Save()
	switch p.Type {
	case model.PaintSolid, "":
		a := p.Color.A * p.EffectiveOpacity()
		if a <= 0 {
			return b.Restore()
		}
		e.alpha(b, a)
		b.StrokeRGB(p.Color.R, p.Color.G, p.Color.B)
	case model.PaintLinear, model.PaintRadial:
		visible, err := e.gradientAlpha(b, n, sh, p)
		if err != nil {
			return err
		}
		if !visible {
			return b.Restore()
		}
		name, err := e.gradientPattern(b, n, p)
		if err != nil {
			return err
		}
		b.StrokePattern(name)
	case model.PaintImage:
		img, err := e.image(p.ImageRef)
		if err != nil {
			return err
		}
		name, err := e.imagePattern(b, img, p.ScaleMode, n.W, n.H)
		if err != nil {
			return err
		}
		e.alpha(b, p.EffectiveOpacity())
		b.StrokePattern(name)
	default:
		return fmt.Errorf("unknown paint type %q", p.Type)
	}
	b.Path(sh.Path, identity)
	b.Stroke()
	return b.Restore()
}

// strokeStyle sets width, cap, join, miter limit and dashes.
func strokeStyle(b *content.Builder, s model.Stroke, width float64) {
	b.LineWidth(width)
	switch s.Cap {
	case model.CapRound:
		b.LineCap(content.CapRound)
	case model.CapSquare:
		b.LineCap(content.CapSquare)
	default:
		b.LineCap(content.CapButt)
	}
	switch s.Join {
	case model.JoinRound:
		b.LineJoin(content.JoinRound)
	case model.JoinBevel:
		b.LineJoin(content.JoinBevel)
	default:
		b.LineJoin(content.JoinMiter)
	}
	b.MiterLimit(miterLimit)
	if simpleDashes(s.Dashes) {
		b.Dash(s.Dashes, 0)
	}
}

// simpleDashes reports whether a dash pattern is usable: non-empty, no
// negative lengths and a positive total.
func simpleDashes(d []float64) bool {
	total := 0.0
	for _, v := range d {
		if v < 0 {
			return false
		}
		total += v
	}
	return total > 0
}
