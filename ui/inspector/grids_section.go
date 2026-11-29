package inspector

import (
	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/widgets"
)

// gridsSection edits a frame's layout grids: columns, rows or a square
// grid drawn over it.
type gridsSection struct {
	c   ctx
	add *widgets.IconButton
}

// gridRow is the controls of one layout grid.
type gridRow struct {
	kind                        *widgets.SelectField
	count, gutter, margin, size *widgets.NumberField
	color                       *widgets.ColorField
	remove, eye                 *widgets.IconButton
}

var (
	gridLabels = []string{"Columns", "Rows", "Grid"}
	gridValues = []string{string(model.GridColumns), string(model.GridRows), string(model.GridSquare)}
)

func newGridsSection(c ctx) *gridsSection {
	g := &gridsSection{c: c}
	g.add = widgets.NewIconButton("plus", "Add layout grid", func() {
		c.all("Add layout grid", func(n *model.Node) {
			n.LayoutGrids = append(n.LayoutGrids, model.LayoutGrid{Kind: model.GridColumns, Count: 12, Gutter: 20, Margin: 24,
				Color: model.MustColor("#ff4d6a1a")})
		}, "layoutGrids")
	}).Size(24)
	return g
}

func (g *gridsSection) grid(i int) (model.LayoutGrid, bool) {
	n := g.c.first()
	if n == nil || i >= len(n.LayoutGrids) {
		return model.LayoutGrid{}, false
	}
	return n.LayoutGrids[i], true
}

func (g *gridsSection) edit(i int, fn func(*model.LayoutGrid)) {
	g.c.all("Layout grid", func(n *model.Node) {
		if i < len(n.LayoutGrids) {
			grids := append([]model.LayoutGrid(nil), n.LayoutGrids...)
			fn(&grids[i])
			n.LayoutGrids = grids
		}
	}, "layoutGrids")
}

func (g *gridsSection) row(i int) *gridRow {
	return giode.Keyed("grid-row", i, func() *gridRow {
		r := &gridRow{}
		num := func(label string, get func(model.LayoutGrid) float64, set func(*model.LayoutGrid, float64)) *widgets.NumberField {
			return widgets.NewNumberField(label, func() (float64, bool) {
				gr, ok := g.grid(i)
				return get(gr), ok
			}, func(v float64) { g.edit(i, func(gr *model.LayoutGrid) { set(gr, max(v, 0)) }) }).Min(0)
		}
		r.count = num("#", func(x model.LayoutGrid) float64 { return float64(x.Count) }, func(x *model.LayoutGrid, v float64) { x.Count = max(1, int(v)) })
		r.gutter = num("G", func(x model.LayoutGrid) float64 { return x.Gutter }, func(x *model.LayoutGrid, v float64) { x.Gutter = v })
		r.margin = num("M", func(x model.LayoutGrid) float64 { return x.Margin }, func(x *model.LayoutGrid, v float64) { x.Margin = v })
		r.size = num("S", func(x model.LayoutGrid) float64 { return x.Size }, func(x *model.LayoutGrid, v float64) { x.Size = max(v, 1) })
		r.kind = widgets.NewSelectField(gridLabels, gridValues, func() string {
			gr, _ := g.grid(i)
			return string(gr.Kind)
		}, func(v string) {
			g.edit(i, func(gr *model.LayoutGrid) {
				gr.Kind = model.LayoutGridKind(v)
				if gr.Kind == model.GridSquare && gr.Size == 0 {
					gr.Size = 8
				}
			})
		})
		r.color = widgets.NewColorField(func() (model.Color, bool) {
			gr, ok := g.grid(i)
			return gr.Color, ok
		}, func(col model.Color) { g.edit(i, func(gr *model.LayoutGrid) { gr.Color = col }) })
		r.eye = widgets.NewIconButton("eye", "Show or hide", func() { g.edit(i, func(gr *model.LayoutGrid) { gr.Hidden = !gr.Hidden }) }).Size(22)
		r.remove = widgets.NewIconButton("minus", "Remove grid", func() {
			g.c.all("Remove layout grid", func(n *model.Node) {
				if i < len(n.LayoutGrids) {
					n.LayoutGrids = append(append([]model.LayoutGrid(nil), n.LayoutGrids[:i]...), n.LayoutGrids[i+1:]...)
				}
			}, "layoutGrids")
		}).Size(22)
		return r
	})
}

func (g *gridsSection) view() giode.Element {
	n := g.c.first()
	if n == nil || !n.Type.IsFrameLike() {
		return nil
	}
	var rows []giode.Element
	for i, gr := range n.LayoutGrids {
		r := g.row(i)
		if gr.Hidden {
			r.eye.SetIcon("eye-off")
		} else {
			r.eye.SetIcon("eye")
		}
		rows = append(rows, giode.Row(giode.Styles{Width: -1, Gap: 6, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1, Width: -1}, r.kind), r.eye, r.remove))
		if gr.Kind == model.GridSquare {
			rows = append(rows, widgets.Grid2(r.size, giode.Box(giode.Styles{})))
		} else {
			rows = append(rows, widgets.Grid2(r.count, r.gutter), widgets.Grid2(r.margin, giode.Box(giode.Styles{})))
		}
		rows = append(rows, r.color)
	}
	return widgets.Section("Layout grids", []giode.Element{g.add}, rows...)
}
