package spec

import (
	"testing"

	"designtool/internal/model"
)

func TestGrowNestedLayout(t *testing.T) {
	for _, tt := range []struct {
		mode string
		h, v model.Sizing
	}{
		{"row", model.SizingFill, model.SizingHug},
		{"column", model.SizingHug, model.SizingFill},
	} {
		t.Run(tt.mode, func(t *testing.T) {
			root, err := Build(Node{Type: "frame", Layout: tt.mode, Width: 300, Height: 200,
				Children: []Node{{Type: "frame", Layout: "row", Grow: true}},
			}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := root.Children[0].LayoutChild; got.SizingH != tt.h || got.SizingV != tt.v {
				t.Fatalf("sizing = %v, %v, want %v, %v", got.SizingH, got.SizingV, tt.h, tt.v)
			}
		})
	}
}

func TestGridIntegerGap(t *testing.T) {
	n, err := Build(Node{Type: "frame", Layout: "grid", Gap: 8}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if n.Layout.Gap != 8 || n.Layout.CounterGap != 8 {
		t.Fatalf("layout = %+v", n.Layout)
	}
}
