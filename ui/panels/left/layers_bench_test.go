package left

import (
	"image"
	"strconv"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2/ui/elements"

	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/ui/session"
)

func layerFixture(count int) *editor.Editor {
	d := model.NewDocument("Many layers")
	p := d.Pages[0]
	for i := range count {
		p.Children = append(p.Children, &model.Node{ID: d.NewID("node"), Type: model.TypeRectangle, Name: "Rectangle " + strconv.Itoa(i)})
	}
	d.Reindex()
	return editor.New(d)
}

type layerWindow struct {
	r   input.Router
	ops op.Ops
}

func (w *layerWindow) frame(tree layout.Widget) {
	w.ops.Reset()
	gtx := layout.Context{Ops: &w.ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(), Source: w.r.Source(), Constraints: layout.Exact(image.Pt(248, 560))}
	elements.BeginFrame()
	tree(gtx)
	elements.EndFrame()
	w.r.Frame(&w.ops)
}

func BenchmarkLayersTree10K(b *testing.B) {
	tree := NewLayersTree(&session.Session{Editor: layerFixture(10000)}, nil)
	var w layerWindow
	w.frame(tree.Layout)
	b.ReportAllocs()
	for b.Loop() {
		w.frame(tree.Layout)
	}
}

func BenchmarkLayerSearchEdit50K(b *testing.B) {
	d := layerFixture(50000).Doc
	p := d.Pages[0]
	var m layerMatches
	m.update(p, "rectangle 2", "")
	b.ReportAllocs()
	for b.Loop() {
		n := p.Children[0]
		n.X++
		n.Touch(d.Bump())
		p.Touch(d.Rev())
		m.update(p, "rectangle 2", "")
	}
}

func BenchmarkLayerSearch50K(b *testing.B) {
	p := layerFixture(50000).Page()
	var m layerMatches
	m.update(p, "", "")
	q := []string{"rectangle 1", "rectangle 12"}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		m.update(p, q[i], "")
		i ^= 1
	}
}
