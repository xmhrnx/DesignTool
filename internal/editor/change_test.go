package editor

import (
	"encoding/json"
	"testing"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// pair is two copies of one document, B following A's changes.
func pair(t *testing.T) (*Editor, *Editor) {
	t.Helper()
	a := New(model.NewDocument("Doc"))
	data, _ := json.Marshal(a.Doc)
	var doc model.Document
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	doc.Reindex()
	b := New(&doc)
	b.Doc.SetIDTag("b")
	a.OnCommit(func(c Change) {
		wire, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		var back Change
		if err := json.Unmarshal(wire, &back); err != nil {
			t.Fatal(err)
		}
		if err := b.ApplyRemote(back); err != nil {
			t.Fatal(err)
		}
	})
	return a, b
}

func sameDoc(t *testing.T, a, b *Editor) {
	t.Helper()
	strip := func(d *model.Document) string {
		cp := *d
		cp.NextID = 0
		data, _ := json.Marshal(&cp)
		return string(data)
	}
	if x, y := strip(a.Doc), strip(b.Doc); x != y {
		t.Fatalf("documents differ:\nA %s\nB %s", x, y)
	}
}

func TestChangesReplicate(t *testing.T) {
	a, b := pair(t)
	f, _ := a.Insert(nil, -1, NewNode(model.TypeFrame))
	r, _ := a.Insert(nil, -1, &model.Node{Type: model.TypeRectangle, X: 20, Y: 20, W: 10, H: 10})
	sameDoc(t, a, b)
	if err := a.MoveTo([]string{r.ID}, f, -1); err != nil {
		t.Fatal(err)
	}
	a.ApplyPatch(f.ID, Patch{"layout": map[string]any{"mode": "VERTICAL", "gap": 8}})
	sameDoc(t, a, b)
	a.Undo()
	sameDoc(t, a, b)
	a.Redo()
	a.Delete(r.ID)
	sameDoc(t, a, b)
	a.AddPage("Second")
	a.RenameDocument("Renamed")
	c := a.CreateCollection("Theme", "Light", "Dark")
	a.CreateVariable(c.ID, "bg", model.VarColor, map[string]string{"Light": "#fff"})
	sameDoc(t, a, b)
	th, err := a.AddComment("Looks off @claude", "", geom.V(10, 10))
	if err != nil {
		t.Fatal(err)
	}
	sameDoc(t, a, b)
	if b.Doc.Thread(th.ID) == nil || !b.Doc.Thread(th.ID).Messages[0].MentionsReader("Claude Code", true) {
		t.Fatal("comment or mention lost")
	}
}

func TestConcurrentRepliesMerge(t *testing.T) {
	a, b := pair(t)
	th, _ := a.AddComment("First", "", geom.V(0, 0))
	// B replies without A seeing it; then A replies; both replies must
	// survive on B.
	b.Reply(th.ID, "from B")
	a.Reply(th.ID, "from A")
	got := b.Doc.Thread(th.ID).Messages
	if len(got) != 3 {
		t.Fatalf("B has %d messages, want 3", len(got))
	}
}

func TestConcurrentInsertsKept(t *testing.T) {
	a, b := pair(t)
	f, _ := a.Insert(nil, -1, NewNode(model.TypeFrame))
	// B adds a layer to the frame locally; A then adds another. A's order
	// doesn't mention B's layer, which must survive.
	bf := b.Node(f.ID)
	mine, _ := b.Insert(bf, -1, NewNode(model.TypeEllipse))
	a.Insert(f, -1, NewNode(model.TypeRectangle))
	if b.Node(mine.ID) == nil || len(b.Node(f.ID).Children) != 2 {
		t.Fatalf("B's frame has %d children", len(b.Node(f.ID).Children))
	}
	if mine.ID == a.Doc.Pages[0].Children[0].Children[0].ID {
		t.Fatal("IDs collided")
	}
}

func TestCancelCommitListener(t *testing.T) {
	e := newTestEditor()
	var cancel func()
	var once, always int
	cancel = e.OnCommit(func(Change) {
		once++
		cancel()
	})
	e.OnCommit(func(Change) { always++ })
	e.RenameDocument("One")
	cancel()
	e.RenameDocument("Two")
	if once != 1 || always != 2 {
		t.Fatalf("commit counts = %d, %d, want 1, 2", once, always)
	}
}
