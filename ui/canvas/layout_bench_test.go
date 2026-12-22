package canvas

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2/ui/elements"

	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/model"
)

// Includes overlay layout, input routing and Gio operation generation.
// This does not submit a frame to the GPU.
func BenchmarkCanvasPan50K(b *testing.B) {
	doc := model.NewDocument("Canvas pan")
	page := doc.Pages[0]
	ink := model.SolidHex("#205ab0")
	for i := range 50000 {
		page.Children = append(page.Children, &model.Node{ID: doc.NewID("node"), Type: model.TypeRectangle, X: float64(i%250) * 32, Y: float64(i/250) * 32, W: 24, H: 24, Fills: []model.Paint{ink}})
	}
	doc.Reindex()
	c := New(editor.New(doc))
	c.placed, c.pageShown = true, page.ID
	var router input.Router
	var ops op.Ops
	frame := func(x float64) {
		ops.Reset()
		gtx := layout.Context{Ops: &ops, Source: router.Source(), Constraints: layout.Exact(image.Pt(1280, 720)), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now()}
		c.vp.Pan = geom.Vec{X: -x}
		elements.BeginFrame()
		c.Layout(gtx)
		elements.EndFrame()
		router.Frame(&ops)
	}
	frame(0)
	var x float64
	for b.Loop() {
		x += 8
		if x > 6600 {
			x = 0
		}
		frame(x)
	}
	if c.Stats().Drawn < 900 {
		b.Fatal("viewport did not render the grid")
	}
}
