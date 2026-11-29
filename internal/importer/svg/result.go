package svg

import "designtool/internal/model"

// Result is an imported SVG: a frame holding the drawing, the images its
// paints reference (keyed by the sha1 hex of their bytes, ready for
// Document.Images) and what could not be imported faithfully.
type Result struct {
	Root     *model.Node
	Images   map[string][]byte
	Warnings []string
}
