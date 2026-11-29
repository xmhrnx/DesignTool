package editor

import (
	"testing"

	"designtool/internal/geom/boolean"
	"designtool/internal/model"
)

func TestBooleanSubtract(t *testing.T) {
	e := newTestEditor()
	a := NewNode(model.TypeRectangle)
	a.X, a.Y, a.W, a.H = 10, 10, 100, 100
	b := NewNode(model.TypeRectangle)
	b.X, b.Y, b.W, b.H = 60, 10, 100, 100
	e.Insert(nil, -1, a)
	e.Insert(nil, -1, b)
	e.Select(a.ID, b.ID)
	v, err := e.Boolean(boolean.Subtract)
	if err != nil {
		t.Fatal(err)
	}
	if v.Type != model.TypeVector || v.X != 10 || v.W != 50 || v.H != 100 {
		t.Fatalf("got %v %v,%v %vx%v", v.Type, v.X, v.Y, v.W, v.H)
	}
	if len(e.Page().Children) != 1 {
		t.Fatalf("%d layers left", len(e.Page().Children))
	}
	e.Undo()
	if len(e.Page().Children) != 2 {
		t.Fatalf("undo left %d layers", len(e.Page().Children))
	}
}
