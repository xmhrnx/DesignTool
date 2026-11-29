package svg

import (
	"fmt"

	"designtool/internal/importer/svg/css"
	"designtool/internal/importer/svg/xmltree"
	"designtool/internal/model"
)

// maxUseDepth bounds <use> nesting so reference cycles terminate.
const maxUseDepth = 16

// converter holds the state of one import.
type converter struct {
	byID     map[string]*xmltree.Element
	sheet    css.Sheet
	images   map[string][]byte
	warnings []string
	warned   map[string]bool
	viewW    float64 // viewport size, for percentage lengths
	viewH    float64
	useDepth int
	named    map[*model.Node]bool // layers already named after an element id
}

// newConverter indexes the document's ids and style sheets.
func newConverter(root *xmltree.Element) *converter {
	c := &converter{
		byID:   map[string]*xmltree.Element{},
		images: map[string][]byte{},
		warned: map[string]bool{},
		named:  map[*model.Node]bool{},
	}
	root.Walk(func(e *xmltree.Element) {
		if id := e.Attr("id"); id != "" {
			if _, dup := c.byID[id]; dup {
				c.warnf("duplicate id %q; the first element keeps it", id)
				return
			}
			c.byID[id] = e
		}
		if e.Name == "style" {
			for _, w := range c.sheet.Parse(e.InnerText()) {
				c.warnf("%s", w)
			}
		}
	})
	return c
}

// warnf records a warning once.
func (c *converter) warnf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if c.warned[msg] {
		return
	}
	c.warned[msg] = true
	c.warnings = append(c.warnings, msg)
}
