package shell

import (
	"fmt"

	"github.com/xmhrnx/giode"

	"designtool/ui/commands"
	"designtool/ui/session"
	"designtool/ui/theme"
)

// ZoomMenu shows the zoom level and opens zoom commands.
type ZoomMenu struct {
	s       *session.Session
	trigger giode.Element
}

// NewZoomMenu builds the menu once.
func NewZoomMenu(s *session.Session, reg *commands.Registry) *ZoomMenu {
	z := &ZoomMenu{s: s}
	m := theme.Menu()
	for _, id := range []string{"view.zoomIn", "view.zoomOut", "view.zoom100", "view.fit", "view.fitSelection"} {
		c := reg.Get(id)
		m.Item(c.Label, func() { reg.Exec(c.ID) }).Shortcut(c.Shortcut)
	}
	m.Separator()
	for _, p := range []float64{0.25, 0.5, 2, 4} {
		lvl := p
		m.Item(fmt.Sprintf("%d%%", int(p*100)), func() { s.Canvas.SetZoom(lvl) })
	}
	z.trigger = m.Trigger(giode.Pressable(z.label).Label("Zoom"))
	return z
}

func (z *ZoomMenu) label(s giode.PressState) giode.Element {
	bg := "transparent"
	if s.Hovered {
		bg = "theme.hover"
	}
	return giode.Row(giode.Styles{Padding: giode.SymmetricInset(8, 5), BorderRadius: 5, Background: bg, Gap: 2, Align: giode.AlignCenter},
		giode.Text(fmt.Sprintf("%d%%", int(z.s.Canvas.Zoom()*100+0.5)), giode.Styles{Color: "theme.text", FontSize: theme.FontBody}),
		giode.Icon("chevron-down", giode.Styles{Width: 12, Height: 12, Color: "theme.muted"}))
}

// Layout draws the zoom button.
func (z *ZoomMenu) Layout(gtx giode.Context) giode.Dimensions { return z.trigger.Layout(gtx) }
