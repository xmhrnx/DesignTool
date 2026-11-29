package editor

import (
	"designtool/internal/geom"
	"testing"

	"designtool/internal/model"
)

func TestConnectorFollows(t *testing.T) {
	e := newTestEditor()
	a := NewNode(model.TypeRectangle)
	a.X, a.Y, a.W, a.H = 0, 0, 100, 100
	b := NewNode(model.TypeRectangle)
	b.X, b.Y, b.W, b.H = 300, 0, 100, 100
	e.Insert(nil, -1, a)
	e.Insert(nil, -1, b)
	c, err := e.AddConnector(model.ConnectorEnd{NodeID: a.ID}, model.ConnectorEnd{NodeID: b.ID}, false)
	if err != nil {
		t.Fatal(err)
	}
	if c.X != 104 || c.W != 192 {
		t.Fatalf("box %v,%v %vx%v", c.X, c.Y, c.W, c.H)
	}
	e.Update(b.ID, func(n *model.Node) { n.Y = 300 }, "y")
	if c.H < 150 {
		t.Fatalf("connector didn't follow: %v,%v %vx%v", c.X, c.Y, c.W, c.H)
	}
	// Moving a connector with one free end moves that end.
	free, _ := e.AddConnector(model.ConnectorEnd{NodeID: a.ID}, model.ConnectorEnd{At: geomV(50, 400)}, false)
	e.Update(free.ID, func(n *model.Node) { n.X += 100 }, "x")
	if free.Connector.End.At.X != 150 {
		t.Fatalf("free end at %v", free.Connector.End.At)
	}
}

func geomV(x, y float64) geom.Vec { return geom.Vec{X: x, Y: y} }

func TestSticky(t *testing.T) {
	e := newTestEditor()
	n, label, err := e.AddSticky("Idea", geomV(100, 100), "pink")
	if err != nil {
		t.Fatal(err)
	}
	if n.X != 0 || n.W != StickySize || label.Text.Characters != "Idea" || n.Data["kind"] != "sticky" {
		t.Fatalf("%+v", n)
	}
}
