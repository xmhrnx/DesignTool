package svg

import (
	"strings"
	"unicode/utf8"

	"designtool/internal/geom"
	"designtool/internal/importer/svg/transform"
	"designtool/internal/importer/svg/units"
	"designtool/internal/importer/svg/xmltree"
	"designtool/internal/model"
)

// Text metrics used where real font metrics are unavailable.
const (
	ascentRatio  = 0.8  // baseline to top, as a fraction of the font size
	advanceRatio = 0.55 // average glyph advance, for estimating widths
	lineRatio    = 1.25 // line height
)

// anchors maps text-anchor to alignment and the share of the width that
// lies left of the anchor point.
var anchors = map[string]struct {
	align model.TextAlign
	share float64
}{
	"start": {model.TextLeft, 0}, "middle": {model.TextCenter, 0.5}, "end": {model.TextRight, 1},
}

// text converts <text> and its <tspan>s into one TEXT layer. A tspan
// that sets y or dy starts a new line; tspan styles are not kept.
func (c *converter) text(el *xmltree.Element, ctm geom.Affine, st props) *model.Node {
	x, y, hasPos := firstPos(el)
	lines := collectLines(el)
	chars := strings.Join(lines, "\n")
	if strings.TrimSpace(chars) == "" {
		return nil
	}
	if !hasPos {
		for _, t := range el.Elements() {
			if tx, ty, ok := firstPos(t); ok && t.Name == "tspan" {
				x, y = tx, ty
				break
			}
		}
	}
	size := st.fontSize()
	longest := 0
	for _, l := range lines {
		longest = max(longest, utf8.RuneCountInString(l))
	}
	w := float64(longest) * size * advanceRatio
	h := float64(len(lines)) * size * lineRatio
	anchor, ok := anchors[st.get("text-anchor", "start")]
	if !ok {
		anchor = anchors["start"]
	}
	parts, ok := transform.Decompose(ctm)
	if !ok {
		c.warnf("text under a skewing or mirroring transform was placed without it")
		p := ctm.Apply(geom.Vec{X: x, Y: y})
		parts = transform.Parts{TX: p.X - x, TY: p.Y - y, SX: 1, SY: 1}
	}
	n := &model.Node{Type: model.TypeText, Name: nameFromText(chars)}
	placeBox(n, x-w*anchor.share, y-size*ascentRatio, w, h, parts)
	scale := parts.SY
	style := model.TextStyle{
		FontFamily: st.fontFamily(), FontSize: size * scale, FontWeight: st.fontWeight(),
		Italic: st.get("font-style", "normal") != "normal",
		Align:  anchor.align, VAlign: model.TextTop,
	}
	if ls, ok := units.Length(st.get("letter-spacing", ""), size); ok {
		style.LetterSpacing = ls * scale
	}
	switch deco := st.get("text-decoration", "none"); {
	case strings.Contains(deco, "underline"):
		style.Decoration = model.DecorationUnderline
	case strings.Contains(deco, "line-through"):
		style.Decoration = model.DecorationStrike
	}
	n.Text = &model.Text{Characters: chars, Style: style, AutoResize: model.TextAutoWidth}
	box := geom.Rect{X: x - w*anchor.share, Y: y - size*ascentRatio, W: w, H: h}
	n.Fills = c.fills(st, box, ctm)
	c.applyStroke(n, st, box, ctm)
	return n
}

// firstPos returns the first x and y of a text or tspan element.
func firstPos(el *xmltree.Element) (x, y float64, ok bool) {
	xs, ys := units.Numbers(el.Attr("x")), units.Numbers(el.Attr("y"))
	if len(xs) > 0 {
		x, ok = xs[0], true
	}
	if len(ys) > 0 {
		y, ok = ys[0], true
	}
	return x, y, ok
}

// collectLines gathers the text of el with collapsed white space,
// breaking lines at tspans that move vertically.
func collectLines(el *xmltree.Element) []string {
	var lines []string
	var cur strings.Builder
	var walk func(e *xmltree.Element)
	walk = func(e *xmltree.Element) {
		for _, k := range e.Children {
			switch {
			case k.Name == xmltree.TextName:
				cur.WriteString(k.Text)
			case k.Name == "tspan" || k.Name == "a":
				if (k.Has("y") || k.Has("dy")) && strings.TrimSpace(cur.String()) != "" {
					lines = append(lines, collapse(cur.String()))
					cur.Reset()
				}
				walk(k)
			}
		}
	}
	walk(el)
	if s := collapse(cur.String()); s != "" || len(lines) == 0 {
		lines = append(lines, s)
	}
	return lines
}

// collapse folds runs of white space into single spaces and trims.
func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

// nameFromText names a text layer after its first characters.
func nameFromText(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	if r := []rune(s); len(r) > 32 {
		return string(r[:32])
	}
	return s
}
