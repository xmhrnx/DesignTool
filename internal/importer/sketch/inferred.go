package sketch

import (
	"math"
	"sort"

	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// inferredAnchors maps smart layout anchors to primary alignments.
var inferredAnchors = map[int]model.LayoutAlign{0: model.AlignStart, 1: model.AlignCenter, 2: model.AlignEnd}

// span is a child's extent along the layout axis.
type span struct{ start, end float64 }

// inferredLayout approximates smart layout (which only says how a group
// grows) as auto layout along its axis, with the average gap between
// the children as they are placed.
func inferredLayout(l *wire.Layer, g *wire.GroupLayout) *model.AutoLayout {
	al := &model.AutoLayout{Mode: model.LayoutHorizontal, PrimaryAlign: alignOr(inferredAnchors, g.LayoutAnchor), CounterAlign: model.AlignStart}
	vertical := g.Axis == 1
	if vertical {
		al.Mode = model.LayoutVertical
	}
	var spans []span
	for _, k := range l.Layers {
		if k == nil || k.Frame == nil || !k.Visible() {
			continue
		}
		s := span{k.Frame.X, k.Frame.X + k.Frame.Width}
		if vertical {
			s = span{k.Frame.Y, k.Frame.Y + k.Frame.Height}
		}
		spans = append(spans, s)
	}
	if len(spans) < 2 {
		return al
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	total := 0.0
	for i := 1; i < len(spans); i++ {
		total += spans[i].start - spans[i-1].end
	}
	al.Gap = math.Max(0, math.Round(total/float64(len(spans)-1)*1000)/1000)
	return al
}
