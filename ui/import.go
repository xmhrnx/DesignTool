package ui

import (
	"context"
	"io"
	"os"
	"strings"

	"github.com/xmhrnx/giode/v2/system/files"

	"designtool/internal/fileio"
	"designtool/internal/ingest"
)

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
			if rerr != nil {
				app.Post(func() { r.s.Error(rerr) })
				continue
			}
			items = append(items, item{f.Name, data})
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
