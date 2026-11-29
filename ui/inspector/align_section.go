package inspector

import (
	"github.com/xmhrnx/giode"

	"designtool/ui/commands"
	"designtool/ui/widgets"
)

// alignSection is the row of align and distribute buttons.
type alignSection struct {
	buttons []giode.Element
}

func newAlignSection(reg *commands.Registry) *alignSection {
	a := &alignSection{}
	for _, id := range []string{"align.left", "align.hcenter", "align.right", "align.top", "align.vcenter", "align.bottom", "align.distH", "align.distV"} {
		c := reg.Get(id)
		a.buttons = append(a.buttons, widgets.NewIconButton(c.Icon, c.Label+"  "+giode.FormatShortcut(c.Shortcut), func() { reg.Exec(c.ID) }).Size(26))
	}
	return a
}

func (a *alignSection) view() giode.Element {
	return giode.Box(giode.Styles{Width: -1, Padding: giode.SymmetricInset(8, 6)},
		giode.Row(giode.Styles{Width: -1, Justify: giode.JustifySpaceBetween, Wrap: giode.WrapNoWrap}, a.buttons...))
}
