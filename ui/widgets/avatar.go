package widgets

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/styles/properties"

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
	return giode.Box(giode.Styles{Width: properties.Width(size), Height: properties.Height(size), BorderRadius: properties.BorderRadius(size / 2),
		Background: color, Align: giode.AlignCenter, Justify: giode.JustifyCenter},
		giode.Text(label, giode.Styles{Color: "#ffffff", FontSize: properties.FontSize(float32(size) * 0.42), FontWeight: giode.FontWeightBold}))
}
