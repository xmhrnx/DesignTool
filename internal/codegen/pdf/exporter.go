package pdf

import (
	"designtool/internal/codegen/pdf/content"
	"designtool/internal/codegen/pdf/fonts"
	"designtool/internal/codegen/pdf/writer"
	"designtool/internal/model"
)

// exporter holds the state of one export.
type exporter struct {
	doc    *model.Document
	w      *writer.Writer
	res    *resources
	fonts  *fonts.Set
	images map[string]*imageXObject
}

// newExporter prepares an export of doc.
func newExporter(doc *model.Document) *exporter {
	w := writer.New()
	return &exporter{
		doc:    doc,
		w:      w,
		res:    newResources(w),
		fonts:  fonts.NewSet(),
		images: make(map[string]*imageXObject),
	}
}

// alpha applies constant fill and stroke opacity when below 1.
func (e *exporter) alpha(b *content.Builder, a float64) {
	a = clamp01(a)
	if a >= 1 {
		return
	}
	b.ExtGState(e.res.extGState(extKey{fillAlpha: a, strokeAlpha: a}))
}

// clamp01 limits v to [0, 1].
func clamp01(v float64) float64 { return max(0, min(1, v)) }
