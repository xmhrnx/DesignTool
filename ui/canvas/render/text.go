package render

import (
	"math"
	"strings"
	"unicode"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/text"
	"golang.org/x/image/math/fixed"

	"designtool/internal/model"
)

// TextEngine shapes text for the canvas and measures it for layout. It
// must be used from the UI goroutine.
type TextEngine struct {
	shaper *text.Shaper
}

// textLine is one shaped line: its glyphs, where it starts and how wide
// it is, in document units.
type textLine struct {
	glyphs []text.Glyph
	origin f32.Point
	width  float32
}

// textLayout is a shaped paragraph.
type textLayout struct {
	lines  []textLine
	width  float64
	height float64
}

// NewTextEngine loads the bundled Go fonts plus the system's fonts, so
// layers styled with an installed family render in it.
func NewTextEngine() *TextEngine {
	return &TextEngine{shaper: text.NewShaper(text.WithCollection(gofont.Collection()))}
}

// fontOf maps a text style to a Gio font; unknown families fall back to
// the Go fonts.
func fontOf(st model.TextStyle) font.Font {
	f := font.Font{Typeface: font.Typeface(strings.TrimSpace(st.FontFamily) + ", Go"), Weight: font.Weight(st.EffectiveWeight() - 400)}
	if st.Italic {
		f.Style = font.Italic
	}
	return f
}

// transformCase applies a text case.
func transformCase(s string, c model.TextCase) string {
	switch c {
	case model.CaseUpper:
		return strings.ToUpper(s)
	case model.CaseLower:
		return strings.ToLower(s)
	case model.CaseTitle:
		prev := ' '
		return strings.Map(func(r rune) rune {
			defer func() { prev = r }()
			if unicode.IsSpace(prev) {
				return unicode.ToTitle(r)
			}
			return r
		}, s)
	}
	return s
}

// layout shapes s; maxWidth 0 means no wrapping.
func (t *TextEngine) layout(s string, st model.TextStyle, maxWidth float64) textLayout {
	size := st.EffectiveSize()
	lh := st.EffectiveLineHeight()
	align := text.Start
	switch st.Align {
	case model.TextCenter:
		align = text.Middle
	case model.TextRight:
		align = text.End
	}
	mw, minW := math.MaxInt32/4, 0
	if maxWidth > 0 {
		// Gio aligns lines within MinWidth.
		mw = int(math.Ceil(maxWidth))
		minW = mw
	}
	t.shaper.LayoutString(text.Parameters{
		Font:       fontOf(st),
		PxPerEm:    fixed.Int26_6(size * 64),
		MaxWidth:   mw,
		MinWidth:   minW,
		Alignment:  align,
		WrapPolicy: text.WrapWords,
		LineHeight: fixed.Int26_6(lh * 64),
	}, transformCase(s, st.Case))
	var out textLayout
	var cur textLine
	for g, ok := t.shaper.NextGlyph(); ok; g, ok = t.shaper.NextGlyph() {
		if len(cur.glyphs) == 0 {
			cur.origin = f32.Pt(float32(g.X)/64, float32(g.Y))
		}
		cur.glyphs = append(cur.glyphs, g)
		end := float32(g.X+g.Advance)/64 - cur.origin.X
		if end > cur.width {
			cur.width = end
		}
		if g.Flags&text.FlagLineBreak != 0 {
			out.lines = append(out.lines, cur)
			cur = textLine{}
		}
	}
	if len(cur.glyphs) > 0 {
		out.lines = append(out.lines, cur)
	}
	if ls := float32(st.LetterSpacing); ls != 0 {
		for i := range out.lines {
			spaceLine(&out.lines[i], ls, st.Align, maxWidth > 0)
		}
	}
	for _, l := range out.lines {
		out.width = math.Max(out.width, float64(l.width))
	}
	out.height = float64(max(1, len(out.lines))) * lh
	if maxWidth > 0 && st.Align != model.TextLeft && st.Align != "" {
		out.width = math.Max(out.width, maxWidth)
	}
	return out
}

// spaceLine adds ls after every glyph but the last of a line, as the
// line was already broken without it, and keeps its alignment.
func spaceLine(l *textLine, ls float32, align model.TextAlign, wrapped bool) {
	n := len(l.glyphs)
	if n < 2 {
		return
	}
	added := ls * float32(n-1)
	shift := float32(0)
	if wrapped {
		switch align {
		case model.TextCenter:
			shift = -added / 2
		case model.TextRight:
			shift = -added
		}
	}
	for k := range l.glyphs {
		l.glyphs[k].X += fixed.Int26_6((shift + ls*float32(k)) * 64)
	}
	l.origin.X += shift
	l.width += added
}

// Measure implements autolayout.Measurer.
func (t *TextEngine) Measure(s string, st model.TextStyle, maxWidth float64) (float64, float64) {
	if s == "" {
		return 1, st.EffectiveLineHeight()
	}
	l := t.layout(s, st, maxWidth)
	return math.Ceil(l.width), l.height
}
