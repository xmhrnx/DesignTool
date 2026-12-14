package theme

import "github.com/xmhrnx/giode/v2"

// Shared sizes, in dp.
const (
	TopBarHeight    = 44
	StatusBarHeight = 24
	LeftPanelWidth  = 248
	RightPanelWidth = 300
	RowHeight       = 28
	FontSmall       = 11
	FontBody        = 12
	FontTitle       = 13
)

// Text styles.
var (
	Body   = giode.Styles{Color: "theme.text", FontSize: FontBody}
	Small  = giode.Styles{Color: "theme.muted", FontSize: FontSmall}
	Strong = giode.Styles{Color: "theme.text", FontSize: FontBody, FontWeight: giode.FontWeightSemiBold}
	Title  = giode.Styles{Color: "theme.text", FontSize: FontTitle, FontWeight: giode.FontWeightSemiBold}
	Subtle = giode.Styles{Color: "theme.subtle", FontSize: FontSmall}
)

// Field is the style of compact inspector inputs.
var Field = giode.Styles{
	FontSize: FontBody, Color: "theme.text", Background: "theme.field", BorderColor: "transparent",
	BorderRadius: 5, Padding: giode.SymmetricInset(6, 4), Width: -1,
}

// Panel is the background of the side panels.
var Panel = giode.Styles{Background: "theme.panel", Height: -1}

// Ellipsis cuts one line of text with "…".
func Ellipsis(st giode.Styles) giode.Styles {
	st.MaxLines = 1
	st.TextOverflow = giode.TextOverflowEllipsis
	return st
}
