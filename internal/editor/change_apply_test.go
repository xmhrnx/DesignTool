package editor

import (
	"encoding/json"
	"testing"

	"designtool/internal/model"
)

func TestRemoteEditNeedsSave(t *testing.T) {
	a, b := pair(t)
	b.Begin("gesture")
	a.RenameDocument("From A")
	if b.Dirty || b.Doc.Name == "From A" {
		t.Fatal("remote change should wait for gesture to finish")
	}
	b.Commit()
	if !b.Dirty || b.Doc.Name != "From A" {
		t.Fatal("autosave would miss the remote edit")
	}
	if ok, _ := b.CanUndo(); ok || b.Changes() != 0 {
		t.Fatal("remote edit was recorded as a local change")
	}
}

func TestInvalidRemoteRecordIsAtomic(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change Change
	}{
		{"invalid width", Change{Nodes: []NodeRecord{{Node: json.RawMessage(`{"id":"layer","width":"oops"}`)}}}},
		{"missing ID", Change{Nodes: []NodeRecord{{Node: json.RawMessage(`{}`)}}}},
		{"missing thread", Change{Threads: []*model.Thread{nil}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEditor()
			e.Begin("gesture")
			tt.change.DocumentName = "ignored"
			if err := e.ApplyRemote(tt.change); err == nil {
				t.Fatal("accepted invalid change")
			}
			e.Commit()
			if e.Doc.Name != "Test" || e.Dirty {
				t.Fatal("partially applied invalid change")
			}
		})
	}
}
