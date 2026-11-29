package theme

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/components/dropdown"
	"github.com/xmhrnx/giode/components/menu"
)

// menuStyles make menus white (the panel color) in light mode and
// follow the theme in dark mode.
var menuStyles = giode.Styles{Background: "theme.panel", Color: "theme.text", BorderColor: "theme.border", BorderRadius: 8}

// Menu returns an empty menu in the app's colors.
func Menu() *menu.Menu {
	return giode.Menu(menuStyles).HoverColor("theme.hover").SeparatorColor("theme.divider").DisabledColor("theme.subtle")
}

// SelectStyles is the look of dropdown fields; their option panel takes
// the same background, so it's the panel color with a border.
var SelectStyles = giode.Styles{
	FontSize: FontBody, Color: "theme.text", Background: "theme.panel", BorderColor: "theme.border",
	BorderRadius: 5, Padding: giode.SymmetricInset(8, 5), Width: -1,
}

// Select returns a dropdown in the app's colors.
func Select(options ...string) *dropdown.Select {
	return giode.Input.Select(SelectStyles, options...).HoverColor("theme.hover")
}
