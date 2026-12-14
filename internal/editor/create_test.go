package editor

import (
	"testing"

	"designtool/internal/model"
)

func TestDuplicatePreservesInstanceOverrides(t *testing.T) {
	e := newTestEditor()
	comp, err := e.Insert(nil, -1, NewNode(model.TypeComponent))
	if err != nil {
		t.Fatal(err)
	}
	label, err := e.Insert(comp, -1, NewNode(model.TypeText))
	if err != nil {
		t.Fatal(err)
	}
	inst, err := e.CreateInstance(comp.ID, nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	e.Update(inst.Children[0].ID, func(n *model.Node) { n.Text.Characters = "Custom" }, "text")
	e.Select(inst.ID)
	ids := e.Duplicate(10, 10)
	if len(ids) != 1 {
		t.Fatalf("duplicate IDs = %v", ids)
	}
	childID := ids[0] + "/" + label.ID
	if e.Node(childID) == nil {
		t.Fatalf("missing copied child %q", childID)
	}
	e.Update(label.ID, func(n *model.Node) { n.X = 5 }, "x")
	got := e.Node(childID)
	if got == nil || got.Text.Characters != "Custom" || got.X != 5 {
		t.Fatalf("copy lost override or skipped component update: %+v", got)
	}
}
