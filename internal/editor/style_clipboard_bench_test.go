package editor

import (
	"testing"

	"designtool/internal/model"
)

func BenchmarkCopyStyleFrame10K(b *testing.B) {
	e, _ := selectionFixture(10000)
	frame := NewNode(model.TypeFrame)
	frame.ID = "frame"
	frame.Children = e.Page().Children
	e.Page().Children = []*model.Node{frame}
	e.Doc.Reindex()
	e.Select(frame.ID)
	for b.Loop() {
		e.CopyStyle()
	}
}

func BenchmarkPasteStyle1K(b *testing.B) {
	e, ids := selectionFixture(1001)
	e.Select(ids[0])
	e.Node(ids[0]).Fills = []model.Paint{model.LinearGradient(90, model.Black, model.White)}
	e.CopyStyle()
	e.Select(ids[1:]...)
	e.history.limit = 1
	for b.Loop() {
		e.PasteStyle()
	}
}
