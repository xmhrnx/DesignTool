package agent

import (
	"designtool/internal/codegen/pdf"
	"encoding/base64"
	"fmt"
	"os"

	"github.com/xmhrnx/giode/v2/services/mcp"

	"designtool/internal/codegen"
	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/ingest"
	"designtool/internal/model"
	"designtool/internal/raster"
)

type exportArgs struct {
	IDs    []string `json:"ids,omitempty" description:"layers to export; the selection, else the page's top level"`
	Format string   `json:"format" enum:"html,css,react,giode,svg,tokens"`
	Out    string   `json:"out,omitempty" description:"directory to write the files to; returned inline when empty"`
}

type renderArgs struct {
	IDs   []string `json:"ids,omitempty" description:"layers to render; the whole current page when empty"`
	Scale float64  `json:"scale,omitempty" description:"pixel density, 1 by default (max 4)"`
	Out   string   `json:"out,omitempty" description:"PNG file to write; the image is returned when empty"`
}

type pdfArgs struct {
	IDs []string `json:"ids,omitempty" description:"layers to export; the page's top-level layers when empty"`
	Out string   `json:"out" description:"PDF file to write"`
}

type importArgs struct {
	Path    string  `json:"path,omitempty" description:"file to import (SVG, PNG, JPEG, Figma JSON, .sketch, .dtool)"`
	Content string  `json:"content,omitempty" description:"inline SVG markup or Figma/node JSON instead of a path"`
	Name    string  `json:"name,omitempty" description:"file name hint for inline content, e.g. logo.svg"`
	X       float64 `json:"x,omitempty"`
	Y       float64 `json:"y,omitempty"`
}

func (t *tools) exportTools() {
	add(t, "export_code", "Generates code for layers: html (HTML+CSS), css, react (TSX), giode (Go), svg, or tokens (design tokens JSON).",
		func(e *editor.Editor, in exportArgs) (any, error) {
			nodes, err := exportNodes(e, in.IDs)
			if err != nil {
				return nil, err
			}
			out, err := codegen.Export(e.Doc, nodes, codegen.Format(in.Format), codegen.Options{})
			if err != nil {
				return nil, err
			}
			if in.Out == "" {
				return out, nil
			}
			return writeFiles(in.Out, out)
		})
	add(t, "render_png", "Renders layers (or the page) to a PNG image with the headless renderer, to look at the design.",
		func(e *editor.Editor, in renderArgs) (any, error) {
			scale := in.Scale
			if scale <= 0 {
				scale = 1
			}
			scale = min(scale, 4)
			nodes, err := exportNodes(e, in.IDs)
			if err != nil {
				return nil, err
			}
			bg := e.Page().Background
			img, err := raster.RenderNodes(e.Doc, nodes, raster.Options{Scale: scale, Background: &bg, Padding: 16})
			if err != nil {
				return nil, err
			}
			png, err := raster.EncodePNG(img)
			if err != nil {
				return nil, err
			}
			if in.Out != "" {
				return fmt.Sprintf("wrote %s (%dx%d)", in.Out, img.Bounds().Dx(), img.Bounds().Dy()), os.WriteFile(in.Out, png, 0o644)
			}
			return mcp.Image(png, "image/png"), nil
		})
	add(t, "export_pdf", "Writes layers (or the page) to a vector PDF file, one page per layer.",
		func(e *editor.Editor, in pdfArgs) (any, error) {
			nodes, err := exportNodes(e, in.IDs)
			if err != nil {
				return nil, err
			}
			data, err := pdf.Generate(e.Doc, nodes, pdf.Options{Title: e.Doc.Name})
			if err != nil {
				return nil, err
			}
			return fmt.Sprintf("wrote %s (%d pages, %d bytes)", in.Out, len(nodes), len(data)), os.WriteFile(in.Out, data, 0o644)
		})
	add(t, "import", "Imports an SVG, PNG/JPEG, Figma JSON (REST files endpoint), Sketch or .dtool file, or inline SVG/JSON, into the current page.",
		func(e *editor.Editor, in importArgs) (any, error) {
			data, name := []byte(in.Content), in.Name
			if in.Path != "" {
				var err error
				if data, err = os.ReadFile(in.Path); err != nil {
					return nil, err
				}
				name = in.Path
			} else if len(data) > 0 && name == "" {
				name = "inline.svg"
				if data[0] == '{' || data[0] == '[' {
					name = "inline.json"
				}
			}
			if b, err := base64.StdEncoding.DecodeString(in.Content); err == nil && in.Path == "" && len(b) > 8 && (b[0] == 0x89 || b[0] == 0xff) {
				data = b
			}
			ids, warnings, err := ingest.Import(e, name, data, geom.Vec{X: in.X, Y: in.Y})
			if err != nil {
				return nil, err
			}
			return map[string]any{"ids": ids, "warnings": warnings}, nil
		})
}

// exportNodes resolves IDs, falling back to the selection and then the
// page's top level.
func exportNodes(e *editor.Editor, ids []string) ([]*model.Node, error) {
	if len(ids) == 0 {
		if sel := e.TopLevelSelection(); len(sel) > 0 {
			return sel, nil
		}
		var out []*model.Node
		for _, n := range e.Page().Children {
			if !n.Hidden {
				out = append(out, n)
			}
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("the page is empty")
		}
		return out, nil
	}
	var out []*model.Node
	for _, id := range ids {
		n := e.Node(id)
		if n == nil {
			return nil, errNotFound("layer", id)
		}
		out = append(out, n)
	}
	return out, nil
}
