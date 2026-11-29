package present

import (
	"designtool/internal/model"
	"designtool/ui/session"
)

// startFrame picks where a prototype starts.
func startFrame(s *session.Session) string {
	e := s.Editor
	page := e.Page()
	for _, f := range page.FlowStarts {
		if e.Node(f.NodeID) != nil {
			return f.NodeID
		}
	}
	for _, n := range e.SelectedNodes() {
		for top := n; top != nil; top = top.Parent() {
			if top.Parent() == nil && top.Type.IsFrameLike() {
				return top.ID
			}
		}
	}
	for _, n := range page.Children {
		if n.Type.IsFrameLike() && !n.Hidden {
			return n.ID
		}
	}
	return ""
}

// flows lists the page's frames to choose from: flow starts first.
func flows(s *session.Session) []*model.Node {
	e := s.Editor
	page := e.Page()
	var out []*model.Node
	seen := map[string]bool{}
	for _, f := range page.FlowStarts {
		if n := e.Node(f.NodeID); n != nil && !seen[n.ID] {
			seen[n.ID] = true
			out = append(out, n)
		}
	}
	for _, n := range page.Children {
		if n.Type.IsFrameLike() && !n.Hidden && !seen[n.ID] {
			out = append(out, n)
		}
	}
	return out
}
