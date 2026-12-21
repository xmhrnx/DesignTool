package editor

import (
	"testing"

	"designtool/internal/model"
)

func selectionFixture(size int) (*Editor, []string) {
	e := newTestEditor()
	p := e.Page()
	ids := make([]string, size)
	for i := range ids {
		n := NewNode(model.TypeRectangle)
		n.ID = e.Doc.NewID("node")
		ids[i] = n.ID
		p.Children = append(p.Children, n)
	}
	e.Doc.Reindex()
	e.Select(ids...)
	return e, ids
}

func BenchmarkSelect10K(b *testing.B) {
	e, ids := selectionFixture(10000)
	for b.Loop() {
		e.Select(ids...)
	}
}

func BenchmarkTopLevelSelection10K(b *testing.B) {
	e, _ := selectionFixture(10000)
	for b.Loop() {
		e.TopLevelSelection()
	}
}

func BenchmarkIsSelected10K(b *testing.B) {
	e, ids := selectionFixture(10000)
	for b.Loop() {
		e.IsSelected(ids[len(ids)-1])
	}
}
