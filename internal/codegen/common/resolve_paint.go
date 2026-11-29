package common

import (
	"slices"

	"designtool/internal/model"
)

// resolveFills turns visible fills into backgrounds, top-most first.
// Text layers take their fill as the text color instead (resolveText).
func (r *Resolver) resolveFills(n *model.Node, _ bool, s *Style) error {
	if n.Type == model.TypeText {
		return nil
	}
	fills := n.Fills
	if st := r.doc.Style(n.FillStyleID); n.FillStyleID != "" && st != nil {
		fills = st.Paints
	}
	bgs, err := r.paints(n, fills, model.BindFill)
	if err != nil {
		return err
	}
	s.Backgrounds = bgs
	return nil
}

// paints converts visible paints into backgrounds, top-most first. A
// variable bound to bindProp replaces the top solid paint's color.
func (r *Resolver) paints(n *model.Node, list []model.Paint, bindProp string) ([]Background, error) {
	var out []Background
	for _, p := range list {
		if !p.Visible() {
			continue
		}
		bg, err := r.paint(n, p)
		if err != nil {
			return nil, err
		}
		out = append(out, bg)
	}
	slices.Reverse(out)
	for i := range out {
		if out[i].Kind != BgSolid {
			continue
		}
		c, id, err := r.boundColor(n, bindProp, out[i].Color)
		if err != nil {
			return nil, err
		}
		if id != "" {
			out[i].Color, out[i].ColorVar = c, id
		}
		break
	}
	return out, nil
}

// paint converts one paint.
func (r *Resolver) paint(n *model.Node, p model.Paint) (Background, error) {
	op := p.EffectiveOpacity()
	switch p.Type {
	case model.PaintLinear, model.PaintRadial:
		kind := BgLinear
		if p.Type == model.PaintRadial {
			kind = BgRadial
		}
		stops := make([]model.ColorStop, len(p.Stops))
		for i, st := range p.Stops {
			stops[i] = model.ColorStop{Position: st.Position, Color: st.Color.WithAlpha(op)}
		}
		return Background{Kind: kind, Angle: p.Angle, Stops: stops}, nil
	case model.PaintImage:
		uri, err := ImageDataURI(r.doc, p.ImageRef)
		if err != nil {
			return Background{}, err
		}
		return Background{Kind: BgImage, ImageURI: uri, ScaleMode: p.ScaleMode}, nil
	default:
		c, id, err := r.paintColor(n, p)
		if err != nil {
			return Background{}, err
		}
		return Background{Kind: BgSolid, Color: c.WithAlpha(op), ColorVar: id}, nil
	}
}

// resolveBorder turns the top visible stroke into a border.
func (r *Resolver) resolveBorder(n *model.Node, _ bool, s *Style) error {
	strokes, err := r.paints(n, n.Strokes, model.BindStroke)
	if err != nil || len(strokes) == 0 {
		return err
	}
	weight := n.Stroke.Weight
	if weight == 0 {
		weight = 1
	}
	w, wv, err := r.boundNumber(n, model.BindStrokeWeight, weight)
	if err != nil || w <= 0 {
		return err
	}
	top := strokes[0]
	b := &Border{
		Width: w, WidthVar: wv, Color: top.MainColor(), ColorVar: top.ColorVar,
		Align: strokeAlign(n), Dashes: n.Stroke.Dashes, Cap: n.Stroke.Cap, Join: n.Stroke.Join,
	}
	if top.Kind == BgLinear || top.Kind == BgRadial {
		g := top
		b.Gradient = &g
	}
	s.Border = b
	return nil
}

// strokeAlign returns n's stroke alignment, defaulting like the editor:
// inside for boxes, center for open shapes and vectors.
func strokeAlign(n *model.Node) model.StrokeAlign {
	if n.Stroke.Align != "" {
		return n.Stroke.Align
	}
	if IsShape(n) {
		return model.StrokeCenter
	}
	return model.StrokeInside
}

// resolveRadius reads corner radii, possibly bound.
func (r *Resolver) resolveRadius(n *model.Node, _ bool, s *Style) error {
	if n.Type == model.TypeEllipse || n.Type == model.TypeText || n.Type == model.TypeLine {
		return nil
	}
	radii := n.Radii()
	rv, rvar, err := r.boundNumber(n, model.BindRadius, radii[0])
	if err != nil {
		return err
	}
	if rvar != "" {
		radii = [4]float64{rv, rv, rv, rv}
	}
	s.Radii, s.RadiusVar = radii, rvar
	return nil
}
