package left

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/internal/model"
	"designtool/ui/session"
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
		name = layerRowText(n, color, weight)
	}
	return layerRowView(s, n, iconColor, name, st.Hovered || n.Hidden || n.Locked)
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
