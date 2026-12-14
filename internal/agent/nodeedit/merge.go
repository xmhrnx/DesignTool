package nodeedit

import "designtool/internal/model"

// mergeKey returns true for properties of compound node fields. Other
// keys replace the entire field directly from the built spec.
func mergeKey(next, built *model.Node, key string) bool {
	switch key {
	case "layout", "gap", "padding", "align", "justify", "wrap", "columns", "rows", "rowGap":
		if built.Layout == nil {
			return true
		}
		if next.Layout == nil {
			l := *built.Layout
			next.Layout = &l
			return true
		}
		l, b := next.Layout, built.Layout
		switch key {
		case "layout":
			l.Mode, l.Columns, l.Rows = b.Mode, b.Columns, b.Rows
		case "gap":
			l.Gap = b.Gap
			if b.PrimaryAlign == model.AlignSpaceBetween {
				l.PrimaryAlign = b.PrimaryAlign
			}
		case "padding":
			l.Padding = b.Padding
		case "align":
			l.CounterAlign = b.CounterAlign
		case "justify":
			l.PrimaryAlign = b.PrimaryAlign
		case "wrap":
			l.Wrap = b.Wrap
		case "columns", "rows":
			l.Columns, l.Rows = b.Columns, b.Rows
		case "rowGap":
			l.CounterGap = b.CounterGap
		}
	case "text", "fontSize", "fontWeight", "font", "italic", "lineHeight", "letterSpacing", "textAlign":
		if next.Text == nil || built.Text == nil {
			return true
		}
		t, b := next.Text, built.Text
		switch key {
		case "text":
			t.Characters = b.Characters
		case "fontSize":
			t.Style.FontSize = b.Style.FontSize
		case "fontWeight":
			t.Style.FontWeight = b.Style.FontWeight
		case "font":
			t.Style.FontFamily = b.Style.FontFamily
		case "italic":
			t.Style.Italic = b.Style.Italic
		case "letterSpacing":
			t.Style.LetterSpacing = b.Style.LetterSpacing
		case "lineHeight":
			t.Style.LineHeight = b.Style.LineHeight
		case "textAlign":
			t.Style.Align = b.Style.Align
		}
	case "stroke":
		next.Strokes = built.Strokes
		if next.Stroke.Weight == 0 {
			next.Stroke = built.Stroke
		}
	case "strokeWidth":
		next.Stroke.Weight = built.Stroke.Weight
	case "strokeAlign":
		next.Stroke.Align = built.Stroke.Align
	case "width":
		next.W = built.W
		next.LayoutChild.SizingH = built.LayoutChild.SizingH
		if next.Text != nil && built.Text != nil && next.Text.AutoResize == model.TextAutoWidth {
			next.Text.AutoResize = built.Text.AutoResize
		}
	case "height":
		next.H = built.H
		next.LayoutChild.SizingV = built.LayoutChild.SizingV
	case "absolute":
		next.LayoutChild.Absolute = built.LayoutChild.Absolute
	case "grow":
		// Applied after width and height so it always takes precedence.
	case "constrainH":
		next.Constraints.H = built.Constraints.H
	case "constrainV":
		next.Constraints.V = built.Constraints.V
	default:
		return false
	}
	return true
}

// specFields maps spec keys to the node JSON fields they set.
var specFields = map[string][]string{
	"name": {"name"}, "x": {"x"}, "y": {"y"}, "width": {"width", "layoutChild"}, "height": {"height", "layoutChild"},
	"rotation": {"rotation"}, "opacity": {"opacity"}, "hidden": {"hidden"},
	"fill": {"fills"}, "stroke": {"strokes", "stroke"}, "strokeWidth": {"stroke"}, "strokeAlign": {"stroke"},
	"radius": {"cornerRadius", "cornerRadii"}, "shadow": {"effects"}, "blur": {"effects"}, "clip": {"clipContent"},
	"layout": {"layout"}, "gap": {"layout"}, "padding": {"layout"}, "align": {"layout"}, "justify": {"layout"}, "wrap": {"layout"}, "columns": {"layout"}, "rows": {"layout"}, "rowGap": {"layout"},
	"text": {"text"}, "fontSize": {"text"}, "fontWeight": {"text"}, "font": {"text"}, "italic": {"text"},
	"lineHeight": {"text"}, "letterSpacing": {"text"}, "textAlign": {"text"}, "color": {"fills"},
	"points": {"pointCount"}, "inner": {"innerRadius"}, "path": {"pathData"},
	"constrainH": {"constraints"}, "constrainV": {"constraints"}, "bind": {"bindings"},
	"absolute": {"layoutChild"}, "grow": {"layoutChild"},
	"component": {"componentId"}, "props": {"propValues"},
}
