package sketch

import (
	"crypto/sha1"
	"encoding/hex"
	"math"
	"strings"
	"testing"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// importFixture imports the test file and indexes its layers by Sketch ID.
func importFixture(t *testing.T) (*Result, map[string]*model.Node) {
	t.Helper()
	res, err := Import(buildSketch(t, fixtureFiles()))
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]*model.Node{}
	for _, p := range res.Doc.Pages {
		model.WalkAll(p.Children, func(n *model.Node) bool {
			if n.SourceID == "" {
				byID[n.Data["sketchId"]] = n
			}
			return true
		})
	}
	return res, byID
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestImportStructure(t *testing.T) {
	res, nodes := importFixture(t)
	doc := res.Doc
	if len(doc.Pages) != 1 || doc.Pages[0].Name != "Home" || len(doc.Pages[0].Children) != 2 {
		t.Fatalf("pages = %+v", doc.Pages)
	}
	ab := nodes["A1"]
	if ab.Type != model.TypeFrame || !ab.ClipContent || len(ab.Fills) != 1 || ab.Fills[0].Color != model.White {
		t.Errorf("artboard = %+v", ab)
	}
	if len(ab.Children) != 8 {
		t.Errorf("artboard has %d children, want 8", len(ab.Children))
	}
	if doc.Node(ab.ID) != ab || doc.Node(nodes["R1"].ID).Parent() != ab {
		t.Error("document index or parent links not built")
	}
	if g := nodes["G1"]; g.Type != model.TypeGroup || len(g.Children) != 1 {
		t.Errorf("group = %+v", g)
	}
	st := nodes["G2"]
	if st.Type != model.TypeFrame || st.Layout == nil || st.Layout.Mode != model.LayoutVertical || st.Layout.Gap != 8 ||
		st.Layout.PrimaryAlign != model.AlignSpaceBetween || st.Layout.CounterAlign != model.AlignCenter ||
		st.Layout.Padding != (model.Padding{Top: 6, Bottom: 6, Left: 4, Right: 4}) {
		t.Errorf("stack group = %+v layout %+v", st, st.Layout)
	}
}

func TestImportRectangle(t *testing.T) {
	res, nodes := importFixture(t)
	r := nodes["R1"]
	if r.Type != model.TypeRectangle || r.X != 20 || r.Y != 40 || r.W != 200 || r.H != 100 || r.CornerRadius != 8 {
		t.Fatalf("rectangle = %+v", r)
	}
	if len(r.Fills) != 1 || r.Fills[0].Type != model.PaintLinear || r.Fills[0].Angle != 180 || len(r.Fills[0].Stops) != 2 ||
		r.Fills[0].Stops[0].Color != (model.Color{R: 1, A: 1}) {
		t.Errorf("fills = %+v", r.Fills)
	}
	want := model.Effect{Type: model.EffectDropShadow, Color: model.Color{A: 0.25}, OffsetY: 2, Radius: 4, Spread: 1}
	if len(r.Effects) != 1 || r.Effects[0] != want {
		t.Errorf("effects = %+v, want one %+v", r.Effects, want)
	}
	if len(r.Strokes) != 1 || r.Stroke.Weight != 2 || r.Stroke.Align != model.StrokeInside ||
		r.Stroke.Cap != model.CapRound || r.Stroke.Join != model.JoinBevel || len(r.Stroke.Dashes) != 2 {
		t.Errorf("stroke = %+v %+v", r.Strokes, r.Stroke)
	}
	if r.Constraints != (model.Constraints{H: model.ConstraintStart, V: model.ConstraintCenter}) {
		t.Errorf("constraints = %+v", r.Constraints)
	}
	fs := res.Doc.Style(r.FillStyleID)
	if fs == nil || fs.Name != "Brand fill" || fs.Type != model.StyleFill || len(fs.Paints) != 1 {
		t.Errorf("fill style = %+v", fs)
	}
}

func TestImportOval(t *testing.T) {
	_, nodes := importFixture(t)
	o := nodes["O1"]
	if o.Type != model.TypeEllipse || o.Rotation != -30 || !o.FlipX || o.EffectiveOpacity() != 0.5 || o.BlendMode != model.BlendMultiply {
		t.Errorf("oval = %+v", o)
	}
	if len(o.Effects) != 1 || o.Effects[0].Type != model.EffectBackgroundBlur || o.Effects[0].Radius != 3 {
		t.Errorf("oval effects = %+v", o.Effects)
	}
}

func TestImportText(t *testing.T) {
	res, nodes := importFixture(t)
	n := nodes["T1"]
	if n.Type != model.TypeText || n.Text == nil {
		t.Fatalf("text = %+v", n)
	}
	s := n.Text.Style
	if n.Text.Characters != "Hello" || s.FontFamily != "Inter" || s.FontWeight != 600 || s.FontSize != 20 ||
		s.Align != model.TextCenter || s.LetterSpacing != 0.5 || s.LineHeight != 24 ||
		s.Decoration != model.DecorationUnderline || n.Text.AutoResize != model.TextAutoHeight {
		t.Errorf("text = %+v", n.Text)
	}
	if len(n.Fills) != 1 || n.Fills[0].Color != (model.Color{R: 0.1, G: 0.2, B: 0.3, A: 1}) {
		t.Errorf("text fills = %+v", n.Fills)
	}
	if ts := res.Doc.Style(n.Text.StyleID); ts == nil || ts.Type != model.StyleText || ts.Text.FontWeight != 600 {
		t.Errorf("text style = %+v", ts)
	}
}

func TestImportVectors(t *testing.T) {
	res, nodes := importFixture(t)
	p := nodes["P1"]
	if p.Type != model.TypeVector || p.PathData != "M0 50 C25 0 75 0 100 50" {
		t.Errorf("shape path = %q (%s)", p.PathData, p.Type)
	}
	if p.Stroke.Align != model.StrokeCenter || p.Stroke.Weight != 3 {
		t.Errorf("shape path stroke = %+v", p.Stroke)
	}
	sg := nodes["SG1"]
	if sg.Type != model.TypeVector || !sg.EvenOdd || len(sg.Children) != 0 {
		t.Fatalf("shape group = %+v", sg)
	}
	path, err := geom.ParsePath(sg.PathData)
	if err != nil {
		t.Fatal(err)
	}
	if b := path.Bounds(); !near(b.W, 40) || !near(b.H, 40) || strings.Count(sg.PathData, "M") != 2 {
		t.Errorf("shape group path %q bounds %+v", sg.PathData, b)
	}
	found := false
	for _, w := range res.Warnings {
		found = found || strings.Contains(w, "subtract")
	}
	if !found {
		t.Errorf("no warning about the subtract operation in %q", res.Warnings)
	}
}

func TestImportSymbols(t *testing.T) {
	res, nodes := importFixture(t)
	m, inst := nodes["M1"], nodes["I1"]
	if m.Type != model.TypeComponent || m.Data["sketchSymbolId"] != "SYM1" {
		t.Fatalf("master = %+v", m)
	}
	if inst.Type != model.TypeInstance || inst.ComponentID != m.ID || len(inst.Children) != 1 {
		t.Fatalf("instance = %+v", inst)
	}
	if len(inst.Fills) != 1 || inst.Fills[0].Color != model.Black {
		t.Errorf("instance fills = %+v, want the master's background", inst.Fills)
	}
	label, src := inst.Children[0], m.Children[0]
	if label.SourceID != src.ID || label.ID != inst.ID+"/"+src.ID || res.Doc.Node(label.ID) != label {
		t.Errorf("instance child = %+v", label)
	}
	if label.Text.Characters != "Buy" || !label.IsOverridden("text") || src.Text.Characters != "Click" {
		t.Errorf("override: instance %q, master %q", label.Text.Characters, src.Text.Characters)
	}
	if src.Text.Style.FontFamily != "Helvetica" || src.Text.Style.FontWeight != 700 || src.Text.AutoResize != model.TextAutoWidth {
		t.Errorf("master label style = %+v", src.Text)
	}
	found := false
	for _, w := range res.Warnings {
		found = found || strings.Contains(w, "overrides of textStyle")
	}
	if !found {
		t.Errorf("no warning about the text style override in %q", res.Warnings)
	}
}

func TestImportBitmap(t *testing.T) {
	res, nodes := importFixture(t)
	b := nodes["B1"]
	sum := sha1.Sum(fixturePNG)
	hash := hex.EncodeToString(sum[:])
	if b.Type != model.TypeRectangle || len(b.Fills) != 1 || b.Fills[0].Type != model.PaintImage || b.Fills[0].ImageRef != hash {
		t.Fatalf("bitmap = %+v", b)
	}
	if string(res.Doc.Images[hash]) != string(fixturePNG) {
		t.Error("image bytes not stored under their SHA-1")
	}
}

func TestImportErrors(t *testing.T) {
	if _, err := Import([]byte("SQLite format 3\x00")); err == nil {
		t.Error("want an error for a file that is not a zip")
	}
	files := fixtureFiles()
	delete(files, "document.json")
	if _, err := Import(buildSketch(t, files)); err == nil {
		t.Error("want an error without document.json")
	}
	files = fixtureFiles()
	delete(files, "images/photo.png")
	delete(files, "meta.json")
	res, err := Import(buildSketch(t, files))
	if err != nil {
		t.Fatal(err)
	}
	var meta, img bool
	for _, w := range res.Warnings {
		meta = meta || strings.Contains(w, "meta.json")
		img = img || strings.Contains(w, "images/photo.png")
	}
	if !meta || !img {
		t.Errorf("warnings = %q, want notes on meta.json and the missing image", res.Warnings)
	}
}
