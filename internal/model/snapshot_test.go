package model

import "testing"

func TestSnapshotIsIndependent(t *testing.T) {
	d := NewDocument("D")
	n := &Node{ID: "n1", Type: TypeRectangle, Name: "A", Fills: []Paint{SolidHex("#ff0000")}}
	d.Pages[0].Children = []*Node{n}
	d.Reindex()
	s := d.Snapshot()
	n.Name = "B"
	n.Fills[0].Color = MustColor("#00ff00")
	d.Pages[0].Name = "Changed"
	got := s.Pages[0].Children[0]
	if got.Name != "A" || got.Fills[0].Color != MustColor("#ff0000") || s.Pages[0].Name != "Page 1" {
		t.Fatalf("snapshot followed the edit: %q %v %q", got.Name, got.Fills[0].Color, s.Pages[0].Name)
	}
}
