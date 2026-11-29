package svg

import (
	"math"
	"strings"
	"testing"

	"designtool/internal/model"
)

const fixture = `<?xml version="1.0"?>
<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"
     width="200" height="100" viewBox="0 0 400 200">
  <title>Badge</title>
  <style>
    .accent { fill: #ff0000; stroke: blue; stroke-width: 4 }
    rect.big { opacity: 0.5 }
    #lbl { font-weight: bold }
  </style>
  <defs>
    <linearGradient id="grad" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0" stop-color="#000"/>
      <stop offset="100%" style="stop-color: white; stop-opacity: .5"/>
    </linearGradient>
    <circle id="dot" r="10" fill="green"/>
    <clipPath id="clip"><rect x="0" y="0" width="100" height="100"/></clipPath>
  </defs>
  <g id="shapes" transform="translate(20 20)" fill="currentColor" color="#00ff00">
    <rect class="accent big" x="0" y="0" width="100" height="50" rx="8"/>
    <rect x="200" y="0" width="40" height="40" transform="rotate(45 220 20)"/>
    <rect x="0" y="100" width="40" height="40" transform="skewX(20)"/>
  </g>
  <g><ellipse cx="300" cy="150" rx="40" ry="20" fill="url(#grad)"/></g>
  <use href="#dot" x="50" y="150"/>
  <path d="M0 0 L10 0 L10 10 Z" transform="translate(350 10) scale(2)" fill-rule="evenodd" fill="none" stroke="black"/>
  <line x1="0" y1="190" x2="100" y2="190" stroke="#333" stroke-dasharray="4 2"/>
  <text id="lbl" x="200" y="100" font-family="'Inter', sans-serif" font-size="20" text-anchor="middle">Hello <tspan>world</tspan></text>
  <g clip-path="url(#clip)">
    <rect x="10" y="10" width="200" height="20" fill="pink"/>
    <rect x="10" y="40" width="200" height="20" fill="pink"/>
  </g>
  <rect x="0" y="0" width="10" height="10" filter="url(#f)"/>
</svg>`

func find(n *model.Node, name string) *model.Node {
	var hit *model.Node
	model.Walk(n, func(c *model.Node) bool {
		if hit == nil && c.Name == name {
			hit = c
		}
		return hit == nil
	})
	return hit
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestImportFixture(t *testing.T) {
	res, err := Import([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	root := res.Root
	if root.Type != model.TypeFrame || root.Name != "Badge" || root.W != 200 || root.H != 100 {
		t.Fatalf("root = %s %q %vx%v", root.Type, root.Name, root.W, root.H)
	}
	shapes := find(root, "shapes")
	if shapes == nil || shapes.Type != model.TypeGroup || len(shapes.Children) != 3 {
		t.Fatalf("shapes group = %+v", shapes)
	}
	accent := shapes.Children[0]
	// viewBox halves everything; the first rect sits at (10, 10).
	if !near(shapes.X+accent.X, 10) || !near(shapes.Y+accent.Y, 10) {
		t.Errorf("accent at %v,%v", shapes.X+accent.X, shapes.Y+accent.Y)
	}
	if accent.Type != model.TypeRectangle || !near(accent.W, 50) || !near(accent.CornerRadius, 4) {
		t.Errorf("accent rect = %+v", accent)
	}
	if accent.Fills[0].Color.Hex() != "#ff0000" || accent.Strokes[0].Color.Hex() != "#0000ff" || !near(accent.Stroke.Weight, 2) {
		t.Errorf("accent paints = %+v %+v %+v", accent.Fills, accent.Strokes, accent.Stroke)
	}
	if !near(accent.EffectiveOpacity(), 0.5) {
		t.Errorf("accent opacity = %v", accent.EffectiveOpacity())
	}
	rot := shapes.Children[1]
	if rot.Type != model.TypeRectangle || !near(rot.Rotation, 45) || !near(rot.W, 20) {
		t.Errorf("rotated rect = %+v", rot)
	}
	if rot.Fills[0].Color.Hex() != "#00ff00" {
		t.Errorf("currentColor fill = %v", rot.Fills[0].Color.Hex())
	}
	if skew := shapes.Children[2]; skew.Type != model.TypeVector || skew.PathData == "" {
		t.Errorf("skewed rect = %+v", skew)
	}
	ell := find(root, "Ellipse")
	if ell == nil || ell.Type != model.TypeEllipse || ell.Fills[0].Type != model.PaintLinear || ell.Fills[0].Angle != 180 {
		t.Fatalf("gradient ellipse = %+v", ell)
	}
	if st := ell.Fills[0].Stops; len(st) != 2 || !near(st[1].Color.A, 0.5) {
		t.Errorf("stops = %+v", st)
	}
	dot := find(root, "dot")
	if dot == nil || dot.Type != model.TypeEllipse || !near(dot.X, 20) || !near(dot.Y, 70) {
		t.Errorf("use = %+v", dot)
	}
	path := find(root, "Path")
	if path == nil || !path.EvenOdd || len(path.Fills) != 0 || !near(path.W, 10) || !strings.HasPrefix(path.PathData, "M0 0") {
		t.Errorf("path = %+v", path)
	}
	line := find(root, "Line")
	if line == nil || line.Type != model.TypeLine || !near(line.W, 50) || len(line.Stroke.Dashes) != 2 {
		t.Errorf("line = %+v", line)
	}
	lbl := find(root, "lbl")
	if lbl == nil || lbl.Text == nil || lbl.Text.Characters != "Hello world" {
		t.Fatalf("text = %+v", lbl)
	}
	if s := lbl.Text.Style; s.FontFamily != "Inter" || s.FontWeight != 700 || !near(s.FontSize, 10) || s.Align != model.TextCenter {
		t.Errorf("text style = %+v", s)
	}
	if !near(lbl.Y, 50-8) {
		t.Errorf("text top = %v", lbl.Y)
	}
	clip := find(root, "Clip clip")
	if clip == nil || !clip.ClipContent || !near(clip.W, 50) || len(clip.Children) != 1 || clip.Children[0].Type != model.TypeGroup {
		t.Errorf("clip frame = %+v", clip)
	}
	if len(res.Warnings) == 0 || !strings.Contains(strings.Join(res.Warnings, "\n"), "filter") {
		t.Errorf("warnings = %v", res.Warnings)
	}
}

func TestImportDataImage(t *testing.T) {
	const png1x1 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="
	src := `<svg xmlns="http://www.w3.org/2000/svg"><image x="5" y="5" xlink:href="data:image/png;base64,` + png1x1 + `"/></svg>`
	res, err := Import([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	img := res.Root.Children[0]
	if img.Type != model.TypeRectangle || img.W != 1 || img.Fills[0].Type != model.PaintImage {
		t.Fatalf("image = %+v", img)
	}
	if _, ok := res.Images[img.Fills[0].ImageRef]; !ok || len(res.Images) != 1 {
		t.Fatalf("images = %v", res.Images)
	}
	if res.Root.W != 300 || res.Root.H != 150 || res.Root.Name != "SVG" {
		t.Errorf("default viewport = %v x %v", res.Root.W, res.Root.H)
	}
}

func TestImportRejectsNonSVG(t *testing.T) {
	if _, err := Import([]byte("<html></html>")); err == nil {
		t.Fatal("want an error")
	}
	if _, err := Import([]byte("not xml")); err == nil {
		t.Fatal("want an error")
	}
}
