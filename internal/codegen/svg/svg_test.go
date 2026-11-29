package svg

import (
	"encoding/xml"
	"io"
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
		{"default", Options{}, []string{
			`viewBox="0 0 320 400"`, `width="320"`, `<clipPath id="clip-2">`, `clip-path="url(#clip-2)"`,
			`<linearGradient id="gradient" gradientUnits="userSpaceOnUse" x1="0" y1="60" x2="272" y2="60">`,
			`<feDropShadow dx="0" dy="4" stdDeviation="8" flood-color="#000000" flood-opacity="0.251" />`,
			`<tspan x="0" y="22.2">Hello &lt;world&gt;</tspan>`, `fill="#99bbff"`, `<image href="data:image/png;base64,`,
			`transform="translate(24 70)"`, `transform="matrix(0.966 0.259 -0.259 0.966`,
		}},
		{"padding and scale", Options{Padding: 10, Scale: 2}, []string{`viewBox="-10 -10 340 420"`, `width="680"`}},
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
		wellFormed(t, tt.name, src)
	}
}

func TestChildSelectionAndErrors(t *testing.T) {
	doc, _ := testdoc.New()
	hero := doc.Node(testdoc.HeroID)
	src, err := Generate(doc, []*model.Node{hero}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(src, `viewBox="24 70 272 120"`) {
		t.Errorf("a nested layer should keep its page position:\n%s", src)
	}
	tests := []struct {
		name  string
		doc   *model.Document
		nodes []*model.Node
	}{{"nil doc", nil, []*model.Node{hero}}, {"no nodes", doc, nil}}
	for _, tt := range tests {
		if _, err := Generate(tt.doc, tt.nodes, Options{}); err == nil {
			t.Errorf("%s: want an error", tt.name)
		}
	}
}

func wellFormed(t *testing.T, name, src string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(src))
	for {
		_, err := d.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("%s: not well-formed XML: %v", name, err)
		}
	}
}
