package pdf

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"designtool/internal/model"
	"designtool/internal/raster/text"
)

// Image references used by the sample document.
const (
	pngRef  = "img:png"
	jpegRef = "img:jpeg"
)

// Texts shown by the sample document.
const (
	titleText = "Hello PDF"
	bodyText  = "Vector export with real, selectable text that wraps"
)

// sampleDocument builds a document exercising the exporter: a clipping
// frame with a gradient, rounded corners and a shadow; text in two
// weights; a stroked ellipse; image fills; a clipped child; a rotated
// semi-transparent rectangle; and a hidden layer.
func sampleDocument(t *testing.T) (*model.Document, []*model.Node) {
	t.Helper()
	doc := model.NewDocument("PDF sample")
	doc.Images = map[string][]byte{pngRef: samplePNG(t), jpegRef: sampleJPEG(t)}
	title := textNode("node:title", titleText, 28, 700, model.TextAutoWidth, 0)
	title.X, title.Y = 24, 20
	body := textNode("node:body", bodyText, 14, 400, model.TextAutoHeight, 180)
	body.X, body.Y = 24, 64
	body.Text.Style.Decoration = model.DecorationUnderline
	body.Text.Style.LetterSpacing = 0.5
	ellipse := &model.Node{
		ID: "node:ellipse", Type: model.TypeEllipse, X: 230, Y: 30, W: 80, H: 60,
		Fills:   []model.Paint{model.SolidHex("#ffcc00")},
		Strokes: []model.Paint{model.SolidHex("#333333")},
		Stroke:  model.Stroke{Weight: 3, Align: model.StrokeOutside, Dashes: []float64{6, 3}, Cap: model.CapRound},
	}
	photo := &model.Node{
		ID: "node:photo", Type: model.TypeRectangle, X: 24, Y: 150, W: 120, H: 80, CornerRadius: 8,
		Fills:   []model.Paint{{Type: model.PaintImage, ImageRef: pngRef, ScaleMode: model.ScaleFill}},
		Strokes: []model.Paint{model.SolidHex("#ffffff")},
		Stroke:  model.Stroke{Weight: 2, Align: model.StrokeInside},
	}
	jpegFit := &model.Node{
		ID: "node:jpeg", Type: model.TypeRectangle, X: 160, Y: 150, W: 60, H: 80,
		Fills: []model.Paint{model.SolidHex("#00000022"), {Type: model.PaintImage, ImageRef: jpegRef, ScaleMode: model.ScaleFit}},
	}
	tiles := &model.Node{
		ID: "node:tiles", Type: model.TypeStar, X: 230, Y: 150, W: 70, H: 70, PointCount: 5,
		Fills: []model.Paint{{Type: model.PaintImage, ImageRef: pngRef, ScaleMode: model.ScaleTile}},
	}
	overflow := &model.Node{
		ID: "node:overflow", Type: model.TypeRectangle, X: 340, Y: 200, W: 120, H: 120,
		Fills: []model.Paint{model.SolidHex("#22aa66")},
	}
	rotated := &model.Node{
		ID: "node:rotated", Type: model.TypeRectangle, X: 300, Y: 90, W: 60, H: 40, Rotation: 30,
		Fills: []model.Paint{{Type: model.PaintRadial, Stops: []model.ColorStop{
			{Position: 0, Color: model.MustColor("#ffffff")},
			{Position: 0.6, Color: model.MustColor("#66ccff")},
			{Position: 1, Color: model.MustColor("#003366")},
		}}},
	}
	rotated.SetOpacity(0.7)
	hidden := &model.Node{ID: "node:hidden", Type: model.TypeRectangle, W: 400, H: 300, Hidden: true,
		Fills: []model.Paint{model.SolidHex("#ff0000")}}
	card := &model.Node{
		ID: "node:card", Type: model.TypeFrame, Name: "Card", X: 40, Y: 40, W: 400, H: 280,
		CornerRadius: 20, ClipContent: true,
		Fills: []model.Paint{{Type: model.PaintLinear, Angle: 135, Stops: []model.ColorStop{
			{Position: 0, Color: model.MustColor("#ffe0f0")},
			{Position: 0.5, Color: model.MustColor("#e0e8ff")},
			{Position: 1, Color: model.MustColor("#c0f0e080")},
		}}},
		Effects:  []model.Effect{model.DropShadow(model.MustColor("#00000055"), 0, 8, 24, 2)},
		Children: []*model.Node{title, body, ellipse, photo, jpegFit, tiles, overflow, rotated, hidden},
	}
	badge := &model.Node{
		ID: "node:badge", Type: model.TypeRectangle, Name: "Badge", X: 500, Y: 60, W: 80, H: 80, Rotation: 15,
		Fills: []model.Paint{model.SolidHex("#3366ff")},
	}
	doc.Pages[0].Children = []*model.Node{card, badge}
	doc.Reindex()
	return doc, []*model.Node{card, badge}
}

// textNode builds a text layer.
func textNode(id, chars string, size float64, weight int, resize model.TextAutoResize, w float64) *model.Node {
	st := model.DefaultTextStyle()
	st.FontSize, st.FontWeight = size, weight
	if resize == model.TextAutoWidth {
		w, _ = text.Measurer{}.Measure(chars, st, 0)
	}
	return &model.Node{
		ID: id, Type: model.TypeText, W: w, H: size * 1.25,
		Fills: []model.Paint{model.SolidHex("#1a1a2e")},
		Text:  &model.Text{Characters: chars, Style: st, AutoResize: resize},
	}
}

// samplePNG returns a small PNG with a transparent corner.
func samplePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 16, 12))
	for y := 0; y < 12; y++ {
		for x := 0; x < 16; x++ {
			a := uint8(255)
			if x+y < 6 {
				a = 0
			}
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 16), G: uint8(y * 20), B: 180, A: a})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

// sampleJPEG returns a small JPEG.
func sampleJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 20, 30))
	for y := 0; y < 30; y++ {
		for x := 0; x < 20; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: uint8(y * 8), B: uint8(x * 12), A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return buf.Bytes()
}
