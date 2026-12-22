package raster

import (
	"testing"

	"designtool/internal/geom"
	"designtool/internal/model"
)

func BenchmarkSamplePage10K(b *testing.B) {
	doc := model.NewDocument("large")
	page := doc.Pages[0]
	for i := range 10000 {
		n := node("", model.TypeRectangle, float64(i%100)*500, float64(i/100)*500, 300, 300)
		n.Fills = []model.Paint{model.Solid(model.Black)}
		page.Children = append(page.Children, n)
	}
	b.ReportAllocs()
	for b.Loop() {
		c, err := SamplePage(doc, page, geom.Vec{X: 49501, Y: 49501}, Options{})
		if err != nil || c != model.Black {
			b.Fatalf("unexpected sample %v, %v", c, err)
		}
	}
}

func TestSamplePageMatchesExport(t *testing.T) {
	doc, page := sampleDoc(t)
	bg := model.MustColor("#628dce")
	opts := Options{Background: &bg}
	img, err := RenderPage(doc, page, opts)
	if err != nil {
		t.Fatal(err)
	}
	// Clipped and shadowed frame, gradient, ellipse, rotation, star,
	// image, translucent group, vector and hole.
	for _, xy := range [][2]int{{167, 130}, {209, 130}, {135, 153}, {267, 50}, {349, 90}, {30, 220}, {200, 175}, {316, 244}, {422, 22}, {480, 70}, {421, 240}, {410, 333}, {432, 340}} {
		x, y := xy[0], xy[1]
		got, err := SamplePage(doc, page, geom.Vec{X: float64(x) + .5, Y: float64(y) + .5}, opts)
		if err != nil {
			t.Fatal(err)
		}
		want := img.NRGBAAt(x, y)
		if c := model.RGB(want.R, want.G, want.B).WithAlpha(float64(want.A) / 255); got != c {
			t.Errorf("at %d,%d got %s, want %s", x, y, got.Hex(), c.Hex())
		}
	}
}

func TestSampleOverflowAndOffscreenImages(t *testing.T) {
	doc := model.NewDocument("overflow")
	p := doc.Pages[0]
	parent := node("parent", model.TypeFrame, 100, 200, 10, 10)
	child := node("child", model.TypeRectangle, 500, 500, 20, 20)
	child.Fills = []model.Paint{model.SolidHex("#123456")}
	parent.Children = []*model.Node{child}
	missing := node("image", model.TypeRectangle, -1e8, 0, 20, 20)
	missing.Fills = []model.Paint{{Type: model.PaintImage, ImageRef: "missing"}}
	p.Children = []*model.Node{parent, missing}
	doc.Reindex()
	check := func(want model.Color) {
		t.Helper()
		got, err := SamplePage(doc, p, geom.Vec{X: 601, Y: 701}, Options{Scale: 2})
		if err != nil || got != want {
			t.Fatalf("got %s, %v, want %s", got.Hex(), err, want.Hex())
		}
	}
	check(child.Fills[0].Color)
	parent.ClipContent = true
	check(p.Background)
	parent.ClipContent = false
	child.Hidden = true
	check(p.Background)
	if _, err := SamplePage(doc, p, geom.Vec{X: -1e8 + 5, Y: 5}, Options{}); err == nil {
		t.Fatal("expected missing image error")
	}
}

func TestSampleLargeEffect(t *testing.T) {
	doc := model.NewDocument("zoom")
	n := node("large", model.TypeRectangle, 0, 0, 5000, 5000)
	n.Fills = []model.Paint{model.Solid(model.White)}
	n.Effects = []model.Effect{model.DropShadow(model.Black, 0, 128, 512, 0)}
	p := doc.Pages[0]
	p.Children = []*model.Node{n}
	got, err := SamplePage(doc, p, geom.Vec{X: 2000, Y: 2000}, Options{Scale: 256})
	if err != nil || got != model.White {
		t.Fatalf("sample got %s, %v", got.Hex(), err)
	}
}

func TestSampleZoomedSubpixelAndTransparency(t *testing.T) {
	doc := model.NewDocument("zoom")
	p := doc.Pages[0]
	p.Background = model.Transparent
	// At high zoom this shape occupies an entire device pixel.
	n := node("small", model.TypeRectangle, 1.25, 2.25, .125, .125)
	n.Fills = []model.Paint{model.SolidHex("#2468ac80")}
	distant := node("distant", model.TypeRectangle, 1e6, 1e6, 10, 10)
	distant.Effects = []model.Effect{model.DropShadow(model.Black, 0, 20, 512, 0)}
	p.Children = []*model.Node{n, distant}
	c, err := SamplePage(doc, p, n.Bounds().Center(), Options{Scale: 16})
	if err != nil || c != n.Fills[0].Color {
		t.Fatalf("sample got %s, %v", c.Hex(), err)
	}
}
