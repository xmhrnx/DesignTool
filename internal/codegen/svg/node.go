package svg

import (
	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/codegen/common/shapesvg"
	"designtool/internal/codegen/common/svgdom"
	"designtool/internal/geom"
	"designtool/internal/model"
)

// node renders n as a <g> placed by its local transform after outer
// (the parent's transform, for exported roots). Hidden layers give nil.
func (r *renderer) node(n *model.Node, outer geom.Affine) (*svgdom.Node, error) {
	st, err := r.res.Resolve(n, false)
	if err != nil {
		return nil, err
	}
	if st.Hidden {
		return nil, nil
	}
	g := svgdom.El("g", "id", r.ids.Unique(layerID(n)), "transform", transformAttr(outer.Mul(n.LocalTransform())))
	if st.Opacity < 1 {
		g.Set("opacity", format.Num(st.Opacity))
	}
	if st.BlendMode != "" {
		g.Set("style", "mix-blend-mode: "+st.BlendMode)
	}
	if st.Blur > 0 {
		g.Set("filter", "url(#"+r.blurFilter(g, st.Blur)+")")
	}
	visual, err := r.visual(n, st)
	if err != nil {
		return nil, err
	}
	g.Add(visual)
	kids, err := r.children(n, st)
	if err != nil {
		return nil, err
	}
	return g.Add(kids), nil
}

// visual draws n's own paint: its text or its filled and stroked shape,
// with drop shadows as a filter.
func (r *renderer) visual(n *model.Node, st common.Style) (*svgdom.Node, error) {
	if n.Type == model.TypeGroup {
		return nil, nil
	}
	if st.Text != nil {
		return r.text(n, st), nil
	}
	if len(st.Backgrounds) == 0 && st.Border == nil {
		return nil, nil
	}
	p, err := common.ShapePath(n)
	if err != nil {
		return nil, err
	}
	sh := shapesvg.Shape{D: p.String(), W: n.W, H: n.H, EvenOdd: n.EvenOdd, Open: common.IsOpenPath(n)}
	v := svgdom.El("g").Add(shapesvg.Draw(sh, st, r.ids)...)
	if id := r.shadowFilter(v, st.Shadows); id != "" {
		v.Set("filter", "url(#"+id+")")
	}
	return v, nil
}

// children renders n's children, clipped to its box when it clips.
func (r *renderer) children(n *model.Node, st common.Style) (*svgdom.Node, error) {
	if len(n.Children) == 0 {
		return nil, nil
	}
	g := svgdom.El("g")
	if st.Clip {
		id := r.ids.Unique("clip")
		clip := geom.RoundRectPath(geom.R(0, 0, n.W, n.H), st.Radii)
		g.Add(svgdom.El("clipPath", "id", id).Add(svgdom.El("path", "d", clip.String())))
		g.Set("clip-path", "url(#"+id+")")
	}
	for _, c := range n.Children {
		cg, err := r.node(c, geom.Identity)
		if err != nil {
			return nil, err
		}
		g.Add(cg)
	}
	return g, nil
}

// layerID is the base of a layer's element id.
func layerID(n *model.Node) string {
	if n.Name != "" {
		return nameID(n.Name)
	}
	return nameID(string(n.Type))
}
