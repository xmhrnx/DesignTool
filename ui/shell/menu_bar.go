// Package shell is the window chrome around the canvas: the top bar
// with menus and tools, and the status bar.
package shell

import (
	"path/filepath"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/menu"

	"designtool/internal/prefs"
	"designtool/ui/commands"
	"designtool/ui/theme"
)

// menuGroups are the menus of the menu bar, in order.
var menuGroups = []string{"File", "Edit", "View", "Insert", "Arrange", "Help"}

// MenuBar is the row of application menus built from the commands.
type MenuBar struct {
	bar      *menu.Bar
	triggers []giode.Element
}

// NewMenuBar builds the menus once.
func NewMenuBar(reg *commands.Registry) *MenuBar {
	m := &MenuBar{bar: giode.MenuBar()}
	for _, g := range menuGroups {
		m.triggers = append(m.triggers, m.bar.Add(buildMenu(reg, g), menuButton(g)))
	}
	return m
}

func buildMenu(reg *commands.Registry, group string) *menu.Menu {
	mn := theme.Menu()
	prevSection := ""
	for _, c := range reg.Group(group) {
		cmd := c
		if sec := section(cmd.ID); prevSection != "" && sec != prevSection {
			mn.Separator()
		} else if prevSection == "" {
			prevSection = section(cmd.ID)
		}
		prevSection = section(cmd.ID)
		run := func() { reg.Exec(cmd.ID) }
		if cmd.Checked != nil {
			mn.CheckItem(cmd.Label, cmd.Checked, run)
		} else {
			mn.Item(cmd.Label, run)
		}
		if cmd.Shortcut != "" {
			mn.Shortcut(cmd.Shortcut)
		}
	}
	if group == "File" {
		if recent := prefs.Recent(); len(recent) > 0 {
			sub := theme.Menu()
			for _, path := range recent {
				p := path
				sub.Item(filepath.Base(p), func() { reg.OpenRecent(p) })
			}
			mn.Separator()
			mn.SubMenu("Open recent", sub)
		}
	}
	if group == "Insert" {
		mn.Separator()
		tools := theme.Menu()
		for _, c := range reg.Group("Tools") {
			cmd := c
			tools.Item(cmd.Label, cmd.Run).Shortcut(cmd.Shortcut)
		}
		mn.SubMenu("Tools", tools)
	}
	return mn
}

// section is the part of a command ID before the dot, used to place
// separators between kinds of commands in a menu.
func section(id string) string {
	for i := range id {
		if id[i] == '.' {
			return id[:i]
		}
	}
	return id
}

// menuButton is a flat menu title.
func menuButton(label string) giode.Element {
	return giode.Pressable(func(s giode.PressState) giode.Element {
		bg := "transparent"
		if s.Hovered || s.Pressed {
			bg = "theme.hover"
		}
		return giode.Box(giode.Styles{Padding: giode.SymmetricInset(8, 5), BorderRadius: 5, Background: bg},
			giode.Text(label, giode.Styles{Color: "theme.text", FontSize: theme.FontBody}))
	}).Label(label + " menu")
}

// Layout draws the menu titles.
func (m *MenuBar) Layout(gtx giode.Context) giode.Dimensions {
	return giode.Row(giode.Styles{Gap: 0, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, m.triggers...).Layout(gtx)
}
