package agent

import (
	"fmt"

	"designtool/internal/editor"
)

type pathArgs struct {
	Path string `json:"path,omitempty" description:"file path; the current file when empty"`
}

func (t *tools) ioTools() {
	add(t, "save", "Saves the document (.dtool).", func(e *editor.Editor, in pathArgs) (any, error) {
		if t.h.Save == nil {
			return nil, fmt.Errorf("saving isn't available here")
		}
		return "saved", t.h.Save(in.Path)
	})
	add(t, "open", "Opens a .dtool, Figma JSON, Sketch or SVG file, replacing the document.", func(e *editor.Editor, in pathArgs) (any, error) {
		if t.h.Open == nil {
			return nil, fmt.Errorf("opening isn't available here")
		}
		return "opened", t.h.Open(in.Path)
	})
	t.exportTools()
}
