package react

import (
	"strings"
	"testing"

	"designtool/internal/codegen/common/testdoc"
	"designtool/internal/model"
)

func TestGenerate(t *testing.T) {
	doc, nodes := testdoc.New()
	tests := []struct {
		name             string
		opts             Options
		tsxName, cssName string
		tsx, css         []string
		notTSX           []string
	}{
		{
			name: "inline styles", tsxName: "Card.tsx", cssName: "Card.css",
			tsx: []string{`import "./Card.css";`, "export function Card() {", `data-mode="dark"`,
				`{"Hello <world>"}`, `<Button label={"Buy now"} style={{`, "export interface ButtonProps {",
				"label?: string;", `export function Button({ label = "Click", className, style }: ButtonProps)`,
				"{label}</p>", "...style }}", `strokeWidth="4"`, `gap: "calc(var(--space-gap) * 1px)"`},
			css:    []string{"--color-brand: #3366ff;"},
			notTSX: []string{"className={styles"},
		},
		{
			name: "css modules", opts: Options{CSSModules: true, FileName: "Screen"}, tsxName: "Screen.tsx", cssName: "Screen.module.css",
			tsx: []string{`import styles from "./Screen.module.css";`, `className={styles["card"]}`,
				`className={[styles["button"], className].filter(Boolean).join(" ")} style={style}`,
				`<Button label={"Buy now"} className={styles["buy-button"]} />`},
			css:    []string{".card {", ".button {", ":root {"},
			notTSX: []string{"style={{"},
		},
	}
	for _, tt := range tests {
		res, err := Generate(doc, nodes, tt.opts)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if res.TSXName != tt.tsxName || res.CSSName != tt.cssName {
			t.Errorf("%s: files %q %q, want %q %q", tt.name, res.TSXName, res.CSSName, tt.tsxName, tt.cssName)
		}
		check(t, tt.name, res.TSX, tt.tsx, true)
		check(t, tt.name+" css", res.CSS, tt.css, true)
		check(t, tt.name, res.TSX, tt.notTSX, false)
	}
}

func TestBooleanProp(t *testing.T) {
	doc, nodes := testdoc.New()
	button := doc.Node(testdoc.ButtonID)
	button.ComponentDefs = append(button.ComponentDefs, model.ComponentPropDef{Name: "Show label#1:2", Type: model.PropBoolean, Default: "true"})
	button.Children[0].PropRefs["visible"] = "Show label#1:2"
	doc.Node(testdoc.InstanceID).PropValues["Show label#1:2"] = "false"
	res, err := Generate(doc, nodes, Options{})
	if err != nil {
		t.Fatal(err)
	}
	check(t, "boolean", res.TSX, []string{"showLabel?: boolean;", "showLabel = true", "{showLabel && (", "showLabel={false}"}, true)
}

func TestErrors(t *testing.T) {
	doc, nodes := testdoc.New()
	tests := []struct {
		name  string
		doc   *model.Document
		nodes []*model.Node
	}{{"nil doc", nil, nodes}, {"no nodes", doc, nil}}
	for _, tt := range tests {
		if _, err := Generate(tt.doc, tt.nodes, Options{}); err == nil {
			t.Errorf("%s: want an error", tt.name)
		}
	}
}

func check(t *testing.T, name, got string, want []string, present bool) {
	t.Helper()
	for _, w := range want {
		if strings.Contains(got, w) != present {
			t.Errorf("%s: %q present=%v, want %v in\n%s", name, w, !present, present, got)
		}
	}
}
