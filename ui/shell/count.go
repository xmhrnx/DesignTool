package shell

import "designtool/internal/model"

// countLayers counts layers in a subtree list.
func countLayers(list []*model.Node) int {
	n := 0
	model.WalkAll(list, func(*model.Node) bool { n++; return true })
	return n
}
