package ui

import (
	"context"
	"github.com/xmhrnx/giode/system/files"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/xmhrnx/giode"

	"designtool/internal/fileio"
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
		data, err := io.ReadAll(f)
		f.Close()
		app.Post(func() {
			if err != nil {
				r.s.Error(err)
				return
			}
			r.openData(f.Path, f.Name, data)
		})
	}()
}

// openPath opens a file given on the command line or dropped.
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

// openData opens picked file content; path may be empty.
func (r *root) openData(path, name string, data []byte) {
	if path != "" {
		r.openPath(path)
		return
	}
	tmp := filepath.Join(os.TempDir(), filepath.Base(name))
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		r.s.Error(err)
		return
	}
	r.openPath(tmp)
}

func (r *root) load(res *ingest.Result, path string) {
	saveAt := ""
	if res.Native {
		saveAt = path
	}
	r.s.Editor.Replace(res.Doc, saveAt)
	if res.Native {
		r.remember(path)
	}
	r.s.Canvas.ZoomToFit()
	if len(res.Warnings) > 0 {
		r.s.Notify(res.Warnings[0])
	}
}

// Save writes the document, asking for a place the first time or
// when as is set.
func (r *root) Save(as bool) {
	e := r.s.Editor
	if e.Path != "" && !as {
		if r.saving {
			r.s.Notify("Still saving…")
			return
		}
		// Encoded from a copy in the background, so the window keeps
		// drawing; changes made meanwhile keep the file marked unsaved.
		r.saving = true
		snap, path, rev, app := e.Doc.Snapshot(), e.Path, e.Doc.Rev(), r.s.App
		go func() {
			err := fileio.Save(snap, path)
			app.Post(func() {
				r.saving = false
				if err != nil {
					r.s.Error(err)
					return
				}
				if e.Doc.Rev() == rev && e.Path == path {
					e.Dirty = false
				}
				clearAutosave()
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
			if err != nil {
				r.reportPick(err)
				return
			}
			if f, ok := w.(*os.File); ok {
				e.Path = f.Name()
				r.remember(e.Path)
			}
			e.Dirty = false
			clearAutosave()
			r.s.Notify("Saved")
		})
	}()
}

// Import asks for files and adds them to the page.
func (r *root) Import() {
	app := r.s.App
	go func() {
		picked, err := files.Pick(context.Background(), app, files.PickOptions{Multiple: true,
			Types: []string{".svg", ".png", ".jpg", ".jpeg", ".json", ".dtool", ".sketch"}})
		if err != nil {
			app.Post(func() { r.reportPick(err) })
			return
		}
		type item struct {
			name string
			data []byte
		}
		var items []item
		for _, f := range picked {
			data, rerr := io.ReadAll(f)
			f.Close()
			if rerr == nil {
				items = append(items, item{f.Name, data})
			}
		}
		app.Post(func() {
			for _, it := range items {
				r.importData(it.name, it.data)
			}
		})
	}()
}

// importData adds one file's content in the middle of the view.
func (r *root) importData(name string, data []byte) {
	at := r.s.Canvas.DocCenter()
	ids, warnings, err := ingest.Import(r.s.Editor, name, data, at.Round())
	if err != nil {
		r.s.Error(err)
		return
	}
	if len(warnings) > 0 {
		r.s.Notify(warnings[0])
	}
	r.s.Canvas.ZoomToNodes(ids)
}

// dropFiles imports files dropped on the window; a design file opens.
func (r *root) dropFiles(paths []string) {
	for _, p := range paths {
		if strings.HasSuffix(strings.ToLower(p), fileio.Extension) && len(paths) == 1 {
			r.openPath(p)
			return
		}
		data, err := os.ReadFile(p)
		if err != nil {
			r.s.Error(err)
			continue
		}
		r.importData(p, data)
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
