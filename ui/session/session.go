// Package session ties the running app together: the Giode app, the
// editor, the canvas and the notifications every panel uses.
package session

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/toaster"

	"designtool/internal/activity"
	"designtool/internal/editor"
	"designtool/internal/team"
	"designtool/ui/canvas"
)

// Session is shared by every panel of one window.
type Session struct {
	App     *giode.App
	Editor  *editor.Editor
	Canvas  *canvas.Canvas
	Toaster *toaster.Toaster
	// Rev changes after every edit; reading it in a view or memo makes
	// it follow the document.
	Rev *giode.State[uint64]
	// Rec turns changes into the activity feed agents read.
	Rec *activity.Recorder
	// Team lists the people and agents working on the document.
	Team *team.Registry
	// Collab is the live session, when sharing.
	Collab *Collab
}

// New creates a session around an editor; App is set once the window
// exists.
func New(ed *editor.Editor) *Session {
	s := &Session{Editor: ed, Canvas: canvas.New(ed), Rev: giode.NewState[uint64](0), Rec: activity.Attach(ed), Team: team.NewRegistry()}
	s.Collab = &Collab{s: s}
	s.Team.OnChange(s.invalidate)
	s.Toaster = newToaster()
	ed.OnChange(func() { s.Rev.Set(ed.Doc.Rev() + uint64(ed.SelectionCount())<<48) })
	return s
}

// invalidate asks for a new frame from any goroutine.
func (s *Session) invalidate() {
	if s.App != nil {
		s.App.Window().Invalidate()
	}
}

// Notify shows a short message.
func (s *Session) Notify(msg string) { s.Toaster.Show(giode.ToastInfo, msg) }

// Error shows an error message.
func (s *Session) Error(err error) {
	if err != nil {
		s.Toaster.Show(giode.ToastError, err.Error())
	}
}
