package inspector

import (
	"sort"

	"designtool/internal/model"
)

// maxSwatches is how many document colors the picker offers.
const maxSwatches = 14

// docColors returns the document's color variables, then its most used
// solid colors, as picker swatches.
func (c ctx) docColors() []string {
	d := c.ed().Doc
	var out []string
	seen := map[string]bool{}
	addColor := func(hex string) {
		if !seen[hex] && len(out) < maxSwatches {
			seen[hex] = true
			out = append(out, hex)
		}
	}
	for _, v := range d.Variables {
		if v.Type != model.VarColor {
			continue
		}
		if val, _, err := d.ResolveVariable(v.ID, nil); err == nil {
			addColor(val.Color.Opaque().Hex())
		}
	}
	counts := map[string]int{}
	for _, p := range d.Pages {
		model.WalkAll(p.Children, func(n *model.Node) bool {
			for _, list := range [][]model.Paint{n.Fills, n.Strokes} {
				for _, pt := range list {
					if pt.Type == model.PaintSolid && pt.Color.A > 0 {
						counts[pt.Color.Opaque().Hex()]++
					}
				}
			}
			return true
		})
	}
	used := make([]string, 0, len(counts))
	for hex := range counts {
		used = append(used, hex)
	}
	sort.Slice(used, func(i, j int) bool {
		if counts[used[i]] != counts[used[j]] {
			return counts[used[i]] > counts[used[j]]
		}
		return used[i] < used[j]
	})
	for _, hex := range used {
		addColor(hex)
	}
	for _, hex := range []string{"#000000", "#ffffff", "#5546ff", "#e5484d", "#30a46c", "#ffb224"} {
		addColor(hex)
	}
	return out
}
