package inspector

import (
	"fmt"

	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/widgets"
)

// pageSection is shown with nothing selected: the page color and the
// document's variables and styles.
type pageSection struct {
	c         ctx
	bg        *widgets.ColorField
	variables *widgets.TextButton
}

func newPageSection(c ctx, showVariables func()) *pageSection {
	p := &pageSection{c: c}
	p.bg = widgets.NewColorField(func() (model.Color, bool) { return c.ed().Page().Background, true },
		func(col model.Color) { c.ed().SetPageBackground(c.ed().PageID, col) }).Palette(c.docColors)
	p.variables = widgets.NewTextButton("Open variables", "variable", false, showVariables)
	return p
}

func (p *pageSection) view() giode.Element {
	d := p.c.ed().Doc
	return giode.Stack(giode.Styles{Width: -1},
		widgets.Section("Page", nil, p.bg),
		widgets.Section("Variables", nil,
			giode.Text(fmt.Sprintf("%d variables in %d collections", len(d.Variables), len(d.Collections)), giode.Styles{Color: "theme.muted", FontSize: 12}),
			p.variables),
		widgets.Section("Tips", nil,
			giode.Text("Press F for a frame, R for a rectangle, T for text. Hold space to pan, Ctrl+scroll to zoom. "+
				"AI agents can build designs through the MCP server shown in the top bar.",
				giode.Styles{Color: "theme.muted", FontSize: 12, LineHeight: 18})),
	)
}
