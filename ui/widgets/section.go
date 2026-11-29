package widgets

import (
	"github.com/xmhrnx/giode"

	"designtool/ui/theme"
)

// Section is an inspector block: a title row with optional actions on
// the right, then its rows.
func Section(title string, actions []giode.Element, rows ...giode.Element) giode.Element {
	head := []giode.Element{giode.Box(giode.Styles{FlexGrow: 1}, giode.Text(title, theme.Strong))}
	head = append(head, actions...)
	kids := []giode.Element{giode.Row(giode.Styles{Width: -1, Height: 28, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, head...)}
	kids = append(kids, rows...)
	return giode.Stack(giode.Styles{Width: -1},
		giode.Stack(giode.Styles{Width: -1, Gap: 6, Padding: giode.Inset{Top: 8, Right: 12, Bottom: 12, Left: 12}}, kids...),
		giode.Divider(giode.Styles{Color: "theme.divider"}),
	)
}

// Grid2 lays fields out two per row.
func Grid2(kids ...giode.Element) giode.Element {
	return giode.Grid(giode.Styles{GridColumns: "1fr 1fr", Gap: 8, RowGap: 6, Width: -1}, kids...)
}

// Labeled puts a small label left of a control.
func Labeled(label string, control giode.Element) giode.Element {
	return giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
		giode.Box(giode.Styles{Width: 64}, giode.Text(label, theme.Small)),
		giode.Box(giode.Styles{FlexGrow: 1}, control),
	)
}

// Empty is a muted hint line.
func Empty(text string) giode.Element {
	return giode.Box(giode.Styles{Padding: giode.SymmetricInset(12, 10)}, giode.Text(text, theme.Subtle))
}
