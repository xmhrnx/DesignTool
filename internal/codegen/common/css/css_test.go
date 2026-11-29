package css

import (
	"strings"
	"testing"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/testdoc"
)

// find returns the element built for layer id below root.
func find(el *common.Element, id string) *common.Element {
	if el.Node.ID == id {
		return el
	}
	for _, c := range el.Children {
		if f := find(c, id); f != nil {
			return f
		}
	}
	return nil
}

func TestDeclarations(t *testing.T) {
	doc, nodes := testdoc.New()
	root, err := common.NewBuilder(doc).Build(nodes[0], true)
	if err != nil {
		t.Fatal(err)
	}
	ctx := Context{VarNames: common.VariableNames(doc)}
	tests := []struct {
		id   string
		want []string
	}{
		{testdoc.CardID, []string{"display: flex", "flex-direction: column", "gap: calc(var(--space-gap) * 1px)",
			"padding: 24px", "outline-offset: -1px", "overflow: hidden", "border-radius: 16px"}},
		{testdoc.TitleID, []string{"font-size: 24px", "font-weight: 700", "white-space: pre", `font-family: "Inter", sans-serif`}},
		{testdoc.HeroID, []string{"align-self: stretch", "linear-gradient(90deg, #ff0080 0%, #7928ca 100%)", "box-shadow: 0 4px 16px 2px"}},
		{testdoc.AvatarID, []string{"width: 40px"}},
		{testdoc.InstanceID, []string{"background-color: var(--color-brand)", "padding: 8px 16px", "justify-content: center"}},
		{testdoc.BadgeID, []string{"position: absolute", "left: 260px", "top: -8px", "transform: rotate(15deg)", "center / cover"}},
	}
	for _, tt := range tests {
		el := find(root, tt.id)
		if el == nil {
			t.Fatalf("%s not built", tt.id)
		}
		got := Rule(".x", ctx.Declarations(el))
		for _, w := range tt.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: missing %q in\n%s", tt.id, w, got)
			}
		}
	}
}

func TestVariablesCSS(t *testing.T) {
	doc, _ := testdoc.New()
	ctx := Context{VarNames: common.VariableNames(doc)}
	got := ctx.VariablesCSS(doc, map[string]bool{testdoc.BrandVarID: true, testdoc.AliasVarID: true})
	for _, w := range []string{":root {", "--color-brand: #3366ff;", "--color-accent: var(--color-brand);",
		`[data-mode~="dark"] {`, "--color-brand: #99bbff;"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in\n%s", w, got)
		}
	}
	if ctx.VariablesCSS(doc, nil) != "" {
		t.Error("no used variables should give no CSS")
	}
}

func TestReactKey(t *testing.T) {
	tests := []struct{ in, want string }{
		{"background-color", "backgroundColor"}, {"-webkit-background-clip", "WebkitBackgroundClip"}, {"gap", "gap"},
	}
	for _, tt := range tests {
		if got := ReactKey(tt.in); got != tt.want {
			t.Errorf("ReactKey(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
