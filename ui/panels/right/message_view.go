package right

import (
	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// messageView draws one comment: avatar, name, time and text.
func messageView(m model.Message, compact bool) giode.Element {
	name := []giode.Element{giode.Text(m.Author.Name, theme.Strong)}
	if m.Author.Kind == model.AuthorAgent {
		name = append(name, giode.Box(giode.Styles{Padding: giode.SymmetricInset(5, 1), BorderRadius: 4, Background: "theme.active"},
			giode.Text("AI", giode.Styles{Color: "theme.primary", FontSize: 9, FontWeight: giode.FontWeightBold})))
	}
	name = append(name, giode.Text(widgets.TimeAgo(m.Time), theme.Subtle))
	text := giode.Styles{Color: "theme.text", FontSize: theme.FontBody, LineHeight: 17, Width: -1}
	if compact {
		text.MaxLines = 3
		text.TextOverflow = giode.TextOverflowEllipsis
	}
	return giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignStart, Wrap: giode.WrapNoWrap},
		widgets.Avatar(m.Author.Name, m.Author.Kind, "", 24),
		giode.Stack(giode.Styles{FlexGrow: 1, Width: -1, Gap: 3},
			giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter}, name...),
			giode.Text(m.Text, text)))
}
