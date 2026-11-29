package common

import "designtool/internal/model"

// resolveText fills in typography for text layers.
func (r *Resolver) resolveText(n *model.Node, _ bool, s *Style) error {
	if n.Text == nil {
		return nil
	}
	ts := n.Text.Style
	if st := r.doc.Style(n.Text.StyleID); n.Text.StyleID != "" && st != nil && st.Text != nil {
		ts = *st.Text
	}
	content, err := r.boundString(n, model.BindText, n.Text.Characters)
	if err != nil {
		return err
	}
	size, sizeVar, err := r.boundNumber(n, model.BindFontSize, ts.EffectiveSize())
	if err != nil {
		return err
	}
	t := &Typography{
		Content: content, Family: ts.FontFamily, Size: size, SizeVar: sizeVar,
		Weight: ts.EffectiveWeight(), Italic: ts.Italic, LineHeight: ts.LineHeight,
		LetterSpacing: ts.LetterSpacing, Align: ts.Align, VAlign: ts.VAlign,
		Decoration: ts.Decoration, Case: ts.Case, Color: model.Black,
	}
	fills := n.Fills
	if st := r.doc.Style(n.FillStyleID); n.FillStyleID != "" && st != nil {
		fills = st.Paints
	}
	bgs, err := r.paints(n, fills, model.BindFill)
	if err != nil {
		return err
	}
	if len(bgs) > 0 {
		t.Color, t.ColorVar = bgs[0].MainColor(), bgs[0].ColorVar
		if bgs[0].Kind == BgLinear || bgs[0].Kind == BgRadial {
			g := bgs[0]
			t.Gradient = &g
		}
	}
	s.Text = t
	return nil
}
