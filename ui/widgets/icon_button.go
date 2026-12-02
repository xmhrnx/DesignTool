// Package widgets are the small controls the panels are built from.
package widgets

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/styles/properties"
)

// IconButton is a square, borderless button showing an icon, with a
// tooltip, that can show an on state. Create it once.
type IconButton struct {
	press   *giode.PressableElement
	tip     giode.Element
	icon    string
	size    int
	active  func() bool
	onClick func()
}

// NewIconButton returns a button for the named icon; label is its
// tooltip and accessible name.
func NewIconButton(icon, label string, onClick func()) *IconButton {
	b := &IconButton{icon: icon, size: 28, onClick: onClick}
	b.press = giode.Pressable(b.content).Label(label).OnClick(func(giode.ClickEvent) {
		if b.onClick != nil {
			b.onClick()
		}
	})
	b.tip = giode.Tooltip(b.press, label)
	return b
}

// Active sets a function reporting the on state.
func (b *IconButton) Active(fn func() bool) *IconButton {
	b.active = fn
	return b
}

// Size sets the button's side in dp.
func (b *IconButton) Size(dp int) *IconButton {
	b.size = dp
	return b
}

// SetIcon changes the icon.
func (b *IconButton) SetIcon(name string) { b.icon = name }

func (b *IconButton) content(s giode.PressState) giode.Element {
	on := b.active != nil && b.active()
	bg, fg := "transparent", "theme.text"
	switch {
	case on:
		bg, fg = "theme.active", "theme.primary"
	case s.Pressed:
		bg = "theme.fieldHover"
	case s.Hovered:
		bg = "theme.hover"
	}
	icon := b.size * 4 / 7
	return giode.Box(giode.Styles{Width: properties.Width(b.size), Height: properties.Height(b.size), BorderRadius: 6, Background: bg,
		Align: giode.AlignCenter, Justify: giode.JustifyCenter},
		giode.Icon(b.icon, giode.Styles{Width: properties.Width(icon), Height: properties.Height(icon), Color: fg}))
}

// Layout draws the button.
func (b *IconButton) Layout(gtx giode.Context) giode.Dimensions { return b.tip.Layout(gtx) }
