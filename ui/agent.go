package ui

import (
	"fmt"

	"designtool/internal/agent"
	"designtool/internal/fileio"
)

// installTools registers the design tools with the app's MCP server.
func (r *root) installTools() {
	e := r.s.Editor
	h := &agent.Host{Editor: e, Run: r.s.App.RunOnUI, View: r.s.Canvas, Feed: r.s.Rec.Feed, Team: r.s.Team,
		Save: func(path string) error {
			if path == "" {
				path = e.Path
			}
			if path == "" {
				return fmt.Errorf("give a path: the document has never been saved")
			}
			if err := fileio.Save(e.Doc, path); err != nil {
				return err
			}
			e.Path, e.Dirty = path, false
			return nil
		},
		Open: func(path string) error {
			r.openPath(path)
			return nil
		},
	}
	for _, t := range agent.Tools(h) {
		r.s.App.MCPTool(t)
	}
}
