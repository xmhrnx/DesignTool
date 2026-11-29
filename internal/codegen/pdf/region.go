package pdf

import (
	"designtool/internal/codegen/pdf/content"
	"designtool/internal/codegen/pdf/shape"
	"designtool/internal/codegen/pdf/textlayout"
	"designtool/internal/geom"
)

// region is an area a fill paints: a path, or a block of real text.
type region interface {
	// paint fills the region with the current nonstroking color.
	paint(b *content.Builder) error
	// clips returns operators that each intersect the clip with a part
	// of the region; the parts together make up the region, so painting
	// once per part covers it.
	clips() []func(b *content.Builder) error
}

// pathRegion is a filled outline.
type pathRegion struct {
	path    geom.Path
	evenOdd bool
}

// textRegion is laid out text drawn as text, plus its decoration bars.
type textRegion struct {
	e     *exporter
	block *textlayout.Block
}

// regionOf returns how a shape's interior is painted.
func (e *exporter) regionOf(sh *shape.Shape) region {
	if sh.Text != nil {
		return textRegion{e: e, block: sh.Text}
	}
	return pathRegion{path: sh.Path, evenOdd: sh.EvenOdd}
}

// paint fills the outline.
func (r pathRegion) paint(b *content.Builder) error {
	b.Path(r.path, identity)
	b.Fill(r.evenOdd)
	return nil
}

// clips clips to the outline.
func (r pathRegion) clips() []func(b *content.Builder) error {
	return []func(b *content.Builder) error{func(b *content.Builder) error {
		b.Path(r.path, identity)
		b.Clip(r.evenOdd)
		return nil
	}}
}

// paint shows the text and fills the decoration bars.
func (r textRegion) paint(b *content.Builder) error {
	if err := r.e.showText(b, r.block, content.RenderFill); err != nil {
		return err
	}
	if bars := r.block.Bars(); len(bars) > 0 {
		b.Path(bars, identity)
		b.Fill(false)
	}
	return nil
}

// clips clips to the glyphs, then separately to the bars.
func (r textRegion) clips() []func(b *content.Builder) error {
	out := []func(b *content.Builder) error{func(b *content.Builder) error {
		return r.e.showText(b, r.block, content.RenderClip)
	}}
	if bars := r.block.Bars(); len(bars) > 0 {
		out = append(out, pathRegion{path: bars}.clips()...)
	}
	return out
}
