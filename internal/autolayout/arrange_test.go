package autolayout

import (
	"testing"

	"designtool/internal/model"
)

func frame(mode model.LayoutMode, w float64, kids ...*model.Node) *model.Node {
	f := &model.Node{Type: model.TypeFrame, W: w, H: 100, Layout: &model.AutoLayout{Mode: mode, Gap: 10}, Children: kids}
	f.LayoutChild.SizingV = model.SizingHug
	return f
}

func TestNestedFillShares(t *testing.T) {
	a := &model.Node{Type: model.TypeRectangle, W: 10, H: 10, LayoutChild: model.LayoutChild{SizingH: model.SizingFill}}
	b := &model.Node{Type: model.TypeRectangle, W: 10, H: 10, LayoutChild: model.LayoutChild{SizingH: model.SizingFill}}
	row := frame(model.LayoutHorizontal, 50, a, b)
	row.LayoutChild.SizingH = model.SizingFill
	col := frame(model.LayoutVertical, 410, row)
	col.Layout.Wrap = true // ignored for columns
	model.LinkParents([]*model.Node{col})
	(&Pass{Measure: Approx{}}).Run(col)
	if row.W != 410 || a.W != 200 || b.X != 210 {
		t.Fatalf("row %v, a %v, b.x %v", row.W, a.W, b.X)
	}
}

func TestWrapRows(t *testing.T) {
	var kids []*model.Node
	for i := 0; i < 5; i++ {
		kids = append(kids, &model.Node{Type: model.TypeRectangle, W: 40, H: 20})
	}
	row := frame(model.LayoutHorizontal, 140, kids...)
	row.Layout.Wrap = true
	row.Layout.CounterGap = 5
	model.LinkParents([]*model.Node{row})
	(&Pass{Measure: Approx{}}).Run(row)
	if kids[3].Y != 25 || kids[3].X != 0 || row.H != 45 {
		t.Fatalf("kid3 at %v,%v; height %v", kids[3].X, kids[3].Y, row.H)
	}
}

func TestGrid(t *testing.T) {
	var kids []*model.Node
	for i := 0; i < 5; i++ {
		kids = append(kids, &model.Node{Type: model.TypeRectangle, W: 10, H: 20 + float64(i), LayoutChild: model.LayoutChild{SizingH: model.SizingFill}})
	}
	g := &model.Node{Type: model.TypeFrame, W: 320, H: 10, Children: kids,
		Layout: &model.AutoLayout{Mode: model.LayoutGridMode, Columns: 3, Gap: 10, CounterGap: 6, Padding: model.UniformPadding(10)}}
	g.LayoutChild.SizingV = model.SizingHug
	model.LinkParents([]*model.Node{g})
	(&Pass{Measure: Approx{}}).Run(g)
	if kids[0].W != 93.33333333333333 && int(kids[0].W) != 93 {
		t.Fatalf("cell width %v", kids[0].W)
	}
	if kids[4].X != 10+93.33+10 && int(kids[4].X) != 113 {
		t.Fatalf("kid4 x %v", kids[4].X)
	}
	if kids[3].Y != 10+22+6 {
		t.Fatalf("second row y %v", kids[3].Y)
	}
	if g.H != 10+22+6+24+10 {
		t.Fatalf("hug height %v", g.H)
	}
}
