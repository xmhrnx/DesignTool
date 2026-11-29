package svgdom

import (
	"html"
	"strings"
)

// Flavor picks how attributes are spelled.
type Flavor int

// Flavors.
const (
	// SVG writes attributes as in SVG files: stroke-width, xlink-free href.
	SVG Flavor = iota
	// JSX writes React attribute names: strokeWidth, className.
	JSX
)

// Render writes n and its subtree, indenting each level by indent
// starting at depth.
func Render(n *Node, f Flavor, indent string, depth int) string {
	var b strings.Builder
	write(&b, n, f, indent, depth)
	return b.String()
}

func write(b *strings.Builder, n *Node, f Flavor, indent string, depth int) {
	pad := strings.Repeat(indent, depth)
	b.WriteString(pad + "<" + n.Tag)
	for _, a := range n.Attrs {
		b.WriteString(" " + AttrName(a.Name, f) + `="` + html.EscapeString(a.Value) + `"`)
	}
	if n.Text == "" && len(n.Children) == 0 {
		b.WriteString(" />\n")
		return
	}
	b.WriteString(">")
	if n.Text != "" {
		b.WriteString(escapeText(n.Text, f))
	}
	if len(n.Children) > 0 {
		b.WriteString("\n")
		for _, c := range n.Children {
			write(b, c, f, indent, depth+1)
		}
		b.WriteString(pad)
	}
	b.WriteString("</" + n.Tag + ">\n")
}

// escapeText escapes character content; JSX also needs braces escaped.
func escapeText(s string, f Flavor) string {
	s = html.EscapeString(s)
	if f == JSX {
		s = strings.NewReplacer("{", "&#123;", "}", "&#125;").Replace(s)
	}
	return s
}
