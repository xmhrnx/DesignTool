package editor

import "testing"

func TestHistoryReleasesExpiredSteps(t *testing.T) {
	storage := make([]step, 2)
	h := history{undo: storage[:0], limit: 1}
	h.push(step{label: "big", before: newState()})
	h.push(step{label: "small"})
	if storage[0].before.nodes != nil || len(h.undo) != 1 || h.undo[0].label != "small" {
		t.Fatal("discarded step is still retained in the history backing array")
	}
}

func TestHistoryClearsVacatedSlots(t *testing.T) {
	e, ids := selectionFixture(1)
	e.MoveBy(ids, 3, 4)
	undo := e.history.undo
	e.Undo()
	if undo[0].after.nodes != nil {
		t.Fatal("undo retained the popped step")
	}
	redo := e.history.redo
	e.Redo()
	if redo[0].after.nodes != nil {
		t.Fatal("redo retained the popped step")
	}
}
