package hittest

import (
	"testing"

	"designtool/internal/geom"
	"designtool/internal/model"
)

func TestArtboardChildrenPickedDirectly(t *testing.T) {
	frame := &model.Node{ID: "f", Type: model.TypeFrame, W: 200, H: 200}
	rect := &model.Node{ID: "r", Type: model.TypeRectangle, X: 50, Y: 50, W: 20, H: 20}
	group := &model.Node{ID: "g", Type: model.TypeGroup, X: 100, Y: 100, W: 50, H: 50}
	inner := &model.Node{ID: "i", Type: model.TypeRectangle, W: 50, H: 50}
	group.Children = []*model.Node{inner}
	frame.Children = []*model.Node{rect, group}
	page := &model.Page{Children: []*model.Node{frame}}
	model.LinkParents(page.Children)

	if n := At(page, geom.V(55, 55), Options{}); n != rect {
		t.Fatalf("got %v, want rect", n)
	}
	if n := At(page, geom.V(110, 110), Options{}); n != group {
		t.Fatalf("got %v, want group", n)
	}
	if n := At(page, geom.V(110, 110), Options{Deep: true}); n != inner {
		t.Fatalf("deep got %v, want inner", n)
	}
	if n := At(page, geom.V(10, 10), Options{}); n != frame {
		t.Fatalf("empty area got %v, want frame", n)
	}
}

func TestRotatedHit(t *testing.T) {
	r := &model.Node{ID: "r", Type: model.TypeRectangle, X: 0, Y: 0, W: 100, H: 10, Rotation: 90}
	page := &model.Page{Children: []*model.Node{r}}
	if At(page, geom.V(50, 40), Options{}) != r {
		t.Fatal("rotated rect not hit")
	}
	if At(page, geom.V(90, 5), Options{}) != nil {
		t.Fatal("hit outside rotated rect")
	}
}
