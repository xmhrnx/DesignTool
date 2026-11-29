package inspector

import (
	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/widgets"
)

// sizingSection edits how a layer sizes inside auto layout (fixed, hug,
// fill), or its constraints inside a plain frame.
type sizingSection struct {
	c        ctx
	w, h     *widgets.SelectField
	cw, ch   *widgets.SelectField
	absolute *widgets.IconButton
}

func newSizingSection(c ctx) *sizingSection {
	s := &sizingSection{c: c}
	labels := []string{"Fixed", "Hug contents", "Fill container"}
	values := []string{string(model.SizingFixed), string(model.SizingHug), string(model.SizingFill)}
	sizing := func(h bool) *widgets.SelectField {
		return widgets.NewSelectField(labels, values, func() string {
			return c.str(func(n *model.Node) string {
				v := n.LayoutChild.SizingV
				if h {
					v = n.LayoutChild.SizingH
				}
				if v == "" {
					v = textSizing(n, h)
				}
				return string(v)
			})
		}, func(v string) {
			c.all("Resizing", func(n *model.Node) {
				if h {
					n.LayoutChild.SizingH = model.Sizing(v)
				} else {
					n.LayoutChild.SizingV = model.Sizing(v)
				}
				if n.Type == model.TypeText && n.Text != nil && h {
					switch model.Sizing(v) {
					case model.SizingHug:
						n.Text.AutoResize = model.TextAutoWidth
					default:
						n.Text.AutoResize = model.TextAutoHeight
					}
				}
			}, "layoutChild")
		})
	}
	s.w, s.h = sizing(true), sizing(false)
	cons := func(h bool) *widgets.SelectField {
		l := []string{"Left", "Right", "Left & right", "Center", "Scale"}
		if !h {
			l = []string{"Top", "Bottom", "Top & bottom", "Center", "Scale"}
		}
		v := []string{string(model.ConstraintStart), string(model.ConstraintEnd), string(model.ConstraintBoth), string(model.ConstraintCenter), string(model.ConstraintScale)}
		return widgets.NewSelectField(l, v, func() string {
			return c.str(func(n *model.Node) string {
				x := n.Constraints.V
				if h {
					x = n.Constraints.H
				}
				if x == "" {
					x = model.ConstraintStart
				}
				return string(x)
			})
		}, func(val string) {
			c.all("Constraints", func(n *model.Node) {
				if h {
					n.Constraints.H = model.Constraint(val)
				} else {
					n.Constraints.V = model.Constraint(val)
				}
			}, "constraints")
		})
	}
	s.cw, s.ch = cons(true), cons(false)
	s.absolute = widgets.NewIconButton("target", "Absolute position (ignore auto layout)", func() {
		c.all("Absolute position", func(n *model.Node) { n.LayoutChild.Absolute = !n.LayoutChild.Absolute }, "layoutChild")
	}).Size(24).Active(func() bool { n := c.first(); return n != nil && n.LayoutChild.Absolute })
	return s
}

func (s *sizingSection) view() giode.Element {
	n := s.c.first()
	if n == nil {
		return nil
	}
	inAuto := n.Parent() != nil && n.Parent().HasAutoLayout()
	var rows []giode.Element
	if inAuto || n.HasAutoLayout() || n.Type == model.TypeText {
		rows = append(rows, widgets.Labeled("Width", s.w), widgets.Labeled("Height", s.h))
	}
	if n.Parent() != nil && (!inAuto || n.LayoutChild.Absolute) {
		rows = append(rows, widgets.Labeled("Horizontal", s.cw), widgets.Labeled("Vertical", s.ch))
	}
	if len(rows) == 0 {
		return nil
	}
	var actions []giode.Element
	if inAuto {
		actions = append(actions, s.absolute)
	}
	return widgets.Section("Resizing & constraints", actions, rows...)
}

// textSizing derives a text layer's sizing from its resize mode.
func textSizing(n *model.Node, horizontal bool) model.Sizing {
	if n.Text == nil {
		return model.SizingFixed
	}
	switch n.Text.AutoResize {
	case model.TextAutoWidth, "":
		return model.SizingHug
	case model.TextAutoHeight:
		if !horizontal {
			return model.SizingHug
		}
	}
	return model.SizingFixed
}
