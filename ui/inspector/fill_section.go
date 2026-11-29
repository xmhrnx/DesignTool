package inspector

import (
	"github.com/xmhrnx/giode"

	"designtool/internal/model"
)

// fillSection lists fills.
type fillSection struct {
	list  *paintList
	style *stylePicker
}

func newFillSection(c ctx) *fillSection {
	f := &fillSection{list: newPaintList(c, "fills", func(n *model.Node) *[]model.Paint { return &n.Fills },
		func() model.Paint { return model.SolidHex("#d9d9d9") }), style: newStylePicker(c, model.StyleFill)}
	f.list.head = func() []giode.Element { return []giode.Element{f.style.view()} }
	return f
}

func (f *fillSection) view() giode.Element { return f.list.view("Fill") }
