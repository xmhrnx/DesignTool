package ui

import (
	"context"
	"io"
	"path/filepath"
	"runtime/debug"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"

	"designtool/internal/ingest"
	"designtool/internal/model"
	"designtool/internal/prefs"
)

// NewDocument starts an empty document.
func (r *root) NewDocument() {
	r.s.Editor.Replace(model.NewDocument("Untitled"), "")
	r.s.Canvas.ZoomToFit()
}

// Open asks for a file and opens it.
func (r *root) Open() {
	app := r.s.App
	go func() {
		picked, err := files.Pick(context.Background(), app, files.PickOptions{Types: []string{".dtool", ".json", ".svg", ".sketch"}})
		if err != nil || len(picked) == 0 {
			app.Post(func() { r.reportPick(err) })
			return
		}
		f := picked[0]
		if f.Path != "" {
			f.Close()
			app.Post(func() { r.openPath(f.Path) })
			return
		}
		data, err := io.ReadAll(f)
		f.Close()
		var res *ingest.Result
		if err == nil {
			res, err = ingest.OpenData(f.Name, data)
		}
		app.Post(func() {
			if err != nil {
				r.s.Error(err)
				return
			}
			r.load(res, "")
		})
	}()
}

// openPath reads a file off the UI goroutine, so the window keeps
// drawing while a large one loads, then shows it.
func (r *root) openPath(path string) {
	r.s.Notify("Opening " + filepath.Base(path) + "…")
	app := r.s.App
	go func() {
		res, err := ingest.Open(path)
		app.Post(func() {
			if err != nil {
				r.s.Error(err)
				return
			}
			r.load(res, path)
			// The file's text and the decoder's buffers are garbage now;
			// hand the memory back rather than keep it for later.
			go debug.FreeOSMemory()
		})
	}()
}

func (r *root) load(res *ingest.Result, path string) {
	saveAt := ""
	if res.Native {
		saveAt = path
	}
	r.s.Editor.Replace(res.Doc, saveAt)
	if res.Native && path != "" {
		r.remember(path)
	}
	r.s.Canvas.ZoomToFit()
	if len(res.Warnings) > 0 {
		r.s.Notify(res.Warnings[0])
	}
}

func (r *root) reportPick(err error) {
	if err != nil && err != giode.ErrCanceled {
		r.s.Error(err)
	}
}

// remember adds a file to the recent files.
func (r *root) remember(path string) {
	if err := prefs.AddRecent(path); err != nil {
		r.s.Error(err)
	}
}

// OpenRecent opens one of the recent files.
func (r *root) OpenRecent(path string) { r.openPath(path) }
