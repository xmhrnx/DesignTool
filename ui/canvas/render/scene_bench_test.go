package render

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"testing"

	"gioui.org/op"

	"designtool/internal/geom"
	"designtool/internal/model"
)

func gridDocument(count, cols int, kind model.NodeType, nested bool) *model.Document {
	doc := model.NewDocument("grid")
	page := doc.Pages[0]
	layers := make([]*model.Node, count)
	ink := model.SolidHex("#3c5de3")
	for i := range layers {
		n := &model.Node{ID: doc.NewID("node"), Type: kind, X: float64(i%cols) * 32, Y: float64(i/cols) * 32, W: 24, H: 24, Fills: []model.Paint{ink}}
		if kind == model.TypeVector {
			n.PathData = "M0 0L24 0L18 12L24 24L0 24Z"
		}
		layers[i] = n
	}
	page.Children = layers
	if nested {
		page.Children = []*model.Node{{ID: doc.NewID("frame"), Type: model.TypeFrame, W: float64(cols) * 32, H: float64((count+cols-1)/cols) * 32, ClipContent: true, Children: layers}}
	}
	doc.Reindex()
	return doc
}

// These benchmarks measure Gio operation generation on the CPU, excluding GPU submission.
func BenchmarkScenePan50k(b *testing.B) {
	doc := gridDocument(50000, 250, model.TypeRectangle, false)
	s := NewScene()
	var ops op.Ops
	s.Draw(&ops, doc, doc.Pages[0], geom.Identity, geom.Rect{W: 480, H: 320}, nil)
	var x float64
	for b.Loop() {
		ops.Reset()
		x += 8
		if x > 7500 {
			x = 0
		}
		s.Draw(&ops, doc, doc.Pages[0], geom.Translate(-x, 0), geom.Rect{X: x, W: 480, H: 320}, nil)
	}
}

func BenchmarkSceneEdit(b *testing.B) {
	for _, kind := range []model.NodeType{model.TypeRectangle, model.TypeVector} {
		b.Run(string(kind), func(b *testing.B) {
			doc := gridDocument(4000, 80, kind, true)
			page := doc.Pages[0]
			n := page.Children[0].Children[0]
			s := NewScene()
			var ops op.Ops
			s.Draw(&ops, doc, page, geom.Identity, geom.Rect{W: 2560, H: 1600}, nil)
			for b.Loop() {
				ops.Reset()
				n.X = 1 - n.X
				n.Touch(doc.Bump())
				page.Touch(doc.Rev())
				s.Draw(&ops, doc, page, geom.Identity, geom.Rect{W: 2560, H: 1600}, nil)
			}
		})
	}
}

func imageDocument(t testing.TB, count int) *model.Document {
	t.Helper()
	doc := gridDocument(count, count, model.TypeRectangle, false)
	doc.Images = make(map[string][]byte)
	img := image.NewRGBA(image.Rect(0, 0, 512, 512))
	for i, n := range doc.Pages[0].Children {
		img.SetRGBA(0, 0, color.RGBA{R: uint8(i), A: 255})
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		doc.Images[n.ID] = buf.Bytes()
		n.Fills = []model.Paint{{Type: model.PaintImage, ImageRef: n.ID}}
	}
	return doc
}

func heapBytes() int64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int64(m.HeapAlloc)
}

// Use -v to inspect retained heap after traversing 80 MiB of decoded images.
// Keep the document alive throughout so the delta excludes the encoded assets.
func TestSceneImageTraversal(t *testing.T) {
	if testing.Short() {
		t.Skip("image traversal")
	}
	doc := imageDocument(t, 80)
	page := doc.Pages[0]
	s := NewScene()
	var ops op.Ops
	start := heapBytes()
	for i := range 600 {
		ops.Reset()
		x := page.Children[min(i, len(page.Children)-1)].X
		drawn, _ := s.Draw(&ops, doc, page, geom.Translate(-x, 0), geom.Rect{X: x, W: 24, H: 24}, nil)
		if drawn != 1 {
			t.Fatalf("frame %d drew %d images", i, drawn)
		}
	}
	t.Logf("retained heap %.2f MiB, %d recordings", float64(heapBytes()-start)/(1<<20), len(s.entries))
	runtime.KeepAlive(s)
	runtime.KeepAlive(doc)
}
