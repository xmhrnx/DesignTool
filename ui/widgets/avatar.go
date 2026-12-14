package widgets

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/internal/model"
	"designtool/internal/team"
)

// Avatar is a colored circle with a person's initial, or "AI" for an
// agent.
func Avatar(name string, kind model.AuthorKind, color string, size int) giode.Element {
	if color == "" {
		color = team.ColorFor(name)
	}
	label := ""
	for _, r := range name {
		label = string(r)
		break
	}
	if kind == model.AuthorAgent {
		label = "AI"
	}
	return avatarView(size, color, label)
}
