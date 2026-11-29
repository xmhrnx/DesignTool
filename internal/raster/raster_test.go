package raster

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"designtool/internal/model"
	"designtool/internal/raster/text"
)

// debugDir is where RASTER_DEBUG=1 writes the rendered test image.
const debugDir = "/tmp/claude-0/-home-user/1b932e44-91f8-562f-af9d-d7bcaeffcf6f/scratchpad"

// node builds a visible node with a box.
func node(id string, t model.NodeType, x, y, w, h float64) *model.Node {
	return &model.Node{ID: id, Type: t, X: x, Y: y, W: w, H: h}
}

// testPNG returns an encoded 2×2 image: red, green / blue, white.
func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.NRGBA{255, 0, 0, 255})
	img.Set(1, 0, color.NRGBA{0, 255, 0, 255})
	img.Set(0, 1, color.NRGBA{0, 0, 255, 255})
	img.Set(1, 1, color.NRGBA{255, 255, 255, 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// sampleDoc builds the document every pixel assertion refers to.
func sampleDoc(t *testing.T) (*model.Document, *model.Page) {
	doc := model.NewDocument("raster")
	page := doc.Pages[0]

	frame := node("f", model.TypeFrame, 0, 0, 200, 150)
	frame.Fills = []model.Paint{model.Solid(model.White)}
	frame.CornerRadius = 16
	frame.ClipContent = true
	frame.Effects = []model.Effect{model.DropShadow(model.Color{A: 0.5}, 0, 4, 8, 0)}
	child := node("c", model.TypeRectangle, 150, 100, 100, 100)
	child.Fills = []model.Paint{model.SolidHex("#ff0000")}
	frame.Children = []*model.Node{child}

	grad := node("g", model.TypeRectangle, 250, 0, 100, 100)
	grad.Fills = []model.Paint{model.LinearGradient(90, model.Black, model.White)}

	ell := node("e", model.TypeEllipse, 0, 200, 100, 100)
	ell.Fills = []model.Paint{model.SolidHex("#0000ff")}

	rot := node("r", model.TypeRectangle, 150, 200, 100, 20)
	rot.Rotation = 90
	rot.Fills = []model.Paint{model.SolidHex("#00ff00")}

	star := node("s", model.TypeStar, 300, 200, 100, 100)
	star.PointCount, star.InnerRadius = 5, 0.4
	star.Fills = []model.Paint{model.SolidHex("#ffcc00")}
	star.Strokes = []model.Paint{model.Solid(model.Black)}
	star.Stroke = model.Stroke{Weight: 2, Align: model.StrokeOutside, Dashes: []float64{4, 2}}

	txt := node("t", model.TypeText, 0, 320, 0, 0)
	txt.Text = &model.Text{Characters: "Hello", Style: model.TextStyle{FontSize: 32, FontWeight: 700}, AutoResize: model.TextAutoWidth}
	txt.W, txt.H = text.Measurer{}.Measure(txt.Text.Characters, txt.Text.Style, 0)
	txt.Fills = []model.Paint{model.Solid(model.Black)}

	doc.Images = map[string][]byte{"img": testPNG(t)}
	pic := node("i", model.TypeRectangle, 400, 0, 100, 100)
	pic.Fills = []model.Paint{{Type: model.PaintImage, ImageRef: "img", ScaleMode: model.ScaleStretch}}

	group := node("grp", model.TypeGroup, 400, 200, 100, 100)
	half := 0.5
	group.Opacity = &half
	inner := node("gi", model.TypeRectangle, 0, 0, 100, 100)
	inner.Fills = []model.Paint{model.Solid(model.Black)}
	group.Children = []*model.Node{inner}

	vec := node("v", model.TypeVector, 400, 320, 60, 60)
	vec.PathData = "M0 0 H60 V60 H0 Z M20 20 H40 V40 H20 Z"
	vec.EvenOdd = true
	vec.Fills = []model.Paint{model.Solid(model.Black)}

	page.Children = []*model.Node{frame, grad, ell, rot, star, txt, pic, group, vec}
	doc.Reindex()
	return doc, page
}

// rgba returns the straight-alpha color at (x, y).
func rgba(img *image.NRGBA, x, y int) color.NRGBA {
	return img.NRGBAAt(x, y)
}

// near reports whether two channel values are within tol.
func near(a, b uint8, tol int) bool {
	d := int(a) - int(b)
	return d <= tol && d >= -tol
}

func TestRenderPixels(t *testing.T) {
	doc, page := sampleDoc(t)
	img, err := RenderNodes(doc, page.Children, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("RASTER_DEBUG") == "1" {
		data, err := EncodePNG(img)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(debugDir, "raster_test.png"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if b := img.Bounds(); b.Dx() != 500 || b.Dy() < 360 {
		t.Fatalf("bounds %v", b)
	}
	type want struct {
		name string
		x, y int
		ok   func(c color.NRGBA) bool
	}
	isRGB := func(r, g, b uint8) func(color.NRGBA) bool {
		return func(c color.NRGBA) bool {
			return c.A > 250 && near(c.R, r, 8) && near(c.G, g, 8) && near(c.B, b, 8)
		}
	}
	clear := func(c color.NRGBA) bool { return c.A < 10 }
	checks := []want{
		{"frame fill", 50, 50, isRGB(255, 255, 255)},
		{"rounded corner cut", 1, 1, func(c color.NRGBA) bool { return c.A < 128 }},
		{"drop shadow below frame", 100, 153, func(c color.NRGBA) bool { return c.A > 20 && c.A < 200 && c.R < 30 }},
		{"clipped child inside", 190, 140, isRGB(255, 0, 0)},
		{"clipped child outside", 230, 120, func(c color.NRGBA) bool { return c.R < 100 || c.A < 128 }},
		{"gradient left", 255, 50, func(c color.NRGBA) bool { return c.A > 250 && c.R < 30 }},
		{"gradient right", 345, 50, func(c color.NRGBA) bool { return c.A > 250 && c.R > 225 }},
		{"ellipse center", 50, 250, isRGB(0, 0, 255)},
		{"ellipse corner", 3, 203, clear},
		{"rotated rect", 200, 170, isRGB(0, 255, 0)},
		{"rotated away", 160, 210, clear},
		{"star center", 350, 250, isRGB(255, 204, 0)},
		{"star outside", 305, 205, clear},
		{"image top left", 425, 25, isRGB(255, 0, 0)},
		{"image bottom right", 475, 75, isRGB(255, 255, 255)},
		{"group opacity", 450, 250, func(c color.NRGBA) bool { return near(c.A, 128, 3) && c.R < 5 }},
		{"even-odd hole", 430, 350, clear},
		{"even-odd ring", 405, 325, isRGB(0, 0, 0)},
	}
	for _, c := range checks {
		if got := rgba(img, c.x, c.y); !c.ok(got) {
			t.Errorf("%s at (%d,%d): got %v", c.name, c.x, c.y, got)
		}
	}
	dark := 0
	for y := 320; y < 360; y++ {
		for x := 0; x < 100; x++ {
			if c := rgba(img, x, y); c.A > 200 && c.R < 60 {
				dark++
			}
		}
	}
	if dark < 200 {
		t.Errorf("text: only %d dark pixels", dark)
	}
}

func TestRenderPageBackgroundAndScale(t *testing.T) {
	doc, page := sampleDoc(t)
	page.Background = model.MustColor("#336699")
	img, err := RenderPage(doc, page, Options{Scale: 2, Padding: 10})
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 1040 {
		t.Fatalf("width %d, want 1040", b.Dx())
	}
	if c := rgba(img, 2, 2); c != (color.NRGBA{0x33, 0x66, 0x99, 255}) {
		t.Errorf("background %v", c)
	}
	if c := rgba(img, (10+50)*2, (10+250)*2); !(c.B > 250 && c.R < 5) {
		t.Errorf("scaled ellipse center %v", c)
	}
}

func TestMeasurerWraps(t *testing.T) {
	st := model.TextStyle{FontSize: 16}
	w, h := text.Measurer{}.Measure("hello world", st, 0)
	if w <= 0 || h != st.EffectiveLineHeight() {
		t.Fatalf("single line %v x %v", w, h)
	}
	w2, h2 := text.Measurer{}.Measure("hello world", st, w/2+5)
	if h2 != 2*h || w2 > w/2+5 {
		t.Fatalf("wrapped %v x %v (single %v)", w2, h2, w)
	}
}

func TestRenderErrors(t *testing.T) {
	doc := model.NewDocument("e")
	if _, err := RenderNodes(doc, nil, Options{}); err == nil {
		t.Error("want error for no nodes")
	}
	bad := node("b", model.TypeRectangle, 0, 0, 10, 10)
	bad.Fills = []model.Paint{{Type: model.PaintImage, ImageRef: "missing"}}
	if _, err := RenderNodes(doc, []*model.Node{bad}, Options{}); err == nil {
		t.Error("want error for missing image")
	}
}

func TestRenderPerformance(t *testing.T) {
	doc := model.NewDocument("perf")
	page := doc.Pages[0]
	root := node("root", model.TypeFrame, 0, 0, 1000, 1000)
	root.Fills = []model.Paint{model.Solid(model.White)}
	for i := 0; i < 200; i++ {
		x, y := float64(i%14)*70, float64(i/14)*70
		var n *model.Node
		switch i % 4 {
		case 0:
			n = node("n", model.TypeRectangle, x, y, 60, 60)
			n.CornerRadius = 8
			n.Fills = []model.Paint{model.LinearGradient(45, model.Black, model.White)}
		case 1:
			n = node("n", model.TypeEllipse, x, y, 60, 60)
			n.Fills = []model.Paint{model.SolidHex("#3366ff")}
			n.Effects = []model.Effect{model.DropShadow(model.Color{A: 0.3}, 0, 2, 6, 0)}
		case 2:
			n = node("n", model.TypeText, x, y, 60, 60)
			n.Text = &model.Text{Characters: "Label text", Style: model.TextStyle{FontSize: 14}, AutoResize: model.TextAutoHeight}
			n.Fills = []model.Paint{model.Solid(model.Black)}
		default:
			n = node("n", model.TypeStar, x, y, 60, 60)
			n.Rotation = 15
			n.Fills = []model.Paint{model.SolidHex("#ffaa00")}
			n.Strokes = []model.Paint{model.Solid(model.Black)}
			n.Stroke = model.Stroke{Weight: 2, Align: model.StrokeInside}
		}
		root.Children = append(root.Children, n)
	}
	page.Children = []*model.Node{root}
	doc.Reindex()
	start := time.Now()
	img, err := RenderNodes(doc, page.Children, Options{})
	if err != nil {
		t.Fatal(err)
	}
	took := time.Since(start)
	t.Logf("1000x1000, 200 nodes: %v", took)
	if img.Bounds().Dx() != 1000 {
		t.Fatalf("bounds %v", img.Bounds())
	}
	if took > 3*time.Second {
		t.Errorf("render took %v", took)
	}
}
