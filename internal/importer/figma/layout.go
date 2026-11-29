package figma

import (
	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// alignments maps Figma axis alignments to the model's.
var alignments = map[string]model.LayoutAlign{
	"MIN": model.AlignStart, "CENTER": model.AlignCenter, "MAX": model.AlignEnd,
	"SPACE_BETWEEN": model.AlignSpaceBetween, "BASELINE": model.AlignBaseline,
}

// gridKinds maps layout grid patterns.
var gridKinds = map[string]model.LayoutGridKind{
	"COLUMNS": model.GridColumns, "ROWS": model.GridRows, "GRID": model.GridSquare,
}

// frameLayout copies auto layout and layout grids of a frame-like node.
func (c *converter) frameLayout(n *model.Node, f *wire.Node) {
	if mode := f.LayoutMode; mode == "HORIZONTAL" || mode == "VERTICAL" {
		n.Layout = &model.AutoLayout{
			Mode:       model.LayoutMode(mode),
			Gap:        f.ItemSpacing,
			CounterGap: f.CounterAxisSpacing,
			Padding: model.Padding{
				Top: f.PaddingTop, Right: f.PaddingRight, Bottom: f.PaddingBottom, Left: f.PaddingLeft,
			},
			PrimaryAlign: alignOr(f.PrimaryAxisAlignItems),
			CounterAlign: alignOr(f.CounterAxisAlignItems),
			Wrap:         f.LayoutWrap == "WRAP",
			Reverse:      f.ItemReverseZIndex,
		}
	}
	for _, g := range f.LayoutGrids {
		kind, ok := gridKinds[g.Pattern]
		if !ok {
			c.warnf("layout grids of pattern %s were skipped", g.Pattern)
			continue
		}
		mg := model.LayoutGrid{
			Kind: kind, Count: g.Count, Size: g.SectionSize, Gutter: g.GutterSize,
			Margin: g.Offset, Hidden: !isVisible(g.Visible),
		}
		if g.Color != nil {
			mg.Color = *g.Color
		}
		n.LayoutGrids = append(n.LayoutGrids, mg)
	}
}

// alignOr maps an alignment, defaulting to the start.
func alignOr(v string) model.LayoutAlign {
	if a, ok := alignments[v]; ok {
		return a
	}
	return model.AlignStart
}
