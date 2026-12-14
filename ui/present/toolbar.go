package present

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/ui/widgets"
)

// toolbar is the strip above the stage: the frame's name, its flows,
// back, restart and close.
type toolbar struct {
	p       *Player
	back    *widgets.IconButton
	restart *widgets.IconButton
	exit    *widgets.TextButton
}

func newToolbar(p *Player) *toolbar {
	t := &toolbar{p: p}
	t.back = widgets.NewIconButton("undo", "Back", func() {
		if n := len(p.history); n > 0 || p.overlay != "" {
			p.do(backAction)
		}
	}).Size(28)
	t.restart = widgets.NewIconButton("rotate", "Restart", p.Restart).Size(28)
	t.exit = widgets.NewTextButton("Close", "close", false, p.Exit)
	return t
}

// flowButton jumps to a frame.
func (t *toolbar) flowButton(id, name string) giode.Element {
	return giode.Keyed("flow-btn", id, func() *giode.PressableElement {
		return flowTrigger(func(s giode.PressState) giode.Element {
			bg, fg := "transparent", "theme.muted"
			if t.p.current == id {
				bg, fg = "theme.active", "theme.primary"
			} else if s.Hovered {
				bg = "theme.hover"
			}
			return t.flowButtonView(bg, name, fg)
		}).Label(name).OnClick(func(giode.ClickEvent) { t.p.Start(id) })
	})
}

// Layout draws the strip.
func (t *toolbar) Layout(gtx giode.Context) giode.Dimensions {
	var kids []giode.Element
	for i, f := range flows(t.p.s) {
		if i == 8 {
			break
		}
		kids = append(kids, t.flowButton(f.ID, f.Name))
	}
	return t.controls(kids).Layout(gtx)
}
