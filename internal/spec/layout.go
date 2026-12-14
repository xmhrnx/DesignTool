package spec

import (
	"fmt"
	"strings"

	"designtool/internal/model"
)

func applySize(n *model.Node, s Node, parent *model.Node) error {
	w, sw, err := size(s.Width)
	if err != nil {
		return fmt.Errorf("width: %w", err)
	}
	h, sh, err := size(s.Height)
	if err != nil {
		return fmt.Errorf("height: %w", err)
	}
	if sw == model.SizingFixed {
		n.W = w
	}
	if sh == model.SizingFixed {
		n.H = h
	}
	n.LayoutChild.Absolute = s.Absolute
	// Frames with auto layout and no explicit size hug their content.
	if s.Layout != "" {
		if s.Width == nil {
			sw = model.SizingHug
		}
		if s.Height == nil {
			sh = model.SizingHug
		}
	}
	if s.Grow && parent != nil && parent.Layout != nil {
		if parent.Layout.Mode == model.LayoutHorizontal {
			sw = model.SizingFill
		} else {
			sh = model.SizingFill
		}
	}
	n.LayoutChild.SizingH, n.LayoutChild.SizingV = sw, sh
	if n.Type == model.TypeText && n.Text != nil {
		switch {
		case sw == model.SizingFixed && sh == model.SizingFixed:
			n.Text.AutoResize = model.TextFixed
		case sw == model.SizingFixed || sw == model.SizingFill:
			n.Text.AutoResize = model.TextAutoHeight
		}
	}
	return nil
}

func applyLayout(n *model.Node, s Node) error {
	if s.Layout == "" {
		return nil
	}
	l := &model.AutoLayout{}
	switch strings.ToLower(s.Layout) {
	case "row", "horizontal", "h":
		l.Mode = model.LayoutHorizontal
	case "column", "col", "vertical", "v", "stack":
		l.Mode = model.LayoutVertical
	case "grid":
		l.Mode, l.Columns, l.Rows = model.LayoutGridMode, s.Columns, s.Rows
		if l.Columns <= 0 {
			l.Columns = 2
		}
	default:
		return fmt.Errorf("layout %q: use row, column or grid", s.Layout)
	}
	switch g := s.Gap.(type) {
	case nil:
	case float64:
		l.Gap = g
	case int:
		l.Gap = float64(g)
	case string:
		if g != "auto" {
			return fmt.Errorf("gap %q: use a number or 'auto'", g)
		}
		l.PrimaryAlign = model.AlignSpaceBetween
	default:
		return fmt.Errorf("gap %v", s.Gap)
	}
	l.CounterGap = s.RowGap
	if l.Mode == model.LayoutGridMode && s.RowGap == 0 {
		l.CounterGap = l.Gap
	}
	p, err := padding(s.Padding)
	if err != nil {
		return err
	}
	l.Padding = p
	if s.Justify != "" {
		l.PrimaryAlign = align(s.Justify)
	}
	if s.Align != "" {
		l.CounterAlign = align(s.Align)
	}
	l.Wrap = s.Wrap
	n.Layout = l
	return nil
}
