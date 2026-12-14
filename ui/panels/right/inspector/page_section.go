package inspector

import (
	"designtool/internal/model"
	"designtool/ui/widgets"
)

// pageSection is shown with nothing selected: the page color and the
// document's variables and styles.
type pageSection struct {
	bg        *widgets.ColorField
	variables *widgets.TextButton
}

func newPageSection(c ctx, showVariables func()) *pageSection {
	p := &pageSection{}
	p.bg = widgets.NewColorField(func() (model.Color, bool) { return c.ed().Page().Background, true },
		func(col model.Color) { c.ed().SetPageBackground(c.ed().PageID, col) }).Palette(c.docColors)
	p.variables = widgets.NewTextButton("Open variables", "variable", false, showVariables)
	return p
}
