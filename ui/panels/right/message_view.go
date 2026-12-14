package right

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/internal/model"
	"designtool/ui/theme"
)

// messageView draws one comment: avatar, name, time and text.
func messageView(m model.Message, compact bool) giode.Element {
	text := giode.Styles{Color: "theme.text", FontSize: theme.FontBody, LineHeight: 17, Width: -1}
	if compact {
		text.MaxLines = 3
		text.TextOverflow = giode.TextOverflowEllipsis
	}
	return messageRow(m, text)
}
