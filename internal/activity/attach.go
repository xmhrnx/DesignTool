package activity

import "designtool/internal/editor"

// Attach records every change made in e into a new feed, and returns
// the recorder (to record changes applied from elsewhere too).
func Attach(e *editor.Editor) *Recorder {
	r := NewRecorder(NewFeed(), e.Doc)
	e.OnCommit(r.Record)
	e.OnReplace(func() { r.Reset(e.Doc) })
	return r
}
