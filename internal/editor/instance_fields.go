package editor

import (
	"encoding/json"

	"designtool/internal/model"
)

// copyFields copies the JSON fields keys from src into dst, skipping
// the fields in skip.
func copyFields(dst, src *model.Node, keys, skip []string) {
	sm := nodeMap(src)
	dm := nodeMap(dst)
	skipSet := map[string]bool{}
	for _, s := range skip {
		skipSet[s] = true
	}
	for _, k := range keys {
		if skipSet[k] {
			continue
		}
		if v, ok := sm[k]; ok {
			dm[k] = v
		} else {
			delete(dm, k)
		}
	}
	b, err := json.Marshal(dm)
	if err != nil {
		return
	}
	var next model.Node
	if json.Unmarshal(b, &next) != nil {
		return
	}
	kids, parent := dst.Children, dst.Parent()
	*dst = next
	dst.Children = kids
	dst.SetParent(parent)
}

func nodeMap(n *model.Node) map[string]any {
	b, _ := json.Marshal(n.CloneShallow())
	m := map[string]any{}
	_ = json.Unmarshal(b, &m)
	return m
}
