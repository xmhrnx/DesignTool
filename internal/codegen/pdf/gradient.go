package pdf

import (
	"math"

	"designtool/internal/codegen/pdf/content"
	"designtool/internal/codegen/pdf/shading"
	"designtool/internal/codegen/pdf/shape"
	"designtool/internal/codegen/pdf/writer"
	"designtool/internal/geom"
	"designtool/internal/model"
)

// gradientFill paints a gradient over a region with a shading pattern.
func (e *exporter) gradientFill(b *content.Builder, n *model.Node, sh *shape.Shape, reg region, p model.Paint) error {
	b.Save()
	visible, err := e.gradientAlpha(b, n, sh, p)
	if err != nil {
		return err
	}
	if visible {
		name, err := e.gradientPattern(b, n, p)
		if err != nil {
			return err
		}
		b.FillPattern(name)
		if err := reg.paint(b); err != nil {
			return err
		}
	}
	return b.Restore()
}

// gradientPattern registers a shading pattern for a gradient paint over
// n's box at b's current transformation and returns its name.
func (e *exporter) gradientPattern(b *content.Builder, n *model.Node, p model.Paint) (string, error) {
	g := shading.Place(p, n.W, n.H)
	d, err := shading.Color(p, g)
	if err != nil {
		return "", err
	}
	m := b.CTM().Mul(g.Matrix)
	ref := e.w.Add(writer.Dict{
		"Type":        writer.Name("Pattern"),
		"PatternType": writer.Int(2),
		"Shading":     e.w.Add(d),
		"Matrix":      writer.Reals(m.A, m.B, m.C, m.D, m.E, m.F),
	})
	return e.res.pattern(ref), nil
}

// gradientAlpha applies a gradient's opacity: a constant alpha when its
// stops share one, else a luminosity soft mask painted with a grayscale
// copy of the gradient. It reports false when nothing would show.
func (e *exporter) gradientAlpha(b *content.Builder, n *model.Node, sh *shape.Shape, p model.Paint) (bool, error) {
	if !shading.VaryingAlpha(p.Stops) {
		a := shading.UniformAlpha(p.Stops) * p.EffectiveOpacity()
		if a <= 0 {
			return false, nil
		}
		e.alpha(b, a)
		return true, nil
	}
	g := shading.Place(p, n.W, n.H)
	d, err := shading.Alpha(p, g)
	if err != nil {
		return false, err
	}
	mb := content.New()
	mb.Concat(g.Matrix)
	mb.Shade(e.res.shading(e.w.Add(d)))
	form, err := e.form(mb, paintBounds(n, sh), groupGray)
	if err != nil {
		return false, err
	}
	b.ExtGState(e.res.addExtGState(writer.Dict{
		"Type": writer.Name("ExtGState"),
		"SMask": writer.Dict{
			"Type": writer.Name("Mask"),
			"S":    writer.Name("Luminosity"),
			"G":    form,
		},
	}))
	return true, nil
}

// paintBounds is the box, in n's coordinates, its fills and strokes can
// cover; soft masks must span it.
func paintBounds(n *model.Node, sh *shape.Shape) geom.Rect {
	box := geom.Rect{W: n.W, H: n.H}
	if sh != nil && len(sh.Path) > 0 {
		box = box.Union(sh.Path.Bounds())
	}
	return box.Inset(2*math.Max(1, n.Stroke.Weight) + 1)
}
