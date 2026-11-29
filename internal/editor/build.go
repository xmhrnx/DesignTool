package editor

import (
	"designtool/internal/model"
	"designtool/internal/spec"
)

// InsertSpec builds a layer tree from spec form and inserts it under
// parent (nil for the page) at index (-1 on top).
func (e *Editor) InsertSpec(parent *model.Node, index int, s spec.Node) (*model.Node, error) {
	n, err := spec.Build(s, spec.DocResolver{Doc: e.Doc})
	if err != nil {
		return nil, err
	}
	return e.Insert(parent, index, n)
}
