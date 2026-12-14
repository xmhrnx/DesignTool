package right

import (
	"slices"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"designtool/internal/codegen"
	"designtool/ui/session"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// codeFormats are the formats the Code tab offers, in menu order.
var codeFormats = []codegen.Format{codegen.FormatHTML, codegen.FormatCSS, codegen.FormatReact, codegen.FormatGiode, codegen.FormatSVG, codegen.FormatTokens}

// CodeTab shows generated code for the selection.
type CodeTab struct {
	s      *session.Session
	format *dropdown.Select
	scroll *scroll.Scroll
	copy   *widgets.TextButton
	cache  codeCache
}

// codeCache keeps the last generated code until the document,
// selection or format change.
type codeCache struct {
	rev    uint64
	sel    []string
	format codegen.Format
	text   string
	err    error
}

// NewCodeTab builds the tab once.
func NewCodeTab(s *session.Session) *CodeTab {
	c := &CodeTab{s: s}
	// Two different files can have the same revision and selection.
	s.Editor.OnReplace(func() { c.cache = codeCache{} })
	c.format = theme.Select("HTML", "CSS", "React (TSX)", "Giode (Go)", "SVG", "Design tokens (JSON)")
	c.copy = widgets.NewTextButton("Copy", "copy", true, func() {
		if c.cache.text != "" {
			s.App.SetClipboard(c.cache.text)
			s.Notify("Code copied")
		}
	})
	c.scroll = newCodeTabScroll(c).Axis(giode.Vertical | giode.Horizontal)
	return c
}

// generate refreshes the cached code when something changed.
func (c *CodeTab) generate() {
	e := c.s.Editor
	f := codeFormats[c.format.Selected()]
	sel := e.Selection()
	if c.cache.rev == e.Doc.Rev() && slices.Equal(c.cache.sel, sel) && c.cache.format == f {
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
	switch {
	case f == codegen.FormatHTML && len(out.Files) > 0:
		c.cache.text = out.Files[0].Content
	case f == codegen.FormatReact:
		for _, file := range out.Files[1:] {
			c.cache.text += "\n\n/* " + file.Name + " */\n" + file.Content
		}
	}
}

func (c *CodeTab) code() giode.Element {
	switch {
	case c.cache.err != nil:
		return c.exportError()
	case c.cache.text == "":
		return c.noSelection()
	}
	return c.codeView()
}

// Layout draws the tab.
func (c *CodeTab) Layout(gtx giode.Context) giode.Dimensions {
	c.generate()
	return c.panelView().Layout(gtx)
}
