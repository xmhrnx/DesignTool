package ui

import (
	"os"
	"time"

	"github.com/xmhrnx/giode/v2"

	"designtool/internal/fileio"
	"designtool/internal/ingest"
	"designtool/internal/prefs"
)

// autosaveEvery is how often unsaved work is copied aside.
const autosaveEvery = 45 * time.Second

// startAutosave copies the document to the config directory while it
// has unsaved changes, so a crash loses little.
func (r *root) startAutosave() {
	path, err := prefs.AutosavePath()
	if err != nil {
		return
	}
	app := r.s.App
	go func() {
		t := time.NewTicker(autosaveEvery)
		defer t.Stop()
		for range t.C {
			app.Post(func() {
				if !r.s.Editor.Dirty || r.saving {
					return
				}
				// Written from a copy in the background: a large file takes
				// seconds to encode, which the window shouldn't wait for.
				r.saving = true
				snap := r.s.Editor.Doc.Snapshot()
				go func() {
					err := fileio.Save(snap, path)
					app.Post(func() {
						r.saving = false
						r.s.Error(err)
					})
				}()
			})
		}
	}()
}

// offerRestore offers the autosaved copy when the app starts empty.
func (r *root) offerRestore() {
	path, err := prefs.AutosavePath()
	if err != nil {
		return
	}
	info, err := os.Stat(path)
	if err != nil || time.Since(info.ModTime()) > 7*24*time.Hour {
		return
	}
	r.s.Toaster.ShowAction(giode.ToastInfo, "Unsaved work from "+info.ModTime().Format("Jan 2 15:04")+" was recovered.", "Restore", func() {
		res, err := ingest.Open(path)
		if err != nil {
			r.s.Error(err)
			return
		}
		r.s.Editor.Replace(res.Doc, "")
		r.s.Editor.Dirty = true
		r.s.Canvas.ZoomToFit()
	})
}

// clearAutosave drops the copy once the work is saved properly.
func clearAutosave() {
	if path, err := prefs.AutosavePath(); err == nil {
		_ = os.Remove(path)
	}
}
