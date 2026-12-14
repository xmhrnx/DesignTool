package editor

import (
	"testing"

	"designtool/internal/model"
)

func TestSubtreeReplicatesInOrder(t *testing.T) {
	a, b := pair(t)
	frame := NewNode(model.TypeFrame)
	row := NewNode(model.TypeFrame)
	row.Children = []*model.Node{NewNode(model.TypeText), NewNode(model.TypeEllipse)}
	frame.Children = []*model.Node{row, NewNode(model.TypeRectangle)}
	if _, err := a.Insert(nil, -1, frame); err != nil {
		t.Fatal(err)
	}
	if got := len(a.LastChange().Orders); got != 3 {
		t.Fatalf("sent %d child orders, want one for each frame and the page", got)
	}
	sameDoc(t, a, b)
	a.Delete(frame.ID)
	sameDoc(t, a, b)
	if !a.Undo() {
		t.Fatal("could not restore frame")
	}
	sameDoc(t, a, b)
}

func TestUndoDeleteContainerReplicatesChildren(t *testing.T) {
	a, b := pair(t)
	f, err := a.Insert(nil, -1, NewNode(model.TypeFrame))
	if err != nil {
		t.Fatal(err)
	}
	child, err := a.Insert(f, -1, NewNode(model.TypeRectangle))
	if err != nil {
		t.Fatal(err)
	}
	a.Delete(f.ID)
	if !a.Undo() || b.Node(child.ID) == nil {
		t.Fatal("restored container lost child on peer")
	}
	sameDoc(t, a, b)
}

func TestComponentUpdatesReplicate(t *testing.T) {
	a, b := pair(t)
	frame := NewNode(model.TypeComponent)
	text := NewNode(model.TypeText)
	frame.Children = []*model.Node{text}
	if _, err := a.Insert(nil, -1, frame); err != nil {
		t.Fatal(err)
	}
	if _, err := a.CreateInstance(frame.ID, nil, 120, 0); err != nil {
		t.Fatal(err)
	}
	sameDoc(t, a, b)
	a.Update(text.ID, func(n *model.Node) { n.Text.Characters = "Changed" }, "text")
	sameDoc(t, a, b)
	a.Undo()
	sameDoc(t, a, b)
	a.Redo()
	sameDoc(t, a, b)
	a.Delete(text.ID)
	sameDoc(t, a, b)
	a.Undo()
	sameDoc(t, a, b)
}
