package theme

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/dropdown"
	"github.com/xmhrnx/giode/ui/components/menu"
)

// menuStyles make menus white (the panel color) in light mode and
// follow the theme in dark mode.
var menuStyles = giode.Styles{Background: "theme.panel", Color: "theme.text", BorderColor: "theme.border", BorderRadius: 8}

// Menu returns an empty menu in the app's colors.
func Menu() *menu.Menu {
	return giode.Menu(menuStyles).HoverColor("theme.hover").SeparatorColor("theme.divider").DisabledColor("theme.subtle")
}

// SelectStyles is the look of dropdown fields: filled like the other
// inspector fields.
var SelectStyles = giode.Styles{
	FontSize: FontBody, Color: "theme.text", Background: "theme.field", BorderColor: "transparent",
	BorderRadius: 5, Padding: giode.SymmetricInset(8, 5), Width: -1,
}

// selectList is the open option list: a panel like the menus.
var selectList = giode.Styles{Background: "theme.panel", Color: "theme.text", BorderColor: "theme.border", BorderWidth: 1, BorderRadius: 8,
	BoxShadow: giode.BoxShadow{Y: 6, Blur: 20, Color: "#0000001f"}}

// Select returns a dropdown in the app's colors.
func Select(options ...string) *dropdown.Select {
	return giode.Input.Select(SelectStyles, options...).ListStyles(selectList).HoverColor("theme.hover")
}
