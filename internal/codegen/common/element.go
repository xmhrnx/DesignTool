package common

import "designtool/internal/model"

// ElementKind says how a layer is rendered.
type ElementKind int

// Element kinds.
const (
	// KindBox is a container or a plain rectangle.
	KindBox ElementKind = iota
	// KindText is a text layer.
	KindText
	// KindShape is a vector shape drawn as a path.
	KindShape
)

// Element is one layer ready to be written: its resolved style, a unique
// class name and its children.
type Element struct {
	Node  *model.Node
	Kind  ElementKind
	Style Style
	// Class is a kebab-case name unique within the output.
	Class string
	// Path is the SVG path data of a shape, in the layer's coordinates.
	Path string
	// ComponentID is the main component of an instance.
	ComponentID string
	Children    []*Element
}

// IsInstance reports whether the element is an instance of a component.
func (e *Element) IsInstance() bool { return e.Node.Type == model.TypeInstance && e.ComponentID != "" }
