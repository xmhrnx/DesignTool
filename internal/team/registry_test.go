package team

import (
	"testing"

	"designtool/internal/geom"
)

func TestRegistrySnapshots(t *testing.T) {
	r := NewRegistry()
	p := r.Join("Ada", "", false)
	pos := geom.V(1, 2)
	p.Cursor, p.Selection = &pos, []string{"frame"}
	if !r.Update(p) {
		t.Fatal("updating registered participant")
	}

	check := func() {
		t.Helper()
		got, ok := r.Get(p.ID)
		if !ok || got.Cursor == nil || *got.Cursor != geom.V(1, 2) || len(got.Selection) != 1 || got.Selection[0] != "frame" {
			t.Fatalf("participant changed outside registry: %+v", got)
		}
	}
	mutate := func(p Participant) {
		*p.Cursor = geom.V(100, 200)
		p.Selection[0] = "other"
	}
	mutate(p)
	check()
	got, _ := r.Get(p.ID)
	mutate(got)
	check()
	mutate(r.List()[0])
	check()
	list := r.List()
	r.Replace(list)
	mutate(list[0])
	check()
}

func TestAgentSnapshotsSelection(t *testing.T) {
	r := NewRegistry()
	nodes := []string{"frame"}
	r.Agent("Claude", "move", nodes, "page")
	nodes[0] = "other"
	if got := r.List()[0].Selection[0]; got != "frame" {
		t.Fatalf("agent selection = %q", got)
	}
}
