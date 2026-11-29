package pdf

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"designtool/internal/model"
)

// extrasDocument builds layers covering the paths the main sample does
// not: gradient and image text, gradient and image strokes, justified
// italic text, blend modes, a shadowed group, lines and vectors.
func extrasDocument(t *testing.T) (*model.Document, []*model.Node) {
	t.Helper()
	doc := model.NewDocument("extras")
	doc.Images = map[string][]byte{pngRef: samplePNG(t)}
	fade := model.LinearGradient(90, model.MustColor("#ff0080"), model.MustColor("#0080ff00"))
	gradText := textNode("node:gt", "Gradient text", 32, 500, model.TextAutoWidth, 0)
	gradText.X, gradText.Y = 10, 10
	gradText.Fills = []model.Paint{fade}
	imgText := textNode("node:it", "IMAGE", 40, 800, model.TextAutoWidth, 0)
	imgText.X, imgText.Y = 260, 10
	imgText.Text.Style.Decoration = model.DecorationStrike
	imgText.Fills = []model.Paint{{Type: model.PaintImage, ImageRef: pngRef, ScaleMode: model.ScaleStretch}}
	just := textNode("node:jt", "justified italic text set in a narrow box\ntitle case", 13, 400, model.TextFixed, 160)
	just.X, just.Y, just.H = 10, 70, 80
	just.Text.Style.Italic, just.Text.Style.Align = true, model.TextJustify
	just.Text.Style.Case, just.Text.Style.VAlign = model.CaseTitle, model.TextMiddle
	ring := &model.Node{ID: "node:ring", Type: model.TypeEllipse, X: 200, Y: 70, W: 70, H: 70,
		Strokes: []model.Paint{fade}, Stroke: model.Stroke{Weight: 8, Align: model.StrokeInside}}
	frameStroke := &model.Node{ID: "node:fs", Type: model.TypeRectangle, X: 290, Y: 70, W: 70, H: 70, CornerRadius: 10,
		Strokes: []model.Paint{{Type: model.PaintImage, ImageRef: pngRef, ScaleMode: model.ScaleFill}},
		Stroke:  model.Stroke{Weight: 6, Join: model.JoinRound}}
	multiply := &model.Node{ID: "node:mul", Type: model.TypeRectangle, X: 230, Y: 100, W: 100, H: 30,
		BlendMode: model.BlendMultiply, Fills: []model.Paint{model.SolidHex("#ffcc0099")}}
	line := &model.Node{ID: "node:line", Type: model.TypeLine, X: 10, Y: 170, W: 150, H: 0,
		Strokes: []model.Paint{model.SolidHex("#333333")}, Stroke: model.Stroke{Weight: 4, Cap: model.CapRound, Dashes: []float64{0, 8}}}
	vector := &model.Node{ID: "node:vec", Type: model.TypeVector, X: 180, Y: 160, W: 60, H: 40,
		PathData: "M0 40 Q30 -20 60 40 Z M20 30 L40 30 L30 20 Z", EvenOdd: true,
		Fills: []model.Paint{model.SolidHex("#8844cc")}}
	dot := &model.Node{ID: "node:dot", Type: model.TypeEllipse, X: 0, Y: 0, W: 20, H: 20, Fills: []model.Paint{model.SolidHex("#22aa66")}}
	dot2 := &model.Node{ID: "node:dot2", Type: model.TypeEllipse, X: 25, Y: 5, W: 20, H: 20, Fills: []model.Paint{model.SolidHex("#2266aa")}}
	group := &model.Node{ID: "node:grp", Type: model.TypeGroup, X: 270, Y: 165, W: 45, H: 25,
		Effects: []model.Effect{model.DropShadow(model.MustColor("#00000080"), 3, 3, 4, 0)}, Children: []*model.Node{dot, dot2}}
	group.SetOpacity(0.8)
	root := &model.Node{ID: "node:root", Type: model.TypeFrame, W: 380, H: 210,
		Fills:    []model.Paint{model.SolidHex("#f4f4f8")},
		Children: []*model.Node{gradText, imgText, just, ring, frameStroke, multiply, line, vector, group}}
	doc.Pages[0].Children = []*model.Node{root}
	doc.Reindex()
	return doc, []*model.Node{root}
}

func TestGenerateExtras(t *testing.T) {
	doc, nodes := extrasDocument(t)
	data, err := Generate(doc, nodes, Options{Scale: 1.5})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if os.Getenv("RENDER_DEBUG") == "1" {
		path := filepath.Join(filepath.Dir(debugPath), "sample-extras.pdf")
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatalf("write debug pdf: %v", err)
		}
		writeDebugRaster(t, "sample-extras", doc, nodes)
	}
	f := parsePDF(t, data)
	text := strings.Join(strings.Fields(extractText(t, f)), " ")
	for _, want := range []string{"Gradient text", "IMAGE", "Justified Italic Text Set In A Narrow Box Title Case"} {
		if !strings.Contains(text, want) {
			t.Errorf("text %q not extractable; got %q", want, text)
		}
	}
	if len(f.withDict("/BM /Multiply")) != 1 {
		t.Error("multiply blend mode not written")
	}
	if n := len(f.withDict("/Subtype /Type0")); n != 3 {
		t.Errorf("want 3 fonts (medium, bold, italic), got %d", n)
	}
}
