package common

import "designtool/internal/model"

// resolvePosition decides how n is placed in its parent.
func (r *Resolver) resolvePosition(n *model.Node, root bool, s *Style) error {
	p := n.Parent()
	switch {
	case root || p == nil:
		s.Position = PosRoot
	case n.InAutoLayout():
		s.Position = PosFlow
	default:
		s.Position = PosAbsolute
		s.X, s.Y = n.X, n.Y
	}
	if p != nil && p.HasAutoLayout() && !root {
		pad := p.Layout.Padding
		s.ParentPadding = [4]float64{pad.Top, pad.Right, pad.Bottom, pad.Left}
	}
	return nil
}

// resolveSize computes the width and height modes and values.
func (r *Resolver) resolveSize(n *model.Node, _ bool, s *Style) error {
	w, wv, err := r.boundNumber(n, model.BindWidth, n.W)
	if err != nil {
		return err
	}
	h, hv, err := r.boundNumber(n, model.BindHeight, n.H)
	if err != nil {
		return err
	}
	modeW, modeH := sizingModes(n, s.Position == PosFlow)
	s.Width = Size{Mode: modeW, Value: w, Var: wv}
	s.Height = Size{Mode: modeH, Value: h, Var: hv}
	lc := n.LayoutChild
	s.MinW, s.MaxW, s.MinH, s.MaxH = lc.MinW, lc.MaxW, lc.MinH, lc.MaxH
	if s.Position == PosFlow && n.Parent().Layout.IsGrid() {
		s.InGrid = true
		s.Grow, s.Stretch = false, false
	} else if s.Position == PosFlow {
		column := n.Parent().Layout.Mode == model.LayoutVertical
		mainFill, crossFill := modeW == model.SizingFill, modeH == model.SizingFill
		if column {
			mainFill, crossFill = crossFill, mainFill
		}
		s.Grow, s.Stretch = mainFill, crossFill
	}
	return nil
}

// sizingModes returns the effective sizing of n per axis. FILL only
// applies inside auto layout; HUG needs content that can be measured.
func sizingModes(n *model.Node, inFlow bool) (model.Sizing, model.Sizing) {
	mw, mh := axisMode(n, n.LayoutChild.SizingH, inFlow), axisMode(n, n.LayoutChild.SizingV, inFlow)
	if n.Text != nil {
		switch n.Text.AutoResize {
		case model.TextAutoWidth:
			mw, mh = hugUnlessFill(mw), hugUnlessFill(mh)
		case model.TextAutoHeight:
			mh = hugUnlessFill(mh)
		}
	}
	return mw, mh
}

func axisMode(n *model.Node, m model.Sizing, inFlow bool) model.Sizing {
	switch m {
	case model.SizingFill:
		if inFlow {
			return model.SizingFill
		}
	case model.SizingHug:
		if n.HasAutoLayout() || n.Type == model.TypeText {
			return model.SizingHug
		}
	}
	return model.SizingFixed
}

func hugUnlessFill(m model.Sizing) model.Sizing {
	if m == model.SizingFill {
		return m
	}
	return model.SizingHug
}

// resolveFlex fills in the auto layout of a container.
func (r *Resolver) resolveFlex(n *model.Node, _ bool, s *Style) error {
	if !n.HasAutoLayout() {
		return nil
	}
	l := n.Layout
	gap, gapVar, err := r.boundNumber(n, model.BindGap, l.Gap)
	if err != nil {
		return err
	}
	f := &Flex{
		Column: l.Mode == model.LayoutVertical, Gap: gap, GapVar: gapVar,
		CounterGap: l.CounterGap, Justify: l.PrimaryAlign, Align: l.CounterAlign, Wrap: l.Wrap,
		Grid: l.IsGrid(), Columns: max(1, l.Columns), Rows: l.Rows,
		Padding: [4]float64{l.Padding.Top, l.Padding.Right, l.Padding.Bottom, l.Padding.Left},
	}
	if pv, pvar, err := r.boundNumber(n, model.BindPadding, 0); err != nil {
		return err
	} else if pvar != "" {
		f.Padding, f.PaddingVar = [4]float64{pv, pv, pv, pv}, pvar
	}
	s.Flex = f
	return nil
}

// resolveOpacity reads the layer opacity, possibly bound.
func (r *Resolver) resolveOpacity(n *model.Node, _ bool, s *Style) error {
	o, ov, err := r.boundNumber(n, model.BindOpacity, n.EffectiveOpacity())
	if err != nil {
		return err
	}
	if ov != "" && o > 1 {
		o /= 100 // percentages
	}
	s.Opacity, s.OpacityVar = o, ov
	return nil
}

// resolveVisible applies a boolean variable bound to visibility.
func (r *Resolver) resolveVisible(n *model.Node, _ bool, s *Style) error {
	val, _, ok, err := r.bound(n, model.BindVisible, model.VarBoolean)
	if err != nil {
		return err
	}
	if ok {
		s.Hidden = !val.Bool
	}
	return nil
}
