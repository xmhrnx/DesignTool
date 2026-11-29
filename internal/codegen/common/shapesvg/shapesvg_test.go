package shapesvg

import (
	"strings"
	"testing"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/naming"
	"designtool/internal/codegen/common/svgdom"
	"designtool/internal/model"
)

func TestDrawStrokeAlign(t *testing.T) {
	fill := []common.Background{{Kind: common.BgSolid, Color: model.MustColor("#ff0000")}}
	tests := []struct {
		name  string
		align model.StrokeAlign
		open  bool
		want  []string
		first string // tag of the first painted path's paint
	}{
		{"inside", model.StrokeInside, false, []string{"<clipPath", `stroke-width="4"`, `clip-path="url(#clip)"`}, "#ff0000"},
		{"outside", model.StrokeOutside, false, []string{`stroke-width="4"`}, "none"},
		{"center", model.StrokeCenter, false, []string{`stroke-width="2"`}, "#ff0000"},
		{"open line", model.StrokeInside, true, []string{`stroke-width="2"`}, "none"},
	}
	for _, tt := range tests {
		st := common.Style{Backgrounds: fill, Border: &common.Border{Width: 2, Color: model.Black, Align: tt.align}}
		nodes := Draw(Shape{D: "M0 0 L10 0 L10 10 Z", W: 10, H: 10, Open: tt.open}, st, naming.NewNamer("-"))
		var b strings.Builder
		for _, n := range nodes {
			b.WriteString(svgdom.Render(n, svgdom.SVG, "", 0))
		}
		got := b.String()
		for _, w := range tt.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: missing %q in\n%s", tt.name, w, got)
			}
		}
		var firstPath *svgdom.Node
		for _, n := range nodes {
			if n.Tag == "path" {
				firstPath = n
				break
			}
		}
		if firstPath == nil || firstPath.Attrs[1].Value != tt.first {
			t.Errorf("%s: first path paint wrong in\n%s", tt.name, got)
		}
	}
}

func TestLinearGradient(t *testing.T) {
	b := common.Background{Kind: common.BgLinear, Angle: 180, Stops: []model.ColorStop{
		{Position: 0, Color: model.MustColor("#000000")}, {Position: 1, Color: model.MustColor("#ffffff80")},
	}}
	got := svgdom.Render(Linear("g", b, 100, 40), svgdom.SVG, "", 0)
	for _, w := range []string{`x1="50" y1="0" x2="50" y2="40"`, `stop-opacity="0.502"`} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in %s", w, got)
		}
	}
}
