package svg

import (
	"strconv"
	"strings"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/codegen/common/shapesvg"
	"designtool/internal/codegen/common/svgdom"
	"designtool/internal/model"
)

// ascent is the share of the font size above the baseline, a typical
// value for UI fonts.
const ascent = 0.8

// text renders a text layer as <text> with a <tspan> per line.
func (r *renderer) text(n *model.Node, st common.Style) *svgdom.Node {
	t := st.Text
	lh := t.LineHeight
	if lh <= 0 {
		lh = t.Size * 1.25
	}
	x, anchor := anchorX(t.Align, n.W)
	el := svgdom.El("text", "font-size", format.Num(t.Size), "font-weight", strconv.Itoa(t.Weight), "text-anchor", anchor)
	if t.Family != "" {
		el.Set("font-family", strconv.Quote(t.Family)+", sans-serif")
	}
	if t.Italic {
		el.Set("font-style", "italic")
	}
	if t.LetterSpacing != 0 {
		el.Set("letter-spacing", format.Num(t.LetterSpacing))
	}
	el.Set("text-decoration", decoration(t.Decoration))
	defs := svgdom.El("defs")
	el.Set("fill", r.textFill(t, n, defs))
	if id := r.shadowFilter(defs, st.Shadows); id != "" {
		el.Set("filter", "url(#"+id+")")
	}
	lines := strings.Split(applyCase(t.Content, t.Case), "\n")
	top := vOffset(t.VAlign, n.H, lh*float64(len(lines)))
	for i, line := range lines {
		y := top + lh*float64(i) + (lh-t.Size)/2 + t.Size*ascent
		ts := svgdom.El("tspan", "x", format.Num(x), "y", format.Num(y))
		ts.Text = line
		if line == "" {
			ts.Text = " "
		}
		el.Add(ts)
	}
	el.Set("xml:space", "preserve")
	if len(defs.Children) == 0 {
		return el
	}
	return svgdom.El("g").Add(defs, el)
}

// textFill returns the fill of the glyphs, adding a gradient to defs
// when the text has one.
func (r *renderer) textFill(t *common.Typography, n *model.Node, defs *svgdom.Node) string {
	if t.Gradient == nil || t.Gradient.Kind != common.BgLinear {
		return t.Color.CSS()
	}
	id := r.ids.Unique("gradient")
	defs.Add(shapesvg.Linear(id, *t.Gradient, n.W, n.H))
	return "url(#" + id + ")"
}

// anchorX returns the x and text-anchor for an alignment.
func anchorX(a model.TextAlign, w float64) (float64, string) {
	switch a {
	case model.TextCenter:
		return w / 2, "middle"
	case model.TextRight:
		return w, "end"
	}
	return 0, "start"
}

// vOffset is the top of the text block inside a box of height h.
func vOffset(v model.TextVAlign, h, block float64) float64 {
	switch v {
	case model.TextMiddle:
		return (h - block) / 2
	case model.TextBottom:
		return h - block
	}
	return 0
}

func decoration(d model.TextDecoration) string {
	switch d {
	case model.DecorationUnderline:
		return "underline"
	case model.DecorationStrike:
		return "line-through"
	}
	return ""
}

// applyCase transforms letters as the text case asks.
func applyCase(s string, c model.TextCase) string {
	switch c {
	case model.CaseUpper:
		return strings.ToUpper(s)
	case model.CaseLower:
		return strings.ToLower(s)
	case model.CaseTitle:
		words := strings.Fields(s)
		for i, w := range words {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
		if len(words) > 0 && !strings.ContainsAny(s, "\n\t") {
			return strings.Join(words, " ")
		}
	}
	return s
}
