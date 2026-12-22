//go:build rendercheck

package render

import (
	"image"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/op"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// Opt in on machines with a headless Gio graphics context. Check pixels
// after playback as well as the cache and draw counts tested elsewhere.
func TestScenePixels(t *testing.T) {
	w, err := headless.NewWindow(96, 64)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Release()
	doc := gridDocument(6, 3, model.TypeVector, true)
	page := doc.Pages[0]
	frame := page.Children[0]
	frame.Fills = []model.Paint{model.SolidHex("#ffffff")}
	s := NewScene()
	var ops op.Ops
	img := image.NewRGBA(image.Rect(0, 0, 96, 64))
	draw := func(x float64) {
		t.Helper()
		ops.Reset()
		s.Draw(&ops, doc, page, geom.Translate(-x, 0), geom.R(x, 0, 96, 64), nil)
		if err := w.Frame(&ops); err != nil {
			t.Fatal(err)
		}
		if err := w.Screenshot(img); err != nil {
			t.Fatal(err)
		}
	}
	check := func(x, y int, col model.Color) {
		t.Helper()
		r, g, b, a := col.Bytes()
		got := img.RGBAAt(x, y)
		closeTo := func(a, b uint8) bool { return abs(float64(a)-float64(b)) <= 2 }
		if !closeTo(got.R, r) || !closeTo(got.G, g) || !closeTo(got.B, b) || !closeTo(got.A, a) {
			t.Fatalf("pixel %d,%d = %v, want %v", x, y, got, col.Hex())
		}
	}
	draw(0)
	ink := frame.Children[0].Fills[0].Color
	check(12, 12, ink)
	check(76, 44, ink)
	check(28, 12, model.White)
	draw(32)
	check(44, 44, ink)
	check(76, 44, model.Color{})
	n := frame.Children[5]
	n.Fills[0] = model.SolidHex("#d94831")
	n.Touch(doc.Bump())
	page.Touch(doc.Rev())
	draw(32)
	check(44, 44, n.Fills[0].Color)
	check(12, 44, ink)
	s.Outline = true
	draw(32)
	check(44, 44, model.Color{})
	s.Outline = false
	draw(0)
	check(76, 44, n.Fills[0].Color)
}

// Include submission and synchronous pixel readback in each sample.
func BenchmarkSceneReadback50K(b *testing.B) {
	const width, height = 480, 320
	w, err := headless.NewWindow(width, height)
	if err != nil {
		b.Fatal(err)
	}
	defer w.Release()
	doc := gridDocument(50000, 250, model.TypeRectangle, false)
	s := NewScene()
	var ops op.Ops
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw := func(x float64) {
		ops.Reset()
		s.Draw(&ops, doc, doc.Pages[0], geom.Translate(-x, 0), geom.R(x, 0, width, height), nil)
		if err := w.Frame(&ops); err != nil {
			b.Fatal(err)
		}
		if err := w.Screenshot(img); err != nil {
			b.Fatal(err)
		}
	}
	draw(0)
	var x float64
	for b.Loop() {
		x += 8
		if x > 7500 {
			x = 0
		}
		draw(x)
	}
}
