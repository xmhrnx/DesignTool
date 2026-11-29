package pdf

import (
	"fmt"

	"designtool/internal/codegen/pdf/content"
	"designtool/internal/codegen/pdf/shape"
	"designtool/internal/model"
)

// fill paints one fill of n over its region.
func (e *exporter) fill(b *content.Builder, n *model.Node, sh *shape.Shape, reg region, p model.Paint) error {
	if !p.Visible() {
		return nil
	}
	switch p.Type {
	case model.PaintSolid, "":
		a := p.Color.A * p.EffectiveOpacity()
		if a <= 0 {
			return nil
		}
		b.Save()
		e.alpha(b, a)
		b.FillRGB(p.Color.R, p.Color.G, p.Color.B)
		if err := reg.paint(b); err != nil {
			return err
		}
		return b.Restore()
	case model.PaintLinear, model.PaintRadial:
		return e.gradientFill(b, n, sh, reg, p)
	case model.PaintImage:
		return e.imageFill(b, n, reg, p)
	}
	return fmt.Errorf("unknown paint type %q", p.Type)
}
