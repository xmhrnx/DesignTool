package dialogs

import (
	"github.com/xmhrnx/giode/v2"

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
			restore: restoreVersionButton(func() { s.Error(s.Editor.RestoreVersion(id)) }),
			remove:  deleteVersionButton(func() { s.Error(s.Editor.DeleteVersion(id)) }),
		}
	})
}

func (r *versionRow) view(v *model.Version) giode.Element {
	by := widgets.TimeAgo(v.Created)
	if v.Author.Name != "" {
		by = v.Author.Name + " · " + by
	}
	return r.sectionView(v, by)
}
