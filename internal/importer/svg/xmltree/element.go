// Package xmltree parses XML into a small element tree that keeps
// character data in document order, for the SVG importer.
package xmltree

import "strings"

// TextName is the Name of the pseudo elements that hold character data.
const TextName = "#text"

// Element is one XML element or, when Name is TextName, a run of
// character data. Attribute keys are local names without namespace
// prefixes, so xlink:href is stored as "href".
type Element struct {
	Name     string
	Attrs    map[string]string
	Children []*Element
	Text     string
}

// Attr returns the attribute value, "" when absent.
func (e *Element) Attr(name string) string { return e.Attrs[name] }

// Has reports whether the attribute is present.
func (e *Element) Has(name string) bool {
	_, ok := e.Attrs[name]
	return ok
}

// Elements returns the child elements, skipping character data.
func (e *Element) Elements() []*Element {
	var out []*Element
	for _, c := range e.Children {
		if c.Name != TextName {
			out = append(out, c)
		}
	}
	return out
}

// InnerText concatenates all character data below e.
func (e *Element) InnerText() string {
	var b strings.Builder
	e.writeText(&b)
	return b.String()
}

func (e *Element) writeText(b *strings.Builder) {
	if e.Name == TextName {
		b.WriteString(e.Text)
		return
	}
	for _, c := range e.Children {
		c.writeText(b)
	}
}

// Walk calls fn for e and every element below it, depth first.
func (e *Element) Walk(fn func(*Element)) {
	if e.Name == TextName {
		return
	}
	fn(e)
	for _, c := range e.Children {
		c.Walk(fn)
	}
}
