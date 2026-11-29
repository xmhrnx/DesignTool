package inspector

import (
	"github.com/xmhrnx/giode"

	"designtool/ui/widgets"
)

// exportSection starts exports of the selection.
type exportSection struct {
	button *widgets.TextButton
}

func newExportSection(open func()) *exportSection {
	return &exportSection{button: widgets.NewTextButton("Export selection…", "export", false, open)}
}

func (e *exportSection) view() giode.Element {
	return widgets.Section("Export", nil, e.button)
}
