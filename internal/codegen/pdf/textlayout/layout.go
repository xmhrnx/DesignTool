package textlayout

import (
	"math"
	"strings"

	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/raster/text"
)

// New lays out a text node, or returns nil for nodes without text.
func New(n *model.Node) (*Block, error) {
	t := n.Text
	if t == nil || t.Characters == "" {
		return nil, nil
	}
	maxW := n.W
	if t.AutoResize == model.TextAutoWidth || t.AutoResize == "" {
		maxW = 0
	}
	l, err := text.New(t.Characters, t.Style, maxW)
	if err != nil {
		return nil, err
	}
	top := 0.0
	switch t.Style.VAlign {
	case model.TextMiddle:
		top = (n.H - l.Height) / 2
	case model.TextBottom:
		top = n.H - l.Height
	}
	runes := glyphRunes(t.Characters, t.Style.Case)
	b := &Block{Font: l.Font, Size: l.Size, Weight: t.Style.EffectiveWeight(), Italic: t.Style.Italic}
	next := 0
	for i, ln := range l.Lines {
		x0, perSpace := l.LineOffset(i, n.W)
		out := Line{Baseline: top + l.Baseline(i), Glyphs: make([]Glyph, 0, len(ln.Glyphs))}
		spaces := 0
		for _, g := range ln.Glyphs {
			r := rune(0)
			if next < len(runes) {
				r = runes[next]
			}
			next++
			out.Glyphs = append(out.Glyphs, Glyph{Index: g.Index, Rune: r, X: x0 + g.X + perSpace*float64(spaces), Space: g.Space})
			if g.Space {
				spaces++
			}
		}
		width := ln.Width
		if perSpace > 0 {
			width = n.W - x0
		}
		out.Bar = decoration(t.Style, l.Size, x0, out.Baseline, width)
		b.Lines = append(b.Lines, out)
	}
	if next != len(runes) {
		b.remapRunes(runes)
	}
	return b, nil
}

// glyphRunes lists the characters in the order the layout shapes them:
// case applied, newlines dropped, a trailing CR per paragraph dropped
// and tabs shown as spaces.
func glyphRunes(s string, c model.TextCase) []rune {
	var out []rune
	for _, para := range strings.Split(text.ApplyCase(s, c), "\n") {
		for _, r := range strings.TrimSuffix(para, "\r") {
			if r == '\t' {
				r = ' '
			}
			out = append(out, r)
		}
	}
	return out
}

// remapRunes recovers characters by glyph index when the glyph count
// does not match the character count (it never should).
func (b *Block) remapRunes(runes []rune) {
	byGlyph := make(map[uint16]rune, len(runes))
	for _, r := range runes {
		gi := uint16(b.Font.Index(r))
		if _, ok := byGlyph[gi]; !ok {
			byGlyph[gi] = r
		}
	}
	for i := range b.Lines {
		for j := range b.Lines[i].Glyphs {
			g := &b.Lines[i].Glyphs[j]
			g.Rune = byGlyph[uint16(g.Index)]
		}
	}
}

// decoration returns the underline or strikethrough bar for one line.
func decoration(st model.TextStyle, size, x, base, width float64) *geom.Rect {
	var y float64
	switch st.Decoration {
	case model.DecorationUnderline:
		y = base + underlineOffset*size
	case model.DecorationStrike:
		y = base + strikeOffset*size
	default:
		return nil
	}
	if width <= 0 {
		return nil
	}
	th := math.Max(1, size*decorationThick)
	return &geom.Rect{X: x, Y: y - th/2, W: width, H: th}
}
