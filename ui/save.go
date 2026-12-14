package ui

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/xmhrnx/giode/v2/system/files"

	"designtool/internal/fileio"
)

// Save writes the document, asking for a place the first time or
// when as is set.
func (r *root) Save(as bool) {
	e := r.s.Editor
	if r.saving {
		r.s.Notify("Still saving…")
		return
	}
	doc, rev := e.Doc, e.Doc.Rev()
	if e.Path != "" && !as {
		// Encoded from a copy in the background, so the window keeps
		// drawing; changes made meanwhile keep the file marked unsaved.
		r.saving = true
		snap, path, app := doc.Snapshot(), e.Path, r.s.App
		go func() {
			err := fileio.Save(snap, path)
			app.Post(func() {
				r.saving = false
				if err != nil {
					r.s.Error(err)
					return
				}
				if e.Doc == doc && e.Doc.Rev() == rev && e.Path == path {
					e.Dirty = false
					clearAutosave()
				}
				r.remember(path)
				r.s.Notify("Saved " + filepath.Base(path))
			})
		}()
		return
	}
	data, err := fileio.Encode(e.Doc)
	if err != nil {
		r.s.Error(err)
		return
	}
	r.saving = true
	app := r.s.App
	name := strings.TrimSpace(e.Doc.Name)
	if name == "" {
		name = "Untitled"
	}
	go func() {
		w, err := files.Save(context.Background(), app, name+fileio.Extension)
		if err == nil {
			_, err = w.Write(data)
			if cerr := w.Close(); err == nil {
				err = cerr
			}
		}
		app.Post(func() {
			r.saving = false
			if err != nil {
				r.reportPick(err)
				return
			}
			if doc != e.Doc {
				return
			}
			if f, ok := w.(*os.File); ok {
				e.Path = f.Name()
				r.remember(e.Path)
			}
			if doc.Rev() == rev {
				e.Dirty = false
				clearAutosave()
			}
			r.s.Notify("Saved")
		})
	}()
}
