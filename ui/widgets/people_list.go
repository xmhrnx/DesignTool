package widgets

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/internal/model"
	"designtool/internal/team"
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
		rows = append(rows, participantRow(p, name, detail))
	}
	if len(rows) == 0 {
		return emptyList()
	}
	return participantList(rows)
}
