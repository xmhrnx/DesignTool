package text

import (
	"strings"
	"unicode"

	"designtool/internal/model"

	"golang.org/x/image/font/sfnt"
)

// wrapSlack tolerates rounding when comparing widths to the wrap width.
const wrapSlack = 0.01

// Layout is text broken into lines in one font and size.
type Layout struct {
	// Font and Size are the face the text is set in.
	Font *Font
	Size float64
	// Lines holds the lines from top to bottom.
	Lines []Line
	// LineHeight is the distance between baselines in pixels.
	LineHeight float64
	// Width is the widest line; Height is len(Lines)*LineHeight.
	Width, Height float64
	// Style is the style the text was laid out with.
	Style model.TextStyle
}

// shaped is one glyph of a paragraph before line breaking.
type shaped struct {
	gi    sfnt.GlyphIndex
	adv   float64
	space bool
}

// New lays out s in style st, wrapping at maxWidth pixels (0 disables
// wrapping). Newlines always start a new line.
func New(s string, st model.TextStyle, maxWidth float64) (*Layout, error) {
	f, err := FontFor(st.EffectiveWeight(), st.Italic)
	if err != nil {
		return nil, err
	}
	l := &Layout{Font: f, Size: st.EffectiveSize(), LineHeight: st.EffectiveLineHeight(), Style: st}
	var buf []shaped
	for _, para := range strings.Split(ApplyCase(s, st.Case), "\n") {
		buf = l.shape(strings.TrimSuffix(para, "\r"), buf[:0])
		l.breakLines(buf, maxWidth)
	}
	for _, ln := range l.Lines {
		l.Width = max(l.Width, ln.Width)
	}
	l.Height = float64(len(l.Lines)) * l.LineHeight
	return l, nil
}

// shape converts a paragraph to glyphs with advances that include
// kerning and letter spacing.
func (l *Layout) shape(para string, out []shaped) []shaped {
	scale := l.Font.Scale(l.Size)
	for _, r := range para {
		if r == '\t' {
			r = ' '
		}
		gi := l.Font.Index(r)
		if n := len(out); n > 0 {
			out[n-1].adv += l.Font.Kern(out[n-1].gi, gi) * scale
		}
		out = append(out, shaped{gi: gi, adv: l.Font.Advance(gi)*scale + l.Style.LetterSpacing, space: unicode.IsSpace(r)})
	}
	return out
}

// breakLines greedily fills lines word by word, splitting words that are
// wider than the wrap width on their own.
func (l *Layout) breakLines(g []shaped, maxWidth float64) {
	wrap := maxWidth > 0
	limit := maxWidth + wrapSlack
	start, pen, width, content := 0, 0.0, 0.0, false
	emit := func(end int, last bool) {
		ln := Line{Width: width, Last: last, Glyphs: make([]Glyph, 0, end-start)}
		x := 0.0
		for _, s := range g[start:end] {
			ln.Glyphs = append(ln.Glyphs, Glyph{Index: s.gi, X: x, Space: s.space})
			x += s.adv
		}
		l.Lines = append(l.Lines, ln)
		start, pen, width, content = end, 0, 0, false
	}
	for i := 0; i < len(g); {
		j := i
		ww := 0.0
		for j < len(g) && !g[j].space {
			ww += g[j].adv
			j++
		}
		if wrap && content && pen+ww > limit {
			emit(i, false)
		}
		if wrap && !content && ww > limit {
			for k := i; k < j; k++ {
				if content && pen+g[k].adv > limit {
					emit(k, false)
				}
				pen += g[k].adv
				width, content = pen, true
			}
		} else if j > i {
			pen += ww
			width, content = pen, true
		}
		for j < len(g) && g[j].space {
			pen += g[j].adv
			j++
		}
		i = j
	}
	emit(len(g), true)
}

// Baseline returns the baseline of line i measured from the top of the
// text block: the font's ascent+descent is centered in the line height.
func (l *Layout) Baseline(i int) float64 {
	asc, desc := l.Font.Ascent(l.Size), l.Font.Descent(l.Size)
	return float64(i)*l.LineHeight + (l.LineHeight-(asc+desc))/2 + asc
}

// LineOffset returns, for line i in a box boxW wide, the x of the line
// start and the extra width given to each space when justifying.
func (l *Layout) LineOffset(i int, boxW float64) (x, perSpace float64) {
	ln := l.Lines[i]
	free := boxW - ln.Width
	switch l.Style.Align {
	case model.TextCenter:
		return free / 2, 0
	case model.TextRight:
		return free, 0
	case model.TextJustify:
		if ln.Last || free <= 0 {
			return 0, 0
		}
		spaces := 0
		for _, g := range ln.Glyphs {
			if g.Space && g.X < ln.Width {
				spaces++
			}
		}
		if spaces == 0 {
			return 0, 0
		}
		return 0, free / float64(spaces)
	}
	return 0, 0
}
