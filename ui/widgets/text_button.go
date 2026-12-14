package widgets

import "github.com/xmhrnx/giode/v2"

// TextButton is a compact button with a label and an optional icon.
// Primary buttons are filled with the accent color.
type TextButton struct {
	press   *giode.PressableElement
	label   string
	icon    string
	primary bool
}

// NewTextButton returns a button; create it once.
func NewTextButton(label, icon string, primary bool, onClick func()) *TextButton {
	b := &TextButton{label: label, icon: icon, primary: primary}
	b.press = newTextButtonPressable(b).Label(label).OnClick(func(giode.ClickEvent) { onClick() })
	return b
}

// SetLabel changes the label.
func (b *TextButton) SetLabel(s string) { b.label = s }

func (b *TextButton) content(s giode.PressState) giode.Element {
	bg, fg, border := "theme.field", "theme.text", "transparent"
	if b.primary {
		bg, fg = "theme.primary", "theme.onprimary"
	}
	if s.Hovered && !b.primary {
		bg = "theme.fieldHover"
	}
	if s.Hovered && b.primary {
		bg = giode.Mix("theme.primary", "#000000", 0.12)
	}
	return b.contentView(bg, border, fg)
}

// Layout draws the button.
func (b *TextButton) Layout(gtx giode.Context) giode.Dimensions { return b.press.Layout(gtx) }
