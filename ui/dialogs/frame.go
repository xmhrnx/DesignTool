// Package dialogs are the app's modal windows: export, variables, the
// command palette, keyboard shortcuts and about.
package dialogs

import (
	"github.com/xmhrnx/giode"

	"designtool/ui/theme"
)

// panelStyles is the look of every dialog panel.
var panelStyles = giode.Styles{Background: "theme.panel", BorderRadius: 12, Padding: giode.UniformInset(20),
	BoxShadow: giode.BoxShadow{Y: 16, Blur: 48, Color: "#00000040"}}

// header is a dialog title with a close button.
func header(title string, close giode.Element) giode.Element {
	return giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
		giode.Box(giode.Styles{FlexGrow: 1, Width: -1}, giode.Text(title, giode.Styles{Color: "theme.text", FontSize: 16, FontWeight: giode.FontWeightSemiBold})),
		close)
}

// note is muted explanatory text.
func note(s string) giode.Element {
	return giode.Text(s, giode.Styles{Color: "theme.muted", FontSize: theme.FontBody, LineHeight: 18})
}
