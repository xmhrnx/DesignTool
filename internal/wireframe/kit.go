// Package wireframe is the low-fidelity kit: grayscale blocks, page
// templates and device frame presets, all described in spec form so the
// UI and AI agents insert them the same way.
package wireframe

import (
	"sort"

	"designtool/internal/spec"
)

// Block is one insertable wireframe piece.
type Block struct {
	Key      string
	Name     string
	Category string
	Build    func() spec.Node
}

// Grayscale wireframe colors.
const (
	ink     = "#1f1f1f"
	muted   = "#8a8a8a"
	line    = "#cfcfcf"
	fill    = "#e6e6e6"
	surface = "#ffffff"
	canvas  = "#f4f4f4"
)

var blocks = map[string]Block{}

func register(b Block) { blocks[b.Key] = b }

// Blocks lists every block, by category then name.
func Blocks() []Block {
	out := make([]Block, 0, len(blocks))
	for _, b := range blocks {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Category != out[j].Category {
			return out[i].Category < out[j].Category
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Lookup finds a block by key.
func Lookup(key string) (Block, bool) {
	b, ok := blocks[key]
	return b, ok
}

// text is a wireframe label.
func text(s string, size float64, weight any, color string) spec.Node {
	return spec.Node{Type: "text", Text: s, FontSize: size, FontWeight: weight, Color: color}
}

// placeholder is a gray box with a diagonal-free label, used for images.
func placeholder(name string, w, h any) spec.Node {
	return spec.Node{Type: "frame", Name: name, Width: w, Height: h, Fill: fill, Radius: 6,
		Layout: "column", Align: "center", Justify: "center",
		Children: []spec.Node{text("Image", 12, nil, muted)}}
}
