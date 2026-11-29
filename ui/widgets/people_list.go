package widgets

import (
	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/internal/team"
	"designtool/ui/theme"
)

// PeopleList shows the participants of a session, one per row.
func PeopleList(list []team.Participant, me string) giode.Element {
	var rows []giode.Element
	for _, p := range list {
		detail := "here"
		switch {
		case p.Host:
			detail = "host"
		case p.Kind == model.AuthorAgent && p.Action != "":
			detail = "AI agent · last: " + p.Action
		case p.Kind == model.AuthorAgent:
			detail = "AI agent"
		}
		name := p.Name
		if p.ID == me {
			name += " (you)"
		}
		rows = append(rows, giode.Row(giode.Styles{Width: -1, Gap: 10, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			Avatar(p.Name, p.Kind, p.Color, 26),
			giode.Stack(giode.Styles{FlexGrow: 1, Width: -1, Gap: 1},
				giode.Text(name, theme.Ellipsis(theme.Body)),
				giode.Text(detail, theme.Ellipsis(theme.Subtle)))))
	}
	if len(rows) == 0 {
		return giode.Text("Nobody else yet.", theme.Subtle)
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: 8}, rows...)
}
