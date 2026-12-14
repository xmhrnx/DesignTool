package left

import (
	"github.com/xmhrnx/giode/v2"
)

// Keep pointer state while refreshing the displayed data on each frame.
// A rename or an instance count change does not change the asset ID.
func assetTile(scope, key any, icon, title, hint string, onClick func()) giode.Element {
	button := giode.Keyed(scope, key, newAssetButton)
	return button.Content(func(st giode.PressState) giode.Element {
		bg := "transparent"
		if st.Hovered {
			bg = "theme.hover"
		}
		return assetTileView(bg, icon, title, hint)
	}).Label(title).OnClick(func(giode.ClickEvent) { onClick() })
}
