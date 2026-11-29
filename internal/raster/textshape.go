package raster

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/raster/text"
)

// Decoration placement as fractions of the font size.
const (
	underlineOffset = 0.12
	strikeOffset    = -0.28
	decorationThick = 1.0 / 14
)

// textShape lays out a text node and returns its glyph outlines (plus
// underline or strikethrough bars) in box coordinates.
func textShape(n *model.Node) (*shape, error) {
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
	scale := l.Font.Scale(l.Size)
	glyphM := geom.Scale(scale, scale)
	sh := &shape{closed: true}
	for i, ln := range l.Lines {
		x0, perSpace := l.LineOffset(i, n.W)
		base := top + l.Baseline(i)
		spaces := 0
		for _, g := range ln.Glyphs {
			if g.Space {
				spaces++
				continue
			}
			outline, err := l.Font.Outline(g.Index)
			if err != nil {
				return nil, err
			}
			if len(outline) == 0 {
				continue
			}
			x := x0 + g.X + perSpace*float64(spaces)
			sh.parts = append(sh.parts, part{path: outline, m: geom.Translate(x, base).Mul(glyphM)})
		}
		width := ln.Width
		if perSpace > 0 {
			width = n.W - x0
		}
		sh.parts = appendDecoration(sh.parts, t.Style, l.Size, x0, base, width)
	}
	return sh, nil
}

// appendDecoration adds an underline or strikethrough bar for one line.
func appendDecoration(parts []part, st model.TextStyle, size, x, base, width float64) []part {
	var y float64
	switch st.Decoration {
	case model.DecorationUnderline:
		y = base + underlineOffset*size
	case model.DecorationStrike:
		y = base + strikeOffset*size
	default:
		return parts
	}
	if width <= 0 {
		return parts
	}
	th := math.Max(1, size*decorationThick)
	bar := geom.RoundRectPath(geom.Rect{X: x, Y: y - th/2, W: width, H: th}, [4]float64{})
	return append(parts, part{path: bar, m: geom.Identity})
}
