package tools

import (
	"designtool/internal/geom"
	"designtool/internal/hittest"
	"designtool/internal/model"
)

// containerAt returns the innermost frame-like layer under p that new
// layers can go into, or nil for the page. Layers in exclude (being
// dragged) and their contents don't count.
func containerAt(page *model.Page, p geom.Vec, exclude map[*model.Node]bool) *model.Node {
	path := hittest.Path(page, p, 0)
	if len(path) == 0 {
		path = framesAt(page.Children, p)
	}
	for i := len(path) - 1; i >= 0; i-- {
		n := path[i]
		if excluded(n, exclude) {
			continue
		}
		if n.Type.IsFrameLike() && n.Type != model.TypeInstance && n.WorldBounds().Contains(p) {
			if insideInstance(n) {
				continue
			}
			return n
		}
	}
	return nil
}

// framesAt finds frames whose box contains p even where they have no
// fill (hit testing skips empty areas of groups only).
func framesAt(list []*model.Node, p geom.Vec) []*model.Node {
	for i := len(list) - 1; i >= 0; i-- {
		n := list[i]
		if n.Hidden || !n.Type.IsFrameLike() || !n.WorldBounds().Contains(p) {
			continue
		}
		return append([]*model.Node{n}, framesAt(n.Children, p)...)
	}
	return nil
}

func excluded(n *model.Node, ex map[*model.Node]bool) bool {
	for p := n; p != nil; p = p.Parent() {
		if ex[p] {
			return true
		}
	}
	return false
}

func insideInstance(n *model.Node) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		if p.Type == model.TypeInstance {
			return true
		}
	}
	return false
}
