package left

import (
	"github.com/xmhrnx/giode"

	"designtool/ui/theme"
)

// assetTile is a clickable list entry with an icon, a title and a hint,
// kept per key.
func assetTile(scope, key any, icon, title, hint string, onClick func()) giode.Element {
	return giode.Keyed(scope, key, func() *giode.PressableElement {
		return giode.Pressable(func(st giode.PressState) giode.Element {
			bg := "transparent"
			if st.Hovered {
				bg = "theme.hover"
			}
			return giode.Row(giode.Styles{Width: -1, Padding: giode.SymmetricInset(10, 6), Gap: 10, Align: giode.AlignCenter,
				Background: bg, BorderRadius: 6, Wrap: giode.WrapNoWrap},
				giode.Box(giode.Styles{Width: 28, Height: 28, BorderRadius: 6, Background: "theme.field", Align: giode.AlignCenter, Justify: giode.JustifyCenter},
					giode.Icon(icon, giode.Styles{Width: 15, Height: 15, Color: "theme.muted"})),
				giode.Stack(giode.Styles{FlexGrow: 1, Width: -1, Gap: 1},
					giode.Text(title, theme.Ellipsis(theme.Body)),
					giode.Text(hint, theme.Ellipsis(theme.Subtle))))
		}).Label(title).OnClick(func(giode.ClickEvent) { onClick() })
	})
}

// heading is a small group title in a list.
func heading(s string) giode.Element {
	return giode.Box(giode.Styles{Padding: giode.Inset{Top: 12, Left: 12, Bottom: 4}},
		giode.Text(s, giode.Styles{Color: "theme.muted", FontSize: theme.FontSmall, FontWeight: giode.FontWeightSemiBold, TextTransform: giode.TextTransformUppercase}))
}
