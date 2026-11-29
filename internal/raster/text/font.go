package text

import (
	"errors"
	"fmt"
	"sync"

	"designtool/internal/geom"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Font is a parsed font with cached glyph indices, advances, kerning and
// outlines. All lengths it returns are in font units; multiply by
// Scale(size) to get pixels. It is safe for concurrent use.
type Font struct {
	sf   *sfnt.Font
	upem float64
	// ascent and descent are positive distances in font units.
	ascent, descent float64

	mu       sync.Mutex
	buf      sfnt.Buffer
	indices  map[rune]sfnt.GlyphIndex
	advances map[sfnt.GlyphIndex]float64
	kerns    map[[2]sfnt.GlyphIndex]float64
	outlines map[sfnt.GlyphIndex]geom.Path
}

// parseFont parses TrueType data and reads its vertical metrics.
func parseFont(data []byte) (*Font, error) {
	sf, err := sfnt.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse font: %w", err)
	}
	f := &Font{
		sf:       sf,
		upem:     float64(sf.UnitsPerEm()),
		indices:  make(map[rune]sfnt.GlyphIndex),
		advances: make(map[sfnt.GlyphIndex]float64),
		kerns:    make(map[[2]sfnt.GlyphIndex]float64),
		outlines: make(map[sfnt.GlyphIndex]geom.Path),
	}
	m, err := sf.Metrics(&f.buf, f.ppem(), font.HintingNone)
	if err != nil {
		return nil, fmt.Errorf("font metrics: %w", err)
	}
	f.ascent, f.descent = float64(m.Ascent)/64, float64(m.Descent)/64
	return f, nil
}

// ppem is the size at which sfnt returns values equal to font units.
func (f *Font) ppem() fixed.Int26_6 { return fixed.Int26_6(f.upem * 64) }

// Scale returns the factor converting font units to pixels at size px.
func (f *Font) Scale(size float64) float64 { return size / f.upem }

// Ascent returns the ascender height in pixels at size px.
func (f *Font) Ascent(size float64) float64 { return f.ascent * f.Scale(size) }

// Descent returns the descender depth (positive) in pixels at size px.
func (f *Font) Descent(size float64) float64 { return f.descent * f.Scale(size) }

// Index returns the glyph for r (0, the missing glyph, if absent).
func (f *Font) Index(r rune) sfnt.GlyphIndex {
	f.mu.Lock()
	defer f.mu.Unlock()
	if gi, ok := f.indices[r]; ok {
		return gi
	}
	gi, err := f.sf.GlyphIndex(&f.buf, r)
	if err != nil {
		gi = 0
	}
	f.indices[r] = gi
	return gi
}

// Advance returns the horizontal advance of glyph gi in font units.
func (f *Font) Advance(gi sfnt.GlyphIndex) float64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	if a, ok := f.advances[gi]; ok {
		return a
	}
	adv, err := f.sf.GlyphAdvance(&f.buf, gi, f.ppem(), font.HintingNone)
	a := float64(adv) / 64
	if err != nil {
		a = f.upem / 2
	}
	f.advances[gi] = a
	return a
}

// Kern returns the kerning adjustment between glyphs a and b in font
// units (0 when the font has none).
func (f *Font) Kern(a, b sfnt.GlyphIndex) float64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := [2]sfnt.GlyphIndex{a, b}
	if k, ok := f.kerns[key]; ok {
		return k
	}
	k, err := f.sf.Kern(&f.buf, a, b, f.ppem(), font.HintingNone)
	v := float64(k) / 64
	if err != nil {
		v = 0
	}
	f.kerns[key] = v
	return v
}

// Outline returns the outline of glyph gi in font units with y pointing
// down and the origin on the baseline. Each contour is closed.
func (f *Font) Outline(gi sfnt.GlyphIndex) (geom.Path, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if p, ok := f.outlines[gi]; ok {
		return p, nil
	}
	segs, err := f.sf.LoadGlyph(&f.buf, gi, f.ppem(), nil)
	if err != nil && !errors.Is(err, sfnt.ErrNotFound) {
		return nil, fmt.Errorf("load glyph %d: %w", gi, err)
	}
	p := make(geom.Path, 0, len(segs)+8)
	pt := func(q fixed.Point26_6) geom.Vec { return geom.Vec{X: float64(q.X) / 64, Y: float64(q.Y) / 64} }
	for _, s := range segs {
		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			if len(p) > 0 {
				p = append(p, geom.Segment{Kind: geom.SegClose})
			}
			p = append(p, geom.Segment{Kind: geom.SegMove, Pts: [3]geom.Vec{pt(s.Args[0])}})
		case sfnt.SegmentOpLineTo:
			p = append(p, geom.Segment{Kind: geom.SegLine, Pts: [3]geom.Vec{pt(s.Args[0])}})
		case sfnt.SegmentOpQuadTo:
			p = append(p, geom.Segment{Kind: geom.SegQuad, Pts: [3]geom.Vec{pt(s.Args[0]), pt(s.Args[1])}})
		case sfnt.SegmentOpCubeTo:
			p = append(p, geom.Segment{Kind: geom.SegCubic, Pts: [3]geom.Vec{pt(s.Args[0]), pt(s.Args[1]), pt(s.Args[2])}})
		}
	}
	if len(p) > 0 {
		p = append(p, geom.Segment{Kind: geom.SegClose})
	}
	f.outlines[gi] = p
	return p, nil
}
