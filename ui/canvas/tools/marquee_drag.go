package tools

import (
	"designtool/internal/geom"
	"designtool/internal/hittest"
	"designtool/internal/model"
)

// marqueeDrag selects the layers a dragged rectangle touches.
type marqueeDrag struct {
	env   Env
	start geom.Vec
	base  []string
	scope []*model.Node
}

func newMarqueeDrag(env Env, p Pointer) *marqueeDrag {
	e := env.Editor()
	scope := hittest.MarqueeScope(e.Page(), p.Doc)
	if s := env.Scope(); s != nil {
		scope = s.Children
	}
	return &marqueeDrag{env: env, start: p.Doc, base: e.Selection(), scope: scope}
}

func (d *marqueeDrag) move(p Pointer) {
	r := geom.RectFromPoints(d.start, p.Doc)
	d.env.Feedback().Marquee = &r
	ids := append([]string(nil), d.base...)
	for _, n := range hittest.InRect(d.scope, r) {
		ids = append(ids, n.ID)
	}
	d.env.Editor().Select(ids...)
}

func (d *marqueeDrag) end(Pointer) { d.env.Feedback().Marquee = nil }
func (d *marqueeDrag) cancel()     { d.env.Feedback().Marquee = nil }
