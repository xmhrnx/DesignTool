package giode

import (
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"designtool/internal/codegen/common/testdoc"
	"designtool/internal/model"
)

func TestGenerate(t *testing.T) {
	doc, nodes := testdoc.New()
	tests := []struct {
		name string
		opts Options
		want []string
	}{
		{"default package", Options{}, []string{
			"package ui", `"github.com/xmhrnx/giode/v2"`, `"github.com/xmhrnx/giode/v2/ui/styles"`,
			"func Card() giode.Element {", "return giode.Stack(giode.Styles{",
			"Gap:          16,", "Padding:      giode.Inset{Top: 24, Right: 24, Bottom: 24, Left: 24}",
			`giode.Text("Hello <world>", giode.Styles{`, "FontWeight: giode.FontWeightBold",
			`BackgroundGradient: giode.Linear(90, "#ff0080", "#7928ca")`,
			"giode.Canvas(giode.Styles{Width: 40, Height: 40}, func(p *giode.Painter) {", "path.CubeTo(",
			`path.Stroke(2, "#333333")`, `Button("Buy now", giode.Styles{})`,
			"Position:  giode.PositionAbsolute", "Top:       -32,", "Left:      236,", "giode.Transform{Rotate: 15}",
			"func Button(label string, layout giode.Styles) giode.Element {", "styles.Merge(giode.Styles{",
			"giode.Text(label, giode.Styles{",
		}},
		{"custom package", Options{Package: "screens"}, []string{"package screens"}},
	}
	for _, tt := range tests {
		src, err := Generate(doc, nodes, tt.opts)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		for _, w := range tt.want {
			if !strings.Contains(src, w) {
				t.Errorf("%s: missing %q in\n%s", tt.name, w, src)
			}
		}
		mustBeGo(t, tt.name, src)
	}
}

func TestBooleanPropAndZeroOffset(t *testing.T) {
	doc, nodes := testdoc.New()
	button := doc.Node(testdoc.ButtonID)
	button.ComponentDefs = append(button.ComponentDefs, model.ComponentPropDef{Name: "layout", Type: model.PropBoolean, Default: "true"})
	button.Children[0].PropRefs["visible"] = "layout"
	badge := doc.Node(testdoc.BadgeID)
	badge.X, badge.Y = 24, 24
	src, err := Generate(doc, nodes, Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"func Button(label string, layout2 bool, layout giode.Styles)", "showIf(layout2, ",
		"func showIf(show bool, el giode.Element) giode.Element", "Top:       giode.Flush"} {
		if !strings.Contains(src, w) {
			t.Errorf("missing %q in\n%s", w, src)
		}
	}
	mustBeGo(t, "boolean prop", src)
}

func TestErrors(t *testing.T) {
	doc, nodes := testdoc.New()
	tests := []struct {
		name  string
		doc   *model.Document
		nodes []*model.Node
		opts  Options
	}{
		{"nil doc", nil, nodes, Options{}},
		{"no nodes", doc, nil, Options{}},
		{"bad package", doc, nodes, Options{Package: "my-ui"}},
		{"keyword package", doc, nodes, Options{Package: "func"}},
	}
	for _, tt := range tests {
		if _, err := Generate(tt.doc, tt.nodes, tt.opts); err == nil {
			t.Errorf("%s: want an error", tt.name)
		}
	}
}

// mustBeGo checks src parses and is already gofmt-ed.
func mustBeGo(t *testing.T, name, src string) {
	t.Helper()
	if _, err := parser.ParseFile(token.NewFileSet(), "ui.go", src, parser.AllErrors); err != nil {
		t.Fatalf("%s: does not parse: %v", name, err)
	}
	formatted, err := format.Source([]byte(src))
	if err != nil {
		t.Fatalf("%s: format: %v", name, err)
	}
	if string(formatted) != src {
		t.Errorf("%s: output is not gofmt-ed", name)
	}
}
