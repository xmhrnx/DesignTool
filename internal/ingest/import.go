package ingest

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/jpeg" // image imports
	_ "image/png"  // image imports
	"path/filepath"
	"strings"

	"designtool/internal/editor"
	"designtool/internal/fileio"
	"designtool/internal/geom"
	"designtool/internal/importer"
	"designtool/internal/importer/figma"
	"designtool/internal/importer/sketch"
	"designtool/internal/importer/svg"
	"designtool/internal/model"
)

// Import adds a file's content to the current page with its top left at
// at (page coordinates) and returns the new layer IDs and warnings.
// SVGs become a frame, images an image-filled rectangle, Figma files
// and design files their pages' layers (laid out side by side).
func Import(e *editor.Editor, name string, data []byte, at geom.Vec) ([]string, []string, error) {
	switch importer.Detect(name, data) {
	case importer.KindSVG:
		r, err := svg.Import(data)
		if err != nil {
			return nil, nil, err
		}
		ids, err := insertNodes(e, []*model.Node{r.Root}, r.Images, at)
		return ids, r.Warnings, err
	case importer.KindPNG, importer.KindJPEG:
		n, images, err := imageNode(name, data)
		if err != nil {
			return nil, nil, err
		}
		ids, err := insertNodes(e, []*model.Node{n}, images, at)
		return ids, nil, err
	case importer.KindFigma:
		r, err := figma.Import(data)
		if err != nil {
			return nil, nil, err
		}
		ids, err := insertDoc(e, r.Doc, at)
		return ids, r.Warnings, err
	case importer.KindSketch:
		r, err := sketch.Import(data)
		if err != nil {
			return nil, nil, err
		}
		ids, err := insertDoc(e, r.Doc, at)
		return ids, r.Warnings, err
	case importer.KindDtool:
		d, err := fileio.Decode(data)
		if err != nil {
			return nil, nil, err
		}
		ids, err := insertDoc(e, d, at)
		return ids, nil, err
	}
	if nodes, err := editor.ParseNodesJSON(data); err == nil {
		ids, err := insertNodes(e, nodes, nil, at)
		return ids, nil, err
	}
	return nil, nil, fmt.Errorf("%s: unsupported file", filepath.Base(name))
}

// insertNodes inserts detached trees, shifting them as a block to at.
func insertNodes(e *editor.Editor, nodes []*model.Node, images map[string][]byte, at geom.Vec) ([]string, error) {
	e.Begin("Import")
	defer e.Commit()
	if len(images) > 0 {
		e.AddImages(images)
	}
	var box geom.Rect
	for _, n := range nodes {
		box = box.Union(n.Bounds())
	}
	var ids []string
	for _, n := range nodes {
		n.X += at.X - box.X
		n.Y += at.Y - box.Y
		if _, err := e.Insert(nil, -1, n); err != nil {
			return ids, err
		}
		ids = append(ids, n.ID)
	}
	e.Select(ids...)
	return ids, nil
}

// insertDoc copies the top-level layers of every page of d, keeping
// component links inside the copy.
func insertDoc(e *editor.Editor, d *model.Document, at geom.Vec) ([]string, error) {
	var nodes []*model.Node
	x := 0.0
	for _, p := range d.Pages {
		var box geom.Rect
		for _, n := range p.Children {
			box = box.Union(n.Bounds())
		}
		for _, n := range p.Children {
			c := n.Clone()
			c.X += x - box.X
			c.Y -= box.Y
			nodes = append(nodes, c)
		}
		x += box.W + 200
	}
	remap(nodes)
	return insertNodes(e, nodes, d.Images, at)
}

// remap gives the copied layers IDs unlikely to clash with the
// document's, rewriting component references to match, so instances
// keep pointing at their components after the insert.
func remap(nodes []*model.Node) {
	ids := map[string]string{}
	i := 0
	model.WalkAll(nodes, func(n *model.Node) bool {
		i++
		ids[n.ID] = fmt.Sprintf("imp%d:%s", i, sanitize(n.ID))
		return true
	})
	model.WalkAll(nodes, func(n *model.Node) bool {
		if v, ok := ids[n.ComponentID]; ok {
			n.ComponentID = v
		}
		if v, ok := ids[n.SourceID]; ok {
			n.SourceID = v
		}
		n.ID = ids[n.ID]
		return true
	})
}

func sanitize(s string) string { return strings.NewReplacer(":", "-", "/", "-").Replace(s) }

// imageNode makes a rectangle filled with the image at its pixel size.
func imageNode(name string, data []byte) (*model.Node, map[string][]byte, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, nil, fmt.Errorf("read image: %w", err)
	}
	sum := sha1.Sum(data)
	hash := hex.EncodeToString(sum[:])
	n := editor.NewNode(model.TypeRectangle)
	n.Name = strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	n.W, n.H = float64(cfg.Width), float64(cfg.Height)
	n.Fills = []model.Paint{{Type: model.PaintImage, ImageRef: hash, ScaleMode: model.ScaleFill}}
	return n, map[string][]byte{hash: data}, nil
}
