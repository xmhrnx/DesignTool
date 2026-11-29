package common

import (
	"math"
	"testing"

	"designtool/internal/codegen/common/testdoc"
)

func TestGradientLine(t *testing.T) {
	tests := []struct {
		angle, w, h    float64
		x1, y1, x2, y2 float64
	}{
		{90, 100, 50, 0, 25, 100, 25},
		{180, 100, 50, 50, 0, 50, 50},
		{0, 10, 10, 5, 10, 5, 0},
	}
	for _, tt := range tests {
		a, b := GradientLine(tt.angle, tt.w, tt.h)
		got := []float64{a.X, a.Y, b.X, b.Y}
		want := []float64{tt.x1, tt.y1, tt.x2, tt.y2}
		for i := range got {
			if math.Abs(got[i]-want[i]) > 1e-9 {
				t.Errorf("angle %v: got %v, want %v", tt.angle, got, want)
				break
			}
		}
	}
}

func TestPlanAndVariables(t *testing.T) {
	doc, nodes := testdoc.New()
	plan, err := NewPlan(doc, nodes)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, f := range plan.Funcs {
		names = append(names, f.Name)
	}
	if len(names) != 2 || names[0] != "Card" || names[1] != "Button" || plan.CompNames[testdoc.ButtonID] != "Button" {
		t.Fatalf("funcs = %v, comp names = %v", names, plan.CompNames)
	}
	used := UsedVariables(doc, plan.Elements())
	tests := []struct {
		id   string
		want bool
	}{{testdoc.BrandVarID, true}, {testdoc.GapVarID, true}, {testdoc.AliasVarID, false}}
	for _, tt := range tests {
		if used[tt.id] != tt.want {
			t.Errorf("used[%s] = %v, want %v", tt.id, used[tt.id], tt.want)
		}
	}
	vn := VariableNames(doc)
	if vn[testdoc.BrandVarID] != "color-brand" || vn[testdoc.GapVarID] != "space-gap" {
		t.Errorf("variable names = %v", vn)
	}
}

func TestBuildKinds(t *testing.T) {
	doc, nodes := testdoc.New()
	el, err := NewBuilder(doc).Build(nodes[0], true)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		index int
		kind  ElementKind
		class string
	}{{0, KindText, "title"}, {1, KindBox, "hero"}, {2, KindShape, "avatar"}, {3, KindShape, "star"}, {4, KindBox, "buy-button"}}
	for _, tt := range tests {
		c := el.Children[tt.index]
		if c.Kind != tt.kind || c.Class != tt.class {
			t.Errorf("child %d: kind %v class %q, want %v %q", tt.index, c.Kind, c.Class, tt.kind, tt.class)
		}
	}
	if !el.Children[4].IsInstance() || el.Children[2].Path == "" {
		t.Error("want an instance and a shape path")
	}
}
