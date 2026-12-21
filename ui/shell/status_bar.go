package shell

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"designtool/internal/model"
	"designtool/ui/session"
)

// StatusBar shows document stats, the selection and render timing.
type StatusBar struct {
	s     *session.Session
	page  *model.Page
	rev   uint64
	count int
}

// NewStatusBar returns the status bar.
func NewStatusBar(s *session.Session) *StatusBar { return &StatusBar{s: s} }

// Layout draws the bar.
func (b *StatusBar) Layout(gtx giode.Context) giode.Dimensions {
	e := b.s.Editor
	st := b.s.Canvas.Stats()
	page := e.Page()
	if b.page != page || b.rev != page.Rev() {
		b.page, b.rev, b.count = page, page.Rev(), countLayers(page.Children)
	}
	left := fmt.Sprintf("%s  ·  %d layers on page  ·  %d in file", page.Name, b.count, e.Doc.NodeCount())
	if n := e.SelectionCount(); n > 0 {
		left += fmt.Sprintf("  ·  %d selected", n)
	}
	right := fmt.Sprintf("%d drawn  ·  canvas %.1f ms", st.Drawn, float64(st.FrameTime.Microseconds())/1000)
	if path := e.Path; path != "" {
		right = path + "  ·  " + right
	}
	return b.panelView(left, right).Layout(gtx)
}
