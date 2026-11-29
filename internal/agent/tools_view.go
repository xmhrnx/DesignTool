package agent

import (
	"fmt"

	"designtool/internal/editor"
)

type zoomArgs struct {
	IDs  []string `json:"ids,omitempty" description:"layers to frame; all when empty"`
	Zoom float64  `json:"zoom,omitempty" description:"exact zoom (1 = 100%) instead of framing"`
}

func (t *tools) viewTools() {
	add(t, "zoom", "Frames layers (or everything) in the app's canvas, or sets an exact zoom. Use with the screenshot tool to look at the design.",
		func(_ *editor.Editor, in zoomArgs) (any, error) {
			if t.h.View == nil {
				return nil, fmt.Errorf("no canvas in headless mode; use render_png")
			}
			switch {
			case in.Zoom > 0:
				t.h.View.SetZoom(in.Zoom)
			case len(in.IDs) > 0:
				t.h.View.ZoomToNodes(in.IDs)
			default:
				t.h.View.ZoomToFit()
			}
			return "ok", nil
		})
}
