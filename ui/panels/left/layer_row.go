package left

import (
	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/session"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// layerRow draws one row of the layers tree: icon, name (or the rename
// field) and the visibility and lock toggles.
func layerRow(s *session.Session, t *LayersTree, n *model.Node, st giode.TreeRowState) giode.Element {
	color := "theme.text"
	iconColor := "theme.muted"
	switch n.Type {
	case model.TypeComponent, model.TypeComponentSet, model.TypeInstance:
		color, iconColor = "#8b4dff", "#8b4dff"
	}
	if n.Hidden {
		color = "theme.subtle"
	}
	var name giode.Element
	if t.renaming == n.ID {
		name = t.renameField(n)
	} else {
		weight := giode.FontWeightNormal
		if n.Parent() == nil {
			weight = giode.FontWeightMedium
		}
		name = giode.Text(n.Name, theme.Ellipsis(giode.Styles{Color: color, FontSize: theme.FontBody, FontWeight: weight}))
	}
	kids := []giode.Element{
		giode.Icon(layerIcon(n), giode.Styles{Width: 14, Height: 14, Color: iconColor}),
		giode.Box(giode.Styles{FlexGrow: 1, Width: -1}, name),
	}
	if st.Hovered || n.Hidden || n.Locked {
		kids = append(kids, toggles(s, n)...)
	}
	return giode.Row(giode.Styles{Width: -1, Gap: 6, Align: giode.AlignCenter, Padding: giode.Inset{Right: 6}, Wrap: giode.WrapNoWrap}, kids...)
}

// toggles are the per-row eye and lock buttons.
func toggles(s *session.Session, n *model.Node) []giode.Element {
	id := n.ID
	e := s.Editor
	lock := giode.Keyed("layer-lock", id, func() *widgets.IconButton {
		return widgets.NewIconButton("unlock", "Lock", func() {
			e.Update(id, func(n *model.Node) { n.Locked = !n.Locked }, "locked")
		}).Size(22)
	})
	eye := giode.Keyed("layer-eye", id, func() *widgets.IconButton {
		return widgets.NewIconButton("eye", "Show or hide", func() {
			e.Update(id, func(n *model.Node) { n.Hidden = !n.Hidden }, "hidden")
		}).Size(22)
	})
	if n.Locked {
		lock.SetIcon("lock")
	} else {
		lock.SetIcon("unlock")
	}
	if n.Hidden {
		eye.SetIcon("eye-off")
	} else {
		eye.SetIcon("eye")
	}
	return []giode.Element{lock, eye}
}
