package inspector

import (
	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/widgets"
)

// effectsSection lists shadows and blurs.
type effectsSection struct {
	c     ctx
	add   *widgets.IconButton
	style *stylePicker
}

// effectRow is the controls of one effect.
type effectRow struct {
	kind               *widgets.SelectField
	x, y, blur, spread *widgets.NumberField
	color              *widgets.ColorField
	remove             *widgets.IconButton
}

var (
	effectLabels = []string{"Drop shadow", "Inner shadow", "Layer blur", "Background blur"}
	effectValues = []string{string(model.EffectDropShadow), string(model.EffectInnerShadow), string(model.EffectLayerBlur), string(model.EffectBackgroundBlur)}
)

func newEffectsSection(c ctx) *effectsSection {
	e := &effectsSection{c: c, style: newStylePicker(c, model.StyleEffect)}
	e.add = widgets.NewIconButton("plus", "Add effect", func() {
		c.all("Add effect", func(n *model.Node) {
			n.Effects = append(n.Effects, model.DropShadow(model.MustColor("#00000040"), 0, 4, 12, 0))
		}, "effects")
	}).Size(24)
	return e
}

func (e *effectsSection) edit(i int, label string, fn func(*model.Effect)) {
	e.c.all(label, func(n *model.Node) {
		if i < len(n.Effects) {
			fx := append([]model.Effect(nil), n.Effects...)
			fn(&fx[i])
			n.Effects = fx
			n.EffectStyleID = ""
		}
	}, "effects")
}

func (e *effectsSection) effect(i int) (model.Effect, bool) {
	n := e.c.first()
	if n == nil || i >= len(n.Effects) {
		return model.Effect{}, false
	}
	return n.Effects[i], true
}

func (e *effectsSection) row(i int) *effectRow {
	return giode.Keyed("effect-row", i, func() *effectRow {
		r := &effectRow{}
		num := func(label string, get func(model.Effect) float64, set func(*model.Effect, float64)) *widgets.NumberField {
			return widgets.NewNumberField(label, func() (float64, bool) {
				fx, ok := e.effect(i)
				return get(fx), ok
			}, func(v float64) { e.edit(i, "Effect", func(fx *model.Effect) { set(fx, v) }) })
		}
		r.x = num("X", func(f model.Effect) float64 { return f.OffsetX }, func(f *model.Effect, v float64) { f.OffsetX = v })
		r.y = num("Y", func(f model.Effect) float64 { return f.OffsetY }, func(f *model.Effect, v float64) { f.OffsetY = v })
		r.blur = num("B", func(f model.Effect) float64 { return f.Radius }, func(f *model.Effect, v float64) { f.Radius = max(v, 0) })
		r.spread = num("S", func(f model.Effect) float64 { return f.Spread }, func(f *model.Effect, v float64) { f.Spread = v })
		r.remove = widgets.NewIconButton("minus", "Remove effect", func() {
			e.c.all("Remove effect", func(n *model.Node) {
				if i < len(n.Effects) {
					n.Effects = append(append([]model.Effect(nil), n.Effects[:i]...), n.Effects[i+1:]...)
				}
			}, "effects")
		}).Size(22)
		r.kind = widgets.NewSelectField(effectLabels, effectValues, func() string {
			fx, _ := e.effect(i)
			return string(fx.Type)
		}, func(v string) { e.edit(i, "Effect type", func(fx *model.Effect) { fx.Type = model.EffectType(v) }) })
		r.color = widgets.NewColorField(func() (model.Color, bool) {
			fx, ok := e.effect(i)
			return fx.Color, ok
		}, func(c model.Color) { e.edit(i, "Effect color", func(fx *model.Effect) { fx.Color = c }) }).Palette(e.c.docColors)
		return r
	})
}

func (e *effectsSection) view() giode.Element {
	n := e.c.first()
	if n == nil {
		return nil
	}
	rows := []giode.Element{e.style.view()}
	for i, fx := range n.Effects {
		r := e.row(i)
		rows = append(rows, giode.Row(giode.Styles{Width: -1, Gap: 6, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1, Width: -1}, r.kind), r.remove))
		if fx.Type == model.EffectDropShadow || fx.Type == model.EffectInnerShadow {
			rows = append(rows, widgets.Grid2(r.x, r.y), widgets.Grid2(r.blur, r.spread), r.color)
		} else {
			rows = append(rows, widgets.Grid2(r.blur, giode.Box(giode.Styles{})))
		}
	}
	return widgets.Section("Effects", []giode.Element{e.add}, rows...)
}
