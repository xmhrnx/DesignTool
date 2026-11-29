package sketch

import (
	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// textResizes maps text behaviours to sizing modes.
var textResizes = map[int]model.TextAutoResize{
	wire.TextAutoWidth: model.TextAutoWidth, wire.TextAutoHeight: model.TextAutoHeight, wire.TextFixed: model.TextFixed,
}

// text copies the characters and the typography of the first run;
// mixed styles are flattened to it. The run's color becomes the fill
// unless the layer's style has enabled fills, which win in Sketch.
func (c *converter) text(n *model.Node, l *wire.Layer) {
	resize, ok := textResizes[l.TextBehaviour]
	if !ok {
		resize = model.TextFixed
	}
	n.Text = &model.Text{Style: model.DefaultTextStyle(), AutoResize: resize}
	s := l.AttributedString
	if s == nil {
		c.count("%d text layers had no content")
		return
	}
	n.Text.Characters = s.String
	var attrs *wire.TextAttributes
	switch {
	case len(s.Attributes) > 0:
		attrs = &s.Attributes[0].Attributes
	case l.Style != nil && l.Style.TextStyle != nil:
		attrs = &l.Style.TextStyle.EncodedAttributes
	default:
		return
	}
	n.Text.Style = c.typography(attrs)
	if attrs.Color != nil && !hasEnabledFill(l.Style) {
		n.Fills = []model.Paint{model.Solid(toColor(attrs.Color))}
	}
	for _, run := range s.Attributes[min(1, len(s.Attributes)):] {
		if !sameRun(run.Attributes, *attrs) {
			c.count("%d text layers had mixed styles; each was given the style of its first characters")
			break
		}
	}
}

// hasEnabledFill reports whether a style has a fill that draws.
func hasEnabledFill(s *wire.Style) bool {
	if s == nil {
		return false
	}
	for _, f := range s.Fills {
		if f.IsEnabled {
			return true
		}
	}
	return false
}

// sameRun reports whether two runs share font and color.
func sameRun(a, b wire.TextAttributes) bool {
	if (a.Font == nil) != (b.Font == nil) || (a.Color == nil) != (b.Color == nil) {
		return false
	}
	if a.Font != nil && a.Font.Attributes != b.Font.Attributes {
		return false
	}
	return a.Color == nil || *a.Color == *b.Color
}
