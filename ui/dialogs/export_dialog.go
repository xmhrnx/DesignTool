package dialogs

import (
	"context"
	"designtool/internal/codegen/pdf"
	"fmt"
	"github.com/xmhrnx/giode/system/files"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/segmented"

	"designtool/internal/codegen"
	"designtool/internal/model"
	"designtool/internal/raster"
	"designtool/ui/session"
	"designtool/ui/widgets"
)

// Export writes the selection (or the page) as an image or as code.
type Export struct {
	s      *session.Session
	open   bool
	dialog *giode.DialogElement
	format *segmented.Control
	scale  *segmented.Control
	run    *widgets.TextButton
	close  *widgets.IconButton
	busy   bool
}

// exportFormats are the formats offered, in tab order.
var exportFormats = []string{"png", "pdf", "svg", "html", "react", "giode", "tokens"}

// NewExport builds the dialog once.
func NewExport(s *session.Session) *Export {
	d := &Export{s: s}
	d.format = giode.Input.Segmented("PNG", "PDF", "SVG", "HTML", "React", "Giode", "Tokens")
	d.format.Styles(giode.Styles{Width: -1, FontSize: 12})
	d.scale = giode.Input.Segmented("1×", "2×", "3×", "4×")
	d.scale.SetSelected(1)
	d.scale.Styles(giode.Styles{Width: -1, FontSize: 12})
	d.run = widgets.NewTextButton("Export…", "download", true, d.export)
	d.close = widgets.NewIconButton("close", "Close", func() { d.open = false }).Size(26)
	d.dialog = giode.Dialog(&d.open, d.content, panelStyles)
	return d
}

// Show opens the dialog.
func (d *Export) Show() { d.open = true }

// nodes are what gets exported: the selection, else the page.
func (d *Export) nodes() []*model.Node {
	if sel := d.s.Editor.TopLevelSelection(); len(sel) > 0 {
		return sel
	}
	var out []*model.Node
	for _, n := range d.s.Editor.Page().Children {
		if !n.Hidden {
			out = append(out, n)
		}
	}
	return out
}

func (d *Export) content() giode.Element {
	what := "the whole page"
	if n := len(d.s.Editor.Selection()); n > 0 {
		what = fmt.Sprintf("%d selected layer(s)", n)
	}
	kids := []giode.Element{
		header("Export", d.close),
		note("Exports " + what + ". Images go to a file; code is written into a folder you pick."),
		d.format,
	}
	if exportFormats[d.format.Selected()] == "png" {
		kids = append(kids, widgets.Labeled("Scale", d.scale))
	}
	label := "Export…"
	if d.busy {
		label = "Exporting…"
	}
	d.run.SetLabel(label)
	kids = append(kids, giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd}, d.run))
	return giode.Stack(giode.Styles{Width: 420, Gap: 14}, kids...)
}

// export renders or generates, then asks where to put the result.
func (d *Export) export() {
	if d.busy {
		return
	}
	nodes := d.nodes()
	if len(nodes) == 0 {
		d.s.Notify("Nothing to export")
		return
	}
	f := exportFormats[d.format.Selected()]
	doc := d.s.Editor.Doc
	name := nodes[0].Name
	if f == "png" {
		img, err := raster.RenderNodes(doc, nodes, raster.Options{Scale: float64(d.scale.Selected() + 1)})
		if err != nil {
			d.s.Error(err)
			return
		}
		data, err := raster.EncodePNG(img)
		if err != nil {
			d.s.Error(err)
			return
		}
		d.saveOne(name+".png", data)
		return
	}
	if f == "pdf" {
		data, err := pdf.Generate(doc, nodes, pdf.Options{Title: doc.Name})
		if err != nil {
			d.s.Error(err)
			return
		}
		d.saveOne(name+".pdf", data)
		return
	}
	out, err := codegen.Export(doc, nodes, codegen.Format(f), codegen.Options{})
	if err != nil {
		d.s.Error(err)
		return
	}
	if len(out.Files) == 1 {
		d.saveOne(out.Files[0].Name, []byte(out.Files[0].Content))
		return
	}
	d.saveMany(out)
}

// saveOne asks for a file and writes data, off the UI goroutine.
func (d *Export) saveOne(name string, data []byte) {
	d.busy = true
	app := d.s.App
	go func() {
		w, err := files.Save(context.Background(), app, name)
		if err == nil {
			_, err = w.Write(data)
			if cerr := w.Close(); err == nil {
				err = cerr
			}
		}
		app.Post(func() { d.finish(err, "Exported "+name) })
	}()
}

// saveMany asks for a folder and writes every file into it.
func (d *Export) saveMany(out codegen.Output) {
	d.busy = true
	app := d.s.App
	go func() {
		dir, err := files.PickFolder(context.Background(), app, files.FolderOptions{})
		if err == nil {
			for _, f := range out.Files {
				if err = os.WriteFile(filepath.Join(dir, filepath.Base(f.Name)), []byte(f.Content), 0o644); err != nil {
					break
				}
			}
		}
		app.Post(func() { d.finish(err, fmt.Sprintf("Exported %d files", len(out.Files))) })
	}()
}

func (d *Export) finish(err error, msg string) {
	d.busy = false
	if err != nil {
		if err != giode.ErrCanceled {
			d.s.Error(err)
		}
		return
	}
	d.open = false
	d.s.Notify(msg)
}

// Layout draws the dialog while open.
func (d *Export) Layout(gtx giode.Context) giode.Dimensions { return d.dialog.Layout(gtx) }
