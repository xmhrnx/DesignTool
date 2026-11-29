package ui

import "strings"

// CopyToSystem puts copied layers on the system clipboard as JSON, so
// they paste into another window or into an agent's prompt.
func (r *root) CopyToSystem(data []byte) {
	if len(data) > 0 {
		r.s.App.SetClipboard(string(data))
	}
}

// PasteFromSystem pastes layers from the clipboard: this app's JSON,
// SVG markup, or the internal clipboard.
func (r *root) PasteFromSystem() {
	r.s.App.ReadClipboard(func(text string) {
		r.s.App.Post(func() {
			t := strings.TrimSpace(text)
			if strings.HasPrefix(t, "<svg") || strings.HasPrefix(t, "<?xml") {
				r.importData("clipboard.svg", []byte(t))
				return
			}
			if _, err := r.s.Editor.Paste([]byte(t)); err != nil {
				if _, err := r.s.Editor.Paste(nil); err != nil {
					r.s.Error(err)
				}
			}
		})
	})
}
