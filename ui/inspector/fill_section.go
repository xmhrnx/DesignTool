package inspector

import (
	"github.com/xmhrnx/giode"

	"designtool/internal/model"
)

// fillSection lists fills.
type fillSection struct{ list *paintList }

func newFillSection(c ctx) *fillSection {
	return &fillSection{list: newPaintList(c, "fills", func(n *model.Node) *[]model.Paint { return &n.Fills },
		func() model.Paint { return model.SolidHex("#d9d9d9") })}
}

func (f *fillSection) view() giode.Element { return f.list.view("Fill") }
