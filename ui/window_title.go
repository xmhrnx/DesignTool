package ui

import "strings"

// syncTitle names the window after the document, as the native title
// bar shows it: "Name — Design Tool", with a dot while unsaved.
func (r *root) syncTitle() {
	name := strings.TrimSpace(r.s.Editor.Doc.Name)
	if name == "" {
		name = "Untitled"
	}
	if r.s.Editor.Dirty {
		name += " •"
	}
	title := name + " — Design Tool"
	if title != r.title {
		r.title = title
		r.s.App.SetTitle(title)
	}
}
