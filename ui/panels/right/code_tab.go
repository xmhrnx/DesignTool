package right

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/components/scroll"
	"github.com/xmhrnx/giode/components/segmented"

	"designtool/internal/codegen"
	"designtool/ui/session"
	"designtool/ui/widgets"
)

// codeFormats are the formats the Code tab shows, in tab order.
var codeFormats = []codegen.Format{codegen.FormatHTML, codegen.FormatReact, codegen.FormatGiode, codegen.FormatSVG, codegen.FormatTokens}

// CodeTab shows generated code for the selection.
type CodeTab struct {
	s      *session.Session
	format *segmented.Control
	scroll *scroll.Scroll
	copy   *widgets.TextButton
	cache  codeCache
}

// codeCache keeps the last generated code until the document,
// selection or format change.
type codeCache struct {
	rev    uint64
	sel    string
	format codegen.Format
	text   string
	err    error
}

// NewCodeTab builds the tab once.
func NewCodeTab(s *session.Session) *CodeTab {
	c := &CodeTab{s: s}
	c.format = giode.Input.Segmented("HTML", "React", "Giode", "SVG", "Tokens")
	c.format.Styles(giode.Styles{Width: -1, FontSize: 11})
	c.copy = widgets.NewTextButton("Copy code", "copy", true, func() {
		if c.cache.text != "" {
			s.App.SetClipboard(c.cache.text)
			s.Notify("Code copied")
		}
	})
	c.scroll = giode.Scroll(c.code, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}}).Axis(giode.Vertical | giode.Horizontal)
	return c
}

// generate refreshes the cached code when something changed.
func (c *CodeTab) generate() {
	e := c.s.Editor
	f := codeFormats[c.format.Selected()]
	sel := ""
	for _, id := range e.Selection() {
		sel += id + ","
	}
	if c.cache.rev == e.Doc.Rev() && c.cache.sel == sel && c.cache.format == f && c.cache.text != "" {
		return
	}
	c.cache = codeCache{rev: e.Doc.Rev(), sel: sel, format: f}
	nodes := e.TopLevelSelection()
	if len(nodes) == 0 && f != codegen.FormatTokens {
		c.cache.text = ""
		return
	}
	out, err := codegen.Export(e.Doc, nodes, f, codegen.Options{})
	if err != nil {
		c.cache.err = err
		return
	}
	c.cache.text = out.Primary
	if f == codegen.FormatHTML && len(out.Files) > 0 {
		c.cache.text = out.Files[0].Content
		for _, file := range out.Files[1:] {
			c.cache.text += "\n\n/* " + file.Name + " */\n" + file.Content
		}
	}
}

func (c *CodeTab) code() giode.Element {
	switch {
	case c.cache.err != nil:
		return widgets.Empty(c.cache.err.Error())
	case c.cache.text == "":
		return widgets.Empty("Select layers to see their code.")
	}
	return giode.Box(giode.Styles{Padding: giode.UniformInset(12)},
		giode.Text(c.cache.text, giode.Styles{FontFamily: "Go Mono", FontSize: 11, LineHeight: 16, Color: "theme.text"}).Selectable("code-view"))
}

// Layout draws the tab.
func (c *CodeTab) Layout(gtx giode.Context) giode.Dimensions {
	c.generate()
	return giode.Stack(giode.Styles{Width: -1, Height: -1},
		giode.Stack(giode.Styles{Width: -1, Padding: giode.UniformInset(10), Gap: 8}, c.format, c.copy),
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1, Background: "theme.code"}, c.scroll),
	).Layout(gtx)
}
