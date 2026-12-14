package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"designtool/internal/codegen"
	"designtool/internal/codegen/pdf"
	"designtool/internal/ingest"
	"designtool/internal/model"
	"designtool/internal/raster"
)

// runExport writes code or a PNG for layers of a file.
func runExport(args []string) error {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	format := fs.String("format", "html", "html, css, react, giode, svg, tokens, png or pdf")
	nodeID := fs.String("node", "", "layer ID (default: the first page's top-level layers)")
	out := fs.String("out", "", "output directory (or .png file); stdout when empty")
	scale := fs.Float64("scale", 2, "PNG pixel density")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("export needs one file")
	}
	r, err := ingest.Open(fs.Arg(0))
	if err != nil {
		return err
	}
	nodes := r.Doc.Pages[0].Children
	if *nodeID != "" {
		n := r.Doc.Node(*nodeID)
		if n == nil {
			return fmt.Errorf("layer %q not found", *nodeID)
		}
		nodes = []*model.Node{n}
	}
	switch *format {
	case "png":
		return exportPNG(r.Doc, nodes, *scale, *out)
	case "pdf":
		if *out == "" {
			return fmt.Errorf("pdf export needs -out file.pdf")
		}
		data, err := pdf.Generate(r.Doc, nodes, pdf.Options{Title: r.Doc.Name})
		if err != nil {
			return err
		}
		return os.WriteFile(*out, data, 0o644)
	}
	o, err := codegen.Export(r.Doc, nodes, codegen.Format(*format), codegen.Options{})
	if err != nil {
		return err
	}
	if *out == "" {
		_, err := fmt.Println(o.Primary)
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	for _, f := range o.Files {
		if err := os.WriteFile(filepath.Join(*out, filepath.Base(f.Name)), []byte(f.Content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func exportPNG(doc *model.Document, nodes []*model.Node, scale float64, out string) error {
	if out == "" {
		return fmt.Errorf("png export needs -out file.png")
	}
	img, err := raster.RenderNodes(doc, nodes, raster.Options{Scale: scale})
	if err != nil {
		return err
	}
	data, err := raster.EncodePNG(img)
	if err != nil {
		return err
	}
	return os.WriteFile(out, data, 0o644)
}
