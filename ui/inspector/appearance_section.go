package inspector

import (
	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/widgets"
)

// appearanceSection edits opacity, blend mode and visibility.
type appearanceSection struct {
	c       ctx
	opacity *widgets.NumberField
	blend   *widgets.SelectField
	eye     *widgets.IconButton
}

func newAppearanceSection(c ctx) *appearanceSection {
	a := &appearanceSection{c: c}
	a.opacity = widgets.NewNumberField("%", func() (float64, bool) {
		return c.num(func(n *model.Node) float64 { return n.EffectiveOpacity() * 100 })
	}, func(v float64) {
		c.all("Opacity", func(n *model.Node) { n.SetOpacity(max(0, min(100, v)) / 100) }, "opacity")
	}).Decimals(0)
	modes := []model.BlendMode{model.BlendNormal, model.BlendMultiply, model.BlendScreen, model.BlendOverlay, model.BlendDarken, model.BlendLighten}
	var labels, values []string
	for _, m := range modes {
		labels = append(labels, titleCase(string(m)))
		values = append(values, string(m))
	}
	a.blend = widgets.NewSelectField(labels, values, func() string {
		return c.str(func(n *model.Node) string {
			if n.BlendMode == "" {
				return string(model.BlendNormal)
			}
			return string(n.BlendMode)
		})
	}, func(v string) {
		c.all("Blend mode", func(n *model.Node) { n.BlendMode = model.BlendMode(v) }, "blendMode")
	})
	a.eye = widgets.NewIconButton("eye", "Show or hide", func() {
		hidden := c.first() != nil && c.first().Hidden
		c.all("Visibility", func(n *model.Node) { n.Hidden = !hidden }, "hidden")
	}).Size(24)
	return a
}

func (a *appearanceSection) view() giode.Element {
	if n := a.c.first(); n != nil && n.Hidden {
		a.eye.SetIcon("eye-off")
	} else {
		a.eye.SetIcon("eye")
	}
	return widgets.Section("Layer", []giode.Element{a.eye}, widgets.Grid2(a.opacity, a.blend))
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	out := []byte(s)
	for i := 1; i < len(out); i++ {
		if out[i] >= 'A' && out[i] <= 'Z' {
			out[i] += 'a' - 'A'
		}
	}
	return string(out)
}
