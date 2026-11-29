package svgdom

// Node is an SVG element; Text is escaped character content written
// before the children.
type Node struct {
	Tag      string
	Attrs    []Attr
	Text     string
	Children []*Node
}

// El builds a node from a tag and name/value pairs; a pair with an empty
// value is skipped.
func El(tag string, pairs ...string) *Node {
	n := &Node{Tag: tag}
	for i := 0; i+1 < len(pairs); i += 2 {
		n.Set(pairs[i], pairs[i+1])
	}
	return n
}

// Set adds an attribute unless value is empty, and returns n.
func (n *Node) Set(name, value string) *Node {
	if value != "" {
		n.Attrs = append(n.Attrs, Attr{Name: name, Value: value})
	}
	return n
}

// Add appends children that are not nil and returns n.
func (n *Node) Add(kids ...*Node) *Node {
	for _, k := range kids {
		if k != nil {
			n.Children = append(n.Children, k)
		}
	}
	return n
}
