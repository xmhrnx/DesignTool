package present

import (
	"github.com/xmhrnx/giode"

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
		return giode.Pressable(func(s giode.PressState) giode.Element {
			bg, fg := "transparent", "theme.muted"
			if t.p.current == id {
				bg, fg = "theme.active", "theme.primary"
			} else if s.Hovered {
				bg = "theme.hover"
			}
			return giode.Box(giode.Styles{Padding: giode.SymmetricInset(10, 5), BorderRadius: 6, Background: bg},
				giode.Text(name, giode.Styles{Color: fg, FontSize: 12}))
		}).Label(name).OnClick(func(giode.ClickEvent) { t.p.Start(id) })
	})
}

// Layout draws the strip.
func (t *toolbar) Layout(gtx giode.Context) giode.Dimensions {
	kids := []giode.Element{t.back, t.restart, giode.Box(giode.Styles{Width: 8})}
	for i, f := range flows(t.p.s) {
		if i == 8 {
			break
		}
		kids = append(kids, t.flowButton(f.ID, f.Name))
	}
	return giode.Row(giode.Styles{Width: -1, Height: 44, Padding: giode.SymmetricInset(12, 0), Gap: 4, Align: giode.AlignCenter,
		Background: "theme.chrome", Wrap: giode.WrapNoWrap},
		giode.Row(giode.Styles{FlexGrow: 1, Width: -1, Gap: 4, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, kids...),
		giode.Text("Esc to leave", giode.Styles{Color: "theme.muted", FontSize: 11}),
		giode.Box(giode.Styles{Width: 8}), t.exit,
	).Layout(gtx)
}
