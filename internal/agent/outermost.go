package agent

import "designtool/internal/editor"

// outermost keeps the layers none of whose ancestors are in ids, so an
// agent's edit is marked once around what it built.
func outermost(e *editor.Editor, ids []string) []string {
	in := map[string]bool{}
	for _, id := range ids {
		in[id] = true
	}
	var out []string
	for _, id := range ids {
		n := e.Node(id)
		if n == nil {
			continue
		}
		inside := false
		for p := n.Parent(); p != nil && !inside; p = p.Parent() {
			inside = in[p.ID]
		}
		if !inside {
			out = append(out, id)
		}
	}
	return out
}
