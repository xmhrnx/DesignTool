package html

import (
	"strings"
	"testing"

	"designtool/internal/codegen/common/testdoc"
	"designtool/internal/model"
)

func TestGenerate(t *testing.T) {
	doc, nodes := testdoc.New()
	tests := []struct {
		name     string
		opts     Options
		html     []string
		css      []string
		combined []string
	}{
		{
			name: "default",
			html: []string{`<link rel="stylesheet" href="styles.css">`, `<div class="card" data-mode="dark">`,
				`<h2 class="title">Hello &lt;world&gt;</h2>`, `<svg class="avatar"`, `data-component="Button"`,
				`<p class="label">Buy now</p>`, "<title>Card</title>"},
			css: []string{":root {", "--space-gap: 12;", `[data-mode~="dark"]`, ".card {", ".badge {",
				"background-color: var(--color-brand);"},
			combined: []string{"<style>", ".hero {"},
		},
		{
			name: "prefix, title, no headings",
			opts: Options{ClassPrefix: "dt-", Title: "Demo & co", Stylesheet: "app.css", NoHeadings: true},
			html: []string{`class="dt-card"`, `<p class="dt-title">`, "<title>Demo &amp; co</title>", `href="app.css"`},
			css:  []string{".dt-hero {"},
		},
	}
	for _, tt := range tests {
		res, err := Generate(doc, nodes, tt.opts)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		check(t, tt.name+" html", res.HTML, tt.html)
		check(t, tt.name+" css", res.CSS, tt.css)
		check(t, tt.name+" combined", res.Combined, tt.combined)
	}
}

func TestGenerateHiddenAndErrors(t *testing.T) {
	doc, nodes := testdoc.New()
	doc.Node(testdoc.StarID).Hidden = true
	res, err := Generate(doc, nodes, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(res.HTML, `class="star"`) {
		t.Error("hidden layers should be skipped")
	}
	errs := []struct {
		name  string
		doc   *model.Document
		nodes []*model.Node
	}{{"nil doc", nil, nodes}, {"no nodes", doc, nil}}
	for _, tt := range errs {
		if _, err := Generate(tt.doc, tt.nodes, Options{}); err == nil {
			t.Errorf("%s: want an error", tt.name)
		}
	}
}

func check(t *testing.T, name, got string, want []string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("%s: missing %q in\n%s", name, w, got)
		}
	}
}
