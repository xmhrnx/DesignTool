package render

import (
	"slices"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// Consecutive layers often occupy the same artboard. Rejecting a whole
// block with one intersection keeps the original stacking order and
// avoids visiting every layer or allocating recordings just to pan.
const blockSize = 32

type layerBounds struct {
	node *model.Node
	rev  uint64
	box  geom.Rect
}

type pageIndex struct {
	page    *model.Page
	rev     uint64
	layers  []layerBounds
	blocks  []geom.Rect
	visible []*model.Node
}

func (idx *pageIndex) update(page *model.Page) {
	count := len(page.Children)
	if idx.page == page && idx.rev == page.Rev() && len(idx.layers) == count {
		return
	}
	idx.page, idx.rev = page, page.Rev()
	if cap(idx.layers) > max(256, count*4) {
		idx.layers = nil
		idx.visible = nil
		idx.blocks = nil
	} else if count < len(idx.layers) {
		clear(idx.layers[count:])
	}
	idx.layers = slices.Grow(idx.layers[:0], count)[:count]
	idx.blocks = idx.blocks[:0]
	for i, n := range page.Children {
		l := &idx.layers[i]
		if l.node != n || l.rev != n.Rev() {
			*l = layerBounds{node: n, rev: n.Rev(), box: paintBounds(n)}
		}
		idx.blocks = addBounds(idx.blocks, i, l.box)
	}
}

// addBounds groups adjacent boxes for page culling and vector overlap checks.
func addBounds(blocks []geom.Rect, i int, box geom.Rect) []geom.Rect {
	if i%blockSize == 0 {
		return append(blocks, box)
	}
	j := i / blockSize
	blocks[j] = blocks[j].Union(box)
	return blocks
}

// inView iterates in paint order. The same visible set is reused for
// labels and layout grids, which used to scan the entire page again.
func (idx *pageIndex) inView(view geom.Rect) func(func(*model.Node, geom.Rect) bool) {
	return func(yield func(*model.Node, geom.Rect) bool) {
		clear(idx.visible)
		idx.visible = idx.visible[:0]
		for i, b := range idx.blocks {
			if !b.Intersects(view) {
				continue
			}
			start := i * blockSize
			for _, l := range idx.layers[start:min(start+blockSize, len(idx.layers))] {
				if l.box.Intersects(view) && !l.node.Hidden {
					idx.visible = append(idx.visible, l.node)
					if !yield(l.node, l.box) {
						return
					}
				}
			}
		}
	}
}

// VisibleLayers returns the top-level layers from the last Draw, valid until the next draw.
func (s *Scene) VisibleLayers() []*model.Node { return s.index.visible }
