package editor

import "testing"

func TestCopyReleasesOldSubtrees(t *testing.T) {
	e, ids := selectionFixture(100)
	if _, err := e.Copy(); err != nil {
		t.Fatal(err)
	}
	e.Select(ids[1])
	if _, err := e.Copy(); err != nil {
		t.Fatal(err)
	}
	if len(e.clipboard) != 1 || e.clipboard[0].ID != ids[1] {
		t.Fatal("clipboard did not replace copied layers")
	}
	for _, node := range e.clipboard[len(e.clipboard):cap(e.clipboard)] {
		if node != nil {
			t.Fatal("clipboard still retains an old layer")
		}
	}
}
