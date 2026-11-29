// Package svg imports SVG files as design layers: shapes become
// rectangles, ellipses, lines, vectors, text and image rectangles inside
// a frame sized like the SVG viewport.
//
// Layers come back without IDs; the caller assigns them on insert.
package svg

import (
	"errors"
	"strings"

	"designtool/internal/geom"
	"designtool/internal/importer/svg/xmltree"
	"designtool/internal/model"
)

// Import parses an SVG document.
func Import(data []byte) (*Result, error) {
	root, err := xmltree.Parse(data)
	if err != nil {
		return nil, err
	}
	if root.Name != "svg" {
		return nil, errors.New("svg: root element is <" + root.Name + ">, want <svg>")
	}
	c := newConverter(root)
	w, h, m := c.viewport(root, 300, 150)
	c.viewW, c.viewH = w, h
	if vb := viewBox(root); vb != nil {
		c.viewW, c.viewH = vb[2], vb[3]
	}
	frame := &model.Node{
		Type: model.TypeFrame, Name: title(root), W: w, H: h, ClipContent: true,
	}
	st := c.computeStyle(root, nil)
	if t := root.Attr("transform"); t != "" {
		c.warnf("transform on the root <svg> is ignored")
	}
	frame.Children = c.children(root, m, st)
	settle(frame.Children, 0, 0)
	if op := st.opacity("opacity"); op < 1 {
		frame.SetOpacity(op)
	}
	return &Result{Root: frame, Images: c.images, Warnings: c.warnings}, nil
}

// title returns the text of the root's <title>, "SVG" without one.
func title(root *xmltree.Element) string {
	for _, e := range root.Elements() {
		if e.Name == "title" {
			if t := strings.Join(strings.Fields(e.InnerText()), " "); t != "" {
				return t
			}
		}
	}
	return "SVG"
}

// children converts the drawable children of el.
func (c *converter) children(el *xmltree.Element, ctm geom.Affine, st props) []*model.Node {
	var out []*model.Node
	for _, k := range el.Elements() {
		if n := c.convert(k, ctm, st); n != nil {
			out = append(out, n)
		}
	}
	return out
}
