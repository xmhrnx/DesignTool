package editor

import (
	"slices"
	"testing"

	"designtool/internal/model"
)

func TestIndexedSelection(t *testing.T) {
	e, ids := selectionFixture(1000)
	parent := e.Node(ids[1])
	parent.Type = model.TypeFrame
	parent.Children = []*model.Node{e.Node(ids[0])}
	e.Page().Children = e.Page().Children[1:]
	e.Doc.Reindex()

	e.Select(append(ids, ids[1], "absent")...)
	if !slices.Equal(e.Selection(), ids) || e.FirstSelectedID() != ids[0] {
		t.Fatal("selection must keep unique live IDs in selection order")
	}
	roots := e.TopLevelSelection()
	if len(roots) != len(ids)-1 || roots[0] != parent {
		t.Fatal("selection includes a descendant of a selected parent")
	}
	e.ToggleSelected(parent.ID)
	if e.IsSelected(parent.ID) || e.SelectionCount() != len(ids)-1 || e.TopLevelSelection()[0].ID != ids[0] {
		t.Fatal("deselected parent still in membership index")
	}
	e.ToggleSelected(parent.ID)
	if !e.IsSelected(parent.ID) || e.SelectionCount() != len(ids) {
		t.Fatal("reselected parent absent from index")
	}

	e.Update(parent.ID, func(n *model.Node) { n.Name = "Edited" }, "name")
	e.Select(ids[2])
	if e.IsSelected(parent.ID) {
		t.Fatal("shrinking selection left stale entries")
	}
	e.Undo()
	if !e.IsSelected(parent.ID) || e.SelectionCount() != len(ids) {
		t.Fatal("undo left stale index")
	}
	if err := e.ApplyRemote(Change{Deleted: []string{ids[2]}}); err != nil {
		t.Fatal(err)
	}
	if e.IsSelected(ids[2]) || e.SelectionCount() != len(ids)-1 {
		t.Fatal("remote deletion left stale index")
	}
	e.AddPage("Other")
	if e.IsSelected(parent.ID) || e.SelectionCount() != 0 || e.FirstSelectedID() != "" {
		t.Fatal("page switch left stale index")
	}
}
