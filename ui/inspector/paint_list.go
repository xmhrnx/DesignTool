package inspector

import (
	"fmt"

	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/widgets"
)

// paintList edits a list of paints (fills or strokes) of the first
// selected layer; rows are kept per index.
type paintList struct {
	c     ctx
	name  string // "fills" or "strokes"
	get   func(*model.Node) *[]model.Paint
	add   *widgets.IconButton
	extra func() []giode.Element
	head  func() []giode.Element
}

// paintRow is the controls of one paint.
type paintRow struct {
	color  *widgets.ColorField
	kind   *widgets.SelectField
	remove *widgets.IconButton
	eye    *widgets.IconButton
}

func newPaintList(c ctx, name string, get func(*model.Node) *[]model.Paint, def func() model.Paint) *paintList {
	l := &paintList{c: c, name: name, get: get}
	l.add = widgets.NewIconButton("plus", "Add "+name[:len(name)-1], func() {
		c.all("Add "+name, func(n *model.Node) {
			list := get(n)
			*list = append(*list, def())
			if name == "strokes" && n.Stroke.Weight == 0 {
				n.Stroke.Weight = 1
				if n.Stroke.Align == "" {
					n.Stroke.Align = model.StrokeInside
				}
			}
		}, name, "stroke")
	}).Size(24)
	return l
}

// edit changes paint i of every selected layer that has it.
func (l *paintList) edit(i int, label string, fn func(*model.Paint)) {
	l.c.all(label, func(n *model.Node) {
		if list := l.get(n); i < len(*list) {
			ps := append([]model.Paint(nil), *list...)
			fn(&ps[i])
			*list = ps
			if l.name == "fills" {
				n.FillStyleID = ""
			}
		}
	}, l.name)
}

func (l *paintList) paint(i int) (model.Paint, bool) {
	n := l.c.first()
	if n == nil {
		return model.Paint{}, false
	}
	list := *l.get(n)
	if i >= len(list) {
		return model.Paint{}, false
	}
	return list[i], true
}

func (l *paintList) row(i int) *paintRow {
	return giode.Keyed("paint-"+l.name, i, func() *paintRow {
		r := &paintRow{}
		r.remove = widgets.NewIconButton("minus", "Remove", func() {
			l.c.all("Remove "+l.name, func(n *model.Node) {
				if list := l.get(n); i < len(*list) {
					*list = append(append([]model.Paint(nil), (*list)[:i]...), (*list)[i+1:]...)
				}
			}, l.name)
		}).Size(22)
		r.eye = widgets.NewIconButton("eye", "Show or hide", func() {
			l.edit(i, "Toggle paint", func(p *model.Paint) { p.Hidden = !p.Hidden })
		}).Size(22)
		r.color = widgets.NewColorField(func() (model.Color, bool) {
			p, ok := l.paint(i)
			return paintColor(p), ok
		}, func(c model.Color) {
			l.edit(i, "Color", func(p *model.Paint) { setPaintColor(p, c) })
		}).Trailing(r.eye, r.remove).Palette(l.c.docColors)
		r.kind = widgets.NewSelectField(paintLabels, paintValues, func() string {
			p, _ := l.paint(i)
			return string(p.Type)
		}, func(v string) {
			l.edit(i, "Paint type", func(p *model.Paint) { *p = convertPaint(*p, model.PaintType(v)) })
		})
		return r
	})
}

func (l *paintList) view(title string) giode.Element {
	n := l.c.first()
	if n == nil {
		return nil
	}
	list := *l.get(n)
	var rows []giode.Element
	if l.head != nil {
		rows = append(rows, l.head()...)
	}
	for i := range list {
		r := l.row(i)
		if list[i].Hidden {
			r.eye.SetIcon("eye-off")
		} else {
			r.eye.SetIcon("eye")
		}
		rows = append(rows, giode.Stack(giode.Styles{Width: -1, Gap: 4},
			r.color, widgets.Labeled(fmt.Sprintf("%s %d", map[string]string{"fills": "Fill", "strokes": "Stroke"}[l.name], i+1), r.kind)))
	}
	if l.extra != nil && len(list) > 0 {
		rows = append(rows, l.extra()...)
	}
	return widgets.Section(title, []giode.Element{l.add}, rows...)
}
