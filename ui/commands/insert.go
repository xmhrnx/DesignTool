package commands

import (
	"designtool/internal/editor"
	"designtool/internal/model"
)

func (r *Registry) insertCommands() {
	e, s := r.s.Editor, r.s
	g := "Insert"
	r.add(&Command{ID: "insert.autolayout", Label: "Add auto layout", Group: g, Shortcut: "Shift+A", Icon: "layout-col",
		Enabled: r.hasSelection, Run: func() { s.Error(AddAutoLayout(e)) }})
	r.add(&Command{ID: "insert.component", Label: "Create component", Group: g, Shortcut: "Mod+Alt+K", Icon: "component",
		Enabled: r.hasSelection, Run: func() {
			_, err := e.CreateComponent()
			s.Error(err)
		}})
	r.add(&Command{ID: "insert.variants", Label: "Combine as variants", Group: g, Enabled: r.hasSelection, Run: func() {
		_, err := e.CombineAsVariants()
		s.Error(err)
	}})
	r.add(&Command{ID: "insert.detach", Label: "Detach instance", Group: g, Shortcut: "Mod+Alt+B", Enabled: r.hasSelection,
		Run: func() { e.Detach(e.Selection()...) }})
	r.add(&Command{ID: "insert.image", Label: "Place image…", Group: g, Shortcut: "Mod+Shift+K", Icon: "image", Run: r.h.Import})
}

// AddAutoLayout wraps the selection in an auto layout frame, or turns a
// selected frame into one.
func AddAutoLayout(e *editor.Editor) error {
	sel := e.TopLevelSelection()
	if len(sel) == 1 && sel[0].Type.IsFrameLike() && !sel[0].HasAutoLayout() {
		n := sel[0]
		dir := model.LayoutVertical
		if len(n.Children) > 1 {
			b0, b1 := n.Children[0].Bounds(), n.Children[1].Bounds()
			if abs(b1.X-b0.X) > abs(b1.Y-b0.Y) {
				dir = model.LayoutHorizontal
			}
		}
		e.Update(n.ID, func(n *model.Node) {
			n.Layout = &model.AutoLayout{Mode: dir, Gap: 10, Padding: model.UniformPadding(10)}
			n.LayoutChild.SizingH, n.LayoutChild.SizingV = model.SizingHug, model.SizingHug
		}, "layout")
		return nil
	}
	e.Begin("Add auto layout")
	defer e.Commit()
	f, err := e.Group(true)
	if err != nil {
		return err
	}
	e.Select(f.ID)
	return AddAutoLayout(e)
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
