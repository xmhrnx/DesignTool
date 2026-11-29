package shell

import (
	"fmt"

	"github.com/xmhrnx/giode"

	"designtool/ui/session"
	"designtool/ui/theme"
)

// StatusBar shows document stats, the selection and render timing.
type StatusBar struct {
	s *session.Session
}

// NewStatusBar returns the status bar.
func NewStatusBar(s *session.Session) *StatusBar { return &StatusBar{s: s} }

// Layout draws the bar.
func (b *StatusBar) Layout(gtx giode.Context) giode.Dimensions {
	e := b.s.Editor
	st := b.s.Canvas.Stats()
	page := e.Page()
	left := fmt.Sprintf("%s  ·  %d layers on page  ·  %d in file", page.Name, countLayers(page.Children), e.Doc.NodeCount())
	if n := len(e.Selection()); n > 0 {
		left += fmt.Sprintf("  ·  %d selected", n)
	}
	right := fmt.Sprintf("%d drawn  ·  canvas %.1f ms", st.Drawn, float64(st.FrameTime.Microseconds())/1000)
	if path := e.Path; path != "" {
		right = path + "  ·  " + right
	}
	return giode.Stack(giode.Styles{Width: -1},
		giode.Divider(giode.Styles{Color: "theme.border"}),
		giode.Row(giode.Styles{Width: -1, Height: theme.StatusBarHeight, Padding: giode.SymmetricInset(12, 0), Align: giode.AlignCenter,
			Background: "theme.chrome", Justify: giode.JustifySpaceBetween, Wrap: giode.WrapNoWrap},
			giode.Text(left, theme.Ellipsis(theme.Subtle)),
			giode.Text(right, theme.Ellipsis(theme.Subtle)),
		),
	).Layout(gtx)
}
