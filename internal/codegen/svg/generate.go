package svg

import (
	"errors"
	"math"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/codegen/common/naming"
	"designtool/internal/codegen/common/svgdom"
	"designtool/internal/geom"
	"designtool/internal/model"
)

// indent is one level of SVG indentation.
const indent = "  "

// renderer holds the state of one export.
type renderer struct {
	res *common.Resolver
	ids *naming.Namer
}

// Generate renders nodes, placed as on the page, in an SVG whose viewBox
// is the union of their bounds.
func Generate(doc *model.Document, nodes []*model.Node, opts Options) (string, error) {
	if doc == nil {
		return "", errors.New("svg: no document")
	}
	if len(nodes) == 0 {
		return "", errors.New("svg: nothing to export")
	}
	box := unionBounds(nodes)
	box = geom.R(box.X-opts.Padding, box.Y-opts.Padding, box.W+2*opts.Padding, box.H+2*opts.Padding)
	scale := opts.Scale
	if scale <= 0 {
		scale = 1
	}
	root := svgdom.El("svg", "xmlns", "http://www.w3.org/2000/svg",
		"width", format.Num(box.W*scale), "height", format.Num(box.H*scale),
		"viewBox", format.Num(box.X)+" "+format.Num(box.Y)+" "+format.Num(box.W)+" "+format.Num(box.H),
		"fill", "none")
	r := &renderer{res: common.NewResolver(doc), ids: naming.NewNamer("-")}
	for _, n := range nodes {
		g, err := r.node(n, parentWorld(n))
		if err != nil {
			return "", err
		}
		root.Add(g)
	}
	return svgdom.Render(root, svgdom.SVG, indent, 0), nil
}

// parentWorld is the transform from the parent's coordinates to the
// page, identity for top-level layers.
func parentWorld(n *model.Node) geom.Affine {
	if p := n.Parent(); p != nil {
		return p.WorldTransform()
	}
	return geom.Identity
}

// unionBounds is the page-space box around nodes.
func unionBounds(nodes []*model.Node) geom.Rect {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, n := range nodes {
		b := n.WorldBounds()
		minX, minY = math.Min(minX, b.X), math.Min(minY, b.Y)
		maxX, maxY = math.Max(maxX, b.X+b.W), math.Max(maxY, b.Y+b.H)
	}
	return geom.Rect{X: minX, Y: minY, W: math.Max(maxX-minX, 1), H: math.Max(maxY-minY, 1)}
}
