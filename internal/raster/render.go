package raster

import (
	"errors"
	"fmt"
	"image"
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/raster/canvas"
	"designtool/internal/raster/paint"
)

// RenderNodes draws nodes (and their subtrees) in order into an image
// covering the union of their world bounds plus opts.Padding. Ancestors'
// transforms are honored; ancestors' opacity and clipping are not.
func RenderNodes(doc *model.Document, nodes []*model.Node, opts Options) (*image.NRGBA, error) {
	var area geom.Rect
	var visible []*model.Node
	for _, n := range nodes {
		if n == nil || n.Hidden {
			continue
		}
		visible = append(visible, n)
		area = area.Union(n.WorldBounds())
	}
	if len(visible) == 0 {
		return nil, errors.New("raster: no visible nodes to render")
	}
	s := opts.scale()
	pad := math.Max(0, opts.Padding)
	area = area.Inset(pad)
	w, h := int(math.Ceil(area.W*s-1e-9)), int(math.Ceil(area.H*s-1e-9))
	w, h = max(w, 1), max(h, 1)
	if w > maxDimension || h > maxDimension {
		return nil, fmt.Errorf("raster: image %dx%d exceeds the %d pixel limit", w, h, maxDimension)
	}
	dst := canvas.New(image.Rect(0, 0, w, h))
	if opts.Background != nil {
		dst.Fill(paint.Premul(*opts.Background, 1))
	}
	device := geom.Scale(s, s).Mul(geom.Translate(-area.X, -area.Y))
	r := newRenderer(doc, s)
	for _, n := range visible {
		m := device
		if p := n.Parent(); p != nil {
			m = m.Mul(p.WorldTransform())
		}
		if err := r.drawNode(n, m.Mul(n.LocalTransform()), dst, nil); err != nil {
			return nil, err
		}
	}
	return dst.NRGBA(), nil
}

// RenderPage draws every top-level node of page over the page background
// (or opts.Background when set).
func RenderPage(doc *model.Document, page *model.Page, opts Options) (*image.NRGBA, error) {
	if page == nil {
		return nil, errors.New("raster: nil page")
	}
	if opts.Background == nil {
		bg := page.Background
		opts.Background = &bg
	}
	return RenderNodes(doc, page.Children, opts)
}
