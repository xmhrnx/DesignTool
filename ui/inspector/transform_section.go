package inspector

import (
	"github.com/xmhrnx/giode"

	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/ui/widgets"
)

// transformSection edits position, size, rotation and corner radius.
type transformSection struct {
	c             ctx
	x, y, w, h, r *widgets.NumberField
	radius        *widgets.NumberField
	corners       [4]*widgets.NumberField
	perCorner     bool
	cornerBtn     *widgets.IconButton
	flipH, flipV  *widgets.IconButton
	ratio         *widgets.IconButton
	lockRatio     bool
}

func newTransformSection(c ctx) *transformSection {
	t := &transformSection{c: c}
	bound := func(label string, read func(*model.Node) float64, write func(r *geom.Rect, v float64)) *widgets.NumberField {
		return widgets.NewNumberField(label, func() (float64, bool) { return c.num(read) }, func(v float64) {
			e := c.ed()
			e.Do("Edit "+label, func() {
				for _, n := range c.nodes() {
					r := n.Bounds()
					oldW, oldH := r.W, r.H
					write(&r, v)
					if t.lockRatio && oldW > 0 && oldH > 0 {
						switch label {
						case "W":
							r.H = r.W * oldH / oldW
						case "H":
							r.W = r.H * oldW / oldH
						}
					}
					e.SetBounds(n.ID, r)
				}
			})
		})
	}
	t.x = bound("X", func(n *model.Node) float64 { return n.X }, func(r *geom.Rect, v float64) { r.X = v })
	t.y = bound("Y", func(n *model.Node) float64 { return n.Y }, func(r *geom.Rect, v float64) { r.Y = v })
	t.w = bound("W", func(n *model.Node) float64 { return n.W }, func(r *geom.Rect, v float64) { r.W = max(v, 0) })
	t.h = bound("H", func(n *model.Node) float64 { return n.H }, func(r *geom.Rect, v float64) { r.H = max(v, 0) })
	t.r = widgets.NewNumberField("°", func() (float64, bool) { return c.num(func(n *model.Node) float64 { return n.Rotation }) },
		func(v float64) {
			var ids []string
			for _, n := range c.nodes() {
				ids = append(ids, n.ID)
			}
			c.ed().Rotate(ids, v)
		})
	t.radius = widgets.NewNumberField("R", func() (float64, bool) { return c.num(func(n *model.Node) float64 { return n.CornerRadius }) },
		func(v float64) {
			c.all("Corner radius", func(n *model.Node) { n.CornerRadius, n.CornerRadii = max(v, 0), nil }, "cornerRadius", "cornerRadii")
		}).Min(0)
	labels := [4]string{"↖", "↗", "↘", "↙"}
	for i := range t.corners {
		idx := i
		t.corners[i] = widgets.NewNumberField(labels[i], func() (float64, bool) {
			return c.num(func(n *model.Node) float64 { return n.Radii()[idx] })
		}, func(v float64) {
			c.all("Corner radius", func(n *model.Node) {
				r := n.Radii()
				r[idx] = max(v, 0)
				n.CornerRadii = &r
			}, "cornerRadii")
		}).Min(0)
	}
	t.cornerBtn = widgets.NewIconButton("radius", "Independent corners", func() { t.perCorner = !t.perCorner }).Size(24).
		Active(func() bool { return t.perCorner })
	t.ratio = widgets.NewIconButton("link", "Keep aspect ratio", func() { t.lockRatio = !t.lockRatio }).Size(24).
		Active(func() bool { return t.lockRatio })
	t.flipH = widgets.NewIconButton("flip-h", "Flip horizontal", func() { c.ed().Flip(true) }).Size(24)
	t.flipV = widgets.NewIconButton("flip-v", "Flip vertical", func() { c.ed().Flip(false) }).Size(24)
	return t
}

func (t *transformSection) view() giode.Element {
	n := t.c.first()
	rows := []giode.Element{
		widgets.Grid2(t.x, t.y),
		giode.Row(giode.Styles{Width: -1, Gap: 6, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1, Width: -1}, widgets.Grid2(t.w, t.h)), t.ratio),
		giode.Row(giode.Styles{Width: -1, Gap: 6, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1, Width: -1}, widgets.Grid2(t.r, t.radiusField(n))), t.cornerBtn),
	}
	if t.perCorner && hasCorners(n) {
		rows = append(rows, widgets.Grid2(t.corners[0], t.corners[1], t.corners[3], t.corners[2]))
	}
	actions := []giode.Element{t.flipH, t.flipV}
	return widgets.Section(sectionTitle(n), actions, rows...)
}

func (t *transformSection) radiusField(n *model.Node) giode.Element {
	if !hasCorners(n) {
		return giode.Box(giode.Styles{})
	}
	return t.radius
}

func hasCorners(n *model.Node) bool {
	if n == nil {
		return false
	}
	switch n.Type {
	case model.TypeRectangle, model.TypeFrame, model.TypeComponent, model.TypeInstance, model.TypeSection, model.TypeComponentSet:
		return true
	}
	return false
}

// sectionTitle names the layer kind.
func sectionTitle(n *model.Node) string {
	if n == nil {
		return "Layer"
	}
	switch n.Type {
	case model.TypeFrame:
		return "Frame"
	case model.TypeComponent:
		return "Component"
	case model.TypeInstance:
		return "Instance"
	case model.TypeText:
		return "Text"
	case model.TypeGroup:
		return "Group"
	case model.TypeSection:
		return "Section"
	}
	return "Shape"
}
