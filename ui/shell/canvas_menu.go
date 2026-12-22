package shell

import (
	"designtool/ui/theme"
	"github.com/xmhrnx/giode/v2/ui/components/menu"

	"designtool/ui/commands"
)

// canvasMenuItems are the right-click menu's commands; "" separates.
var canvasMenuItems = []string{
	"edit.copy", "edit.cut", "edit.paste", "edit.duplicate", "edit.delete", "",
	"edit.copyStyle", "edit.pasteStyle", "",
	"arrange.group", "arrange.frame", "arrange.ungroup", "insert.autolayout", "",
	"arrange.union", "arrange.subtract", "arrange.intersect", "arrange.exclude", "edit.flatten", "",
	"arrange.front", "arrange.forward", "arrange.backward", "arrange.back", "",
	"insert.component", "insert.detach", "",
	"arrange.flipH", "arrange.flipV", "arrange.lock", "arrange.hide", "",
	"view.fitSelection", "file.export",
}

// NewCanvasMenu builds the canvas's right-click menu once.
func NewCanvasMenu(reg *commands.Registry) *menu.Menu {
	m := theme.Menu()
	for _, id := range canvasMenuItems {
		if id == "" {
			m.Separator()
			continue
		}
		c := reg.Get(id)
		m.Item(c.Label, func() { reg.Exec(c.ID) })
		if c.Shortcut != "" {
			m.Shortcut(c.Shortcut)
		}
	}
	return m
}
