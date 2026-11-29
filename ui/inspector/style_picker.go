package inspector

import (
	"fmt"
	"strings"

	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/widgets"
)

// stylePicker applies a shared style of one kind to the selection, or
// saves the first selected layer's values as a new one.
type stylePicker struct {
	c    ctx
	kind model.StyleType
	save *widgets.IconButton
}

func newStylePicker(c ctx, kind model.StyleType) *stylePicker {
	p := &stylePicker{c: c, kind: kind}
	p.save = widgets.NewIconButton("plus", "Save as a shared style", p.create).Size(22)
	return p
}

// current returns the style ID the first selected layer uses.
func (p *stylePicker) current() string {
	n := p.c.first()
	if n == nil {
		return ""
	}
	switch p.kind {
	case model.StyleFill:
		return n.FillStyleID
	case model.StyleEffect:
		return n.EffectStyleID
	case model.StyleText:
		if n.Text != nil {
			return n.Text.StyleID
		}
	}
	return ""
}

// create saves the layer's values as a style with a descriptive name.
func (p *stylePicker) create() {
	n := p.c.first()
	if n == nil {
		return
	}
	st := model.Style{Type: p.kind}
	switch p.kind {
	case model.StyleFill:
		st.Paints = append([]model.Paint(nil), n.Fills...)
		st.Name = "Color/" + fillName(n.Fills)
	case model.StyleEffect:
		st.Effects = append([]model.Effect(nil), n.Effects...)
		st.Name = fmt.Sprintf("Effect/%d effects", len(n.Effects))
	case model.StyleText:
		if n.Text == nil {
			return
		}
		ts := n.Text.Style
		st.Text = &ts
		st.Name = fmt.Sprintf("Text/%g %d", ts.EffectiveSize(), ts.EffectiveWeight())
	}
	e := p.c.ed()
	e.Begin("Create style")
	defer e.Commit()
	s := e.CreateStyle(st)
	p.c.s.Error(e.ApplyStyle(s.ID, e.Selection()...))
}

func fillName(ps []model.Paint) string {
	if len(ps) > 0 && ps[0].Type == model.PaintSolid {
		return strings.TrimPrefix(ps[0].Color.Hex(), "#")
	}
	if len(ps) > 0 {
		return strings.ToLower(string(ps[0].Type))
	}
	return "none"
}

// field is a dropdown of the styles of this kind, rebuilt when the
// list changes.
func (p *stylePicker) field() giode.Element {
	labels, values := []string{"No style"}, []string{""}
	for _, s := range p.c.ed().Doc.Styles {
		if s.Type == p.kind {
			labels = append(labels, s.Name)
			values = append(values, s.ID)
		}
	}
	key := string(p.kind) + "|" + strings.Join(values, ",") + "|" + strings.Join(labels, ",")
	return giode.Keyed("style-picker", key, func() *widgets.SelectField {
		return widgets.NewSelectField(labels, values, p.current, func(v string) {
			e := p.c.ed()
			if v != "" {
				p.c.s.Error(e.ApplyStyle(v, e.Selection()...))
				return
			}
			p.c.all("Detach style", func(n *model.Node) {
				switch p.kind {
				case model.StyleFill:
					n.FillStyleID = ""
				case model.StyleEffect:
					n.EffectStyleID = ""
				case model.StyleText:
					if n.Text != nil {
						n.Text.StyleID = ""
					}
				}
			})
		})
	})
}

// view is the picker row, or nothing when there's nothing to style.
func (p *stylePicker) view() giode.Element {
	return giode.Row(giode.Styles{Width: -1, Gap: 6, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
		giode.Box(giode.Styles{FlexGrow: 1, Width: -1}, p.field()), p.save)
}
