package editor

import (
	"testing"

	"designtool/internal/model"
)

func TestVersionRestore(t *testing.T) {
	e := newTestEditor()
	a := NewNode(model.TypeRectangle)
	a.Name, a.W, a.H = "A", 10, 10
	e.Insert(nil, -1, a)
	v, err := e.SaveVersion("one")
	if err != nil {
		t.Fatal(err)
	}
	e.Update(a.ID, func(n *model.Node) { n.Name = "changed" }, "name")
	b := NewNode(model.TypeEllipse)
	e.Insert(nil, -1, b)
	e.AddPage("Second")

	if err := e.RestoreVersion(v.ID); err != nil {
		t.Fatal(err)
	}
	if len(e.Doc.Pages) != 1 || len(e.Doc.Pages[0].Children) != 1 {
		t.Fatalf("pages %d, layers %d", len(e.Doc.Pages), len(e.Doc.Pages[0].Children))
	}
	if n := e.Node(a.ID); n == nil || n.Name != "A" {
		t.Fatalf("layer A: %+v", n)
	}
	if e.Node(b.ID) != nil {
		t.Fatal("ellipse should be gone")
	}
	if len(e.Doc.Versions) != 2 {
		t.Fatalf("%d versions, want the saved one and the automatic one", len(e.Doc.Versions))
	}
	e.Undo()
	if len(e.Doc.Pages) != 2 || e.Node(b.ID) == nil || e.Node(a.ID).Name != "changed" {
		t.Fatalf("undo: pages %d, b %v", len(e.Doc.Pages), e.Node(b.ID))
	}
	e.Redo()
	if len(e.Doc.Pages) != 1 || e.Node(a.ID).Name != "A" {
		t.Fatal("redo")
	}
}

func TestVersionRestoreReplicates(t *testing.T) {
	a, b := pair(t)
	r := NewNode(model.TypeRectangle)
	r.Name = "R"
	a.Insert(nil, -1, r)
	v, _ := a.SaveVersion("v1")
	a.Update(r.ID, func(n *model.Node) { n.Name = "R2" }, "name")
	f := NewNode(model.TypeFrame)
	a.Insert(nil, -1, f)
	a.AddPage("P2")
	if err := a.RestoreVersion(v.ID); err != nil {
		t.Fatal(err)
	}
	sameDoc(t, a, b)
	if len(b.Doc.Versions) != 2 {
		t.Fatalf("b has %d versions", len(b.Doc.Versions))
	}
}
