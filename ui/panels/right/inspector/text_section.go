package inspector

import (
	"strconv"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"designtool/internal/model"
	"designtool/ui/widgets"
)

// textSection edits typography.
type textSection struct {
	family              *widgets.TextField
	size, line, spacing *widgets.NumberField
	weight, deco, tcase *widgets.SelectField
	align, resize       *segmented.Control
	style               *stylePicker
}

var (
	weightLabels = []string{"Thin", "Light", "Regular", "Medium", "Semibold", "Bold", "Extra bold", "Black"}
	weightValues = []string{"100", "300", "400", "500", "600", "700", "800", "900"}
	alignValues  = []model.TextAlign{model.TextLeft, model.TextCenter, model.TextRight, model.TextJustify}
	resizeValues = []model.TextAutoResize{model.TextAutoWidth, model.TextAutoHeight, model.TextFixed}
)

func newTextSection(c ctx) *textSection {
	t := &textSection{style: newStylePicker(c, model.StyleText)}
	style := func(label string, fn func(*model.TextStyle)) {
		c.all(label, func(n *model.Node) {
			if n.Text != nil {
				fn(&n.Text.Style)
				n.Text.StyleID = ""
			}
		}, "text")
	}
	read := func(fn func(model.TextStyle) float64) func() (float64, bool) {
		return func() (float64, bool) {
			return c.num(func(n *model.Node) float64 {
				if n.Text == nil {
					return 0
				}
				return fn(n.Text.Style)
			})
		}
	}
	t.family = widgets.NewTextField("Font", func() string {
		return c.str(func(n *model.Node) string {
			if n.Text == nil {
				return ""
			}
			return n.Text.Style.FontFamily
		})
	}, func(v string) { style("Font", func(s *model.TextStyle) { s.FontFamily = v }) })
	t.size = widgets.NewNumberField("Aa", read(func(s model.TextStyle) float64 { return s.EffectiveSize() }),
		func(v float64) { style("Font size", func(s *model.TextStyle) { s.FontSize = max(v, 1) }) })
	t.line = widgets.NewNumberField("↕", read(func(s model.TextStyle) float64 { return s.EffectiveLineHeight() }),
		func(v float64) { style("Line height", func(s *model.TextStyle) { s.LineHeight = max(v, 0) }) })
	t.spacing = widgets.NewNumberField("|A|", read(func(s model.TextStyle) float64 { return s.LetterSpacing }),
		func(v float64) { style("Letter spacing", func(s *model.TextStyle) { s.LetterSpacing = v }) })
	t.weight = widgets.NewSelectField(weightLabels, weightValues, func() string {
		return c.str(func(n *model.Node) string {
			if n.Text == nil {
				return ""
			}
			return strconv.Itoa(n.Text.Style.EffectiveWeight())
		})
	}, func(v string) {
		w, _ := strconv.Atoi(v)
		style("Font weight", func(s *model.TextStyle) { s.FontWeight = w })
	})
	t.deco = widgets.NewSelectField([]string{"No decoration", "Underline", "Strikethrough"},
		[]string{string(model.DecorationNone), string(model.DecorationUnderline), string(model.DecorationStrike)},
		func() string {
			return c.str(func(n *model.Node) string {
				if n.Text == nil || n.Text.Style.Decoration == "" {
					return string(model.DecorationNone)
				}
				return string(n.Text.Style.Decoration)
			})
		}, func(v string) {
			style("Decoration", func(s *model.TextStyle) { s.Decoration = model.TextDecoration(v) })
		})
	t.tcase = widgets.NewSelectField([]string{"As typed", "UPPERCASE", "lowercase", "Title Case"},
		[]string{string(model.CaseOriginal), string(model.CaseUpper), string(model.CaseLower), string(model.CaseTitle)},
		func() string {
			return c.str(func(n *model.Node) string {
				if n.Text == nil || n.Text.Style.Case == "" {
					return string(model.CaseOriginal)
				}
				return string(n.Text.Style.Case)
			})
		}, func(v string) { style("Case", func(s *model.TextStyle) { s.Case = model.TextCase(v) }) })
	t.align = alignmentPicker().OnChange(func(i int) {
		style("Text align", func(s *model.TextStyle) { s.Align = alignValues[i] })
	})
	t.resize = resizePicker().OnChange(func(i int) {
		c.all("Text resizing", func(n *model.Node) {
			if n.Text != nil {
				n.Text.AutoResize = resizeValues[i]
			}
		}, "text")
	})
	return t
}

func (t *textSection) controls(n *model.Node) giode.Element {
	for i, a := range alignValues {
		if (n.Text.Style.Align == a || (n.Text.Style.Align == "" && i == 0)) && t.align.Selected() != i {
			t.align.SetSelected(i)
		}
	}
	for i, r := range resizeValues {
		if (n.Text.AutoResize == r || (n.Text.AutoResize == "" && i == 0)) && t.resize.Selected() != i {
			t.resize.SetSelected(i)
		}
	}
	return t.view()
}
