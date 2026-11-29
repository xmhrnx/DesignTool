package inspector

import (
	"strconv"
	"strings"

	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/widgets"
)

// strokeSection lists strokes and their weight, alignment and dashes.
type strokeSection struct {
	list   *paintList
	weight *widgets.NumberField
	align  *widgets.SelectField
	dashes *widgets.TextField
}

func newStrokeSection(c ctx) *strokeSection {
	s := &strokeSection{}
	s.list = newPaintList(c, "strokes", func(n *model.Node) *[]model.Paint { return &n.Strokes },
		func() model.Paint { return model.Solid(model.Black) })
	s.weight = widgets.NewNumberField("W", func() (float64, bool) {
		return c.num(func(n *model.Node) float64 { return n.Stroke.Weight })
	}, func(v float64) { c.all("Stroke weight", func(n *model.Node) { n.Stroke.Weight = max(v, 0) }, "stroke") }).Min(0)
	s.align = widgets.NewSelectField([]string{"Inside", "Center", "Outside"},
		[]string{string(model.StrokeInside), string(model.StrokeCenter), string(model.StrokeOutside)},
		func() string {
			return c.str(func(n *model.Node) string {
				if n.Stroke.Align == "" {
					return string(model.StrokeInside)
				}
				return string(n.Stroke.Align)
			})
		}, func(v string) {
			c.all("Stroke align", func(n *model.Node) { n.Stroke.Align = model.StrokeAlign(v) }, "stroke")
		})
	s.dashes = widgets.NewTextField("Dashes, e.g. 4 2", func() string {
		n := c.first()
		if n == nil {
			return ""
		}
		var parts []string
		for _, d := range n.Stroke.Dashes {
			parts = append(parts, strconv.FormatFloat(d, 'f', -1, 64))
		}
		return strings.Join(parts, " ")
	}, func(v string) {
		var dashes []float64
		for _, f := range strings.Fields(strings.ReplaceAll(v, ",", " ")) {
			if d, err := strconv.ParseFloat(f, 64); err == nil && d > 0 {
				dashes = append(dashes, d)
			}
		}
		c.all("Dashes", func(n *model.Node) { n.Stroke.Dashes = dashes }, "stroke")
	})
	s.list.extra = func() []giode.Element {
		return []giode.Element{widgets.Grid2(s.weight, s.align), widgets.Labeled("Dashes", s.dashes)}
	}
	return s
}

func (s *strokeSection) view() giode.Element { return s.list.view("Stroke") }
