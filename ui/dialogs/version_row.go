package dialogs

import (
	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/session"
	"designtool/ui/widgets"
)

// versionRow is one saved version with its actions.
type versionRow struct {
	restore *widgets.TextButton
	remove  *widgets.IconButton
}

// versionRowFor keeps one row's buttons per version.
func versionRowFor(s *session.Session, id string) *versionRow {
	return giode.Keyed("version-row", id, func() *versionRow {
		return &versionRow{
			restore: widgets.NewTextButton("Restore", "history", false, func() { s.Error(s.Editor.RestoreVersion(id)) }),
			remove:  widgets.NewIconButton("trash", "Delete version", func() { s.Error(s.Editor.DeleteVersion(id)) }).Size(26),
		}
	})
}

func (r *versionRow) view(v *model.Version) giode.Element {
	by := widgets.TimeAgo(v.Created)
	if v.Author.Name != "" {
		by = v.Author.Name + " · " + by
	}
	return giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap,
		Padding: giode.SymmetricInset(8, 8), BorderRadius: 8, Background: "theme.field"},
		giode.Stack(giode.Styles{FlexGrow: 1, Gap: 2},
			giode.Text(v.Name, giode.Styles{Color: "theme.text", FontSize: 13, FontWeight: giode.FontWeightMedium, MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis}),
			giode.Text(by, giode.Styles{Color: "theme.muted", FontSize: 11})),
		r.restore, r.remove)
}
