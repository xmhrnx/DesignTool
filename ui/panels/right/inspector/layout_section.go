package inspector

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"designtool/internal/model"
	"designtool/ui/commands"
	"designtool/ui/widgets"
)

// layoutSection edits a frame's auto layout.
type layoutSection struct {
	add, remove        *widgets.IconButton
	dir                *segmented.Control
	gap, padH, padV    *widgets.NumberField
	cols, rows, rowGap *widgets.NumberField
	primary, counter   *widgets.SelectField
	wrap, clip         *widgets.IconButton
}

var (
	primaryLabels = []string{"Start", "Center", "End", "Space between"}
	primaryValues = []string{string(model.AlignStart), string(model.AlignCenter), string(model.AlignEnd), string(model.AlignSpaceBetween)}
	counterLabels = []string{"Start", "Center", "End", "Stretch"}
	counterValues = []string{string(model.AlignStart), string(model.AlignCenter), string(model.AlignEnd), string(model.AlignStretch)}
)

func newLayoutSection(c ctx) *layoutSection {
	l := &layoutSection{}
	withLayout := func(label string, fn func(*model.AutoLayout)) {
		c.all(label, func(n *model.Node) {
			if n.Layout != nil {
				fn(n.Layout)
			}
		}, "layout")
	}
	layoutNum := func(label string, get func(*model.AutoLayout) float64, set func(*model.AutoLayout, float64)) *widgets.NumberField {
		return widgets.NewNumberField(label, func() (float64, bool) {
			return c.num(func(n *model.Node) float64 {
				if n.Layout == nil {
					return 0
				}
				return get(n.Layout)
			})
		}, func(v float64) { withLayout("Auto layout", func(a *model.AutoLayout) { set(a, max(v, 0)) }) }).Min(0)
	}
	l.add = widgets.NewIconButton("plus", "Add auto layout  "+giode.FormatShortcut("Shift+A"), func() { c.s.Error(commands.AddAutoLayout(c.ed())) }).Size(24)
	l.remove = widgets.NewIconButton("minus", "Remove auto layout", func() {
		c.all("Remove auto layout", func(n *model.Node) {
			n.Layout = nil
			n.LayoutChild.SizingH, n.LayoutChild.SizingV = model.SizingFixed, model.SizingFixed
		}, "layout")
	}).Size(24)
	l.dir = directionPicker().OnChange(func(i int) {
		withLayout("Direction", func(a *model.AutoLayout) {
			a.Mode = []model.LayoutMode{model.LayoutVertical, model.LayoutHorizontal, model.LayoutGridMode}[i]
			if a.Mode == model.LayoutGridMode && a.Columns == 0 {
				a.Columns, a.CounterGap = 3, a.Gap
			}
		})
	})
	l.cols = layoutNum("Cols", func(a *model.AutoLayout) float64 { return float64(max(1, a.Columns)) }, func(a *model.AutoLayout, v float64) { a.Columns = max(1, int(v)) })
	l.rows = layoutNum("Rows", func(a *model.AutoLayout) float64 { return float64(a.Rows) }, func(a *model.AutoLayout, v float64) { a.Rows = int(v) })
	l.rowGap = layoutNum("↕", func(a *model.AutoLayout) float64 { return a.CounterGap }, func(a *model.AutoLayout, v float64) { a.CounterGap = v })
	l.gap = layoutNum("↔", func(a *model.AutoLayout) float64 { return a.Gap }, func(a *model.AutoLayout, v float64) { a.Gap = v })
	l.padH = layoutNum("⇿", func(a *model.AutoLayout) float64 { return a.Padding.Left }, func(a *model.AutoLayout, v float64) { a.Padding.Left, a.Padding.Right = v, v })
	l.padV = layoutNum("⇕", func(a *model.AutoLayout) float64 { return a.Padding.Top }, func(a *model.AutoLayout, v float64) { a.Padding.Top, a.Padding.Bottom = v, v })
	alignGet := func(fn func(*model.AutoLayout) model.LayoutAlign) func() string {
		return func() string {
			return c.str(func(n *model.Node) string {
				if n.Layout == nil {
					return ""
				}
				v := fn(n.Layout)
				if v == "" {
					v = model.AlignStart
				}
				return string(v)
			})
		}
	}
	l.primary = widgets.NewSelectField(primaryLabels, primaryValues, alignGet(func(a *model.AutoLayout) model.LayoutAlign { return a.PrimaryAlign }),
		func(v string) {
			withLayout("Align", func(a *model.AutoLayout) { a.PrimaryAlign = model.LayoutAlign(v) })
		})
	l.counter = widgets.NewSelectField(counterLabels, counterValues, alignGet(func(a *model.AutoLayout) model.LayoutAlign { return a.CounterAlign }),
		func(v string) {
			withLayout("Align", func(a *model.AutoLayout) { a.CounterAlign = model.LayoutAlign(v) })
		})
	l.wrap = widgets.NewIconButton("layout-row", "Wrap", func() { withLayout("Wrap", func(a *model.AutoLayout) { a.Wrap = !a.Wrap }) }).Size(24).
		Active(func() bool { n := c.first(); return n != nil && n.Layout != nil && n.Layout.Wrap })
	l.clip = widgets.NewIconButton("frame", "Clip content", func() {
		c.all("Clip content", func(n *model.Node) { n.ClipContent = !n.ClipContent }, "clipContent")
	}).Size(24).Active(func() bool { n := c.first(); return n != nil && n.ClipContent })
	return l
}

func (l *layoutSection) controls(n *model.Node) giode.Element {
	if !n.HasAutoLayout() {
		return l.disabledView()
	}
	want := 0
	switch n.Layout.Mode {
	case model.LayoutHorizontal:
		want = 1
	case model.LayoutGridMode:
		want = 2
	}
	if l.dir.Selected() != want {
		l.dir.SetSelected(want)
	}
	if want == 2 {
		return l.gridView()
	}
	return l.flexView()
}
