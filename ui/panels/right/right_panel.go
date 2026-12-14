package right

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"
)

// Panel is the right side panel with its four tabs.
type Panel struct {
	tabs      *segmented.Control
	design    giode.Element
	prototype *PrototypeTab
	code      *CodeTab
	comments  *CommentsTab
}

// New builds the panel around the design inspector.
func New(design giode.Element, prototype *PrototypeTab, code *CodeTab, comments *CommentsTab) *Panel {
	p := &Panel{design: design, prototype: prototype, code: code, comments: comments}
	p.tabs = newPanelTabs()
	return p
}

// Tab indexes.
const (
	TabDesign = iota
	TabPrototype
	TabCode
	TabComments
)

// Comments is the comments tab.
func (p *Panel) Comments() *CommentsTab { return p.comments }

// ShowTab switches tabs: TabDesign, TabPrototype, TabCode, TabComments.
func (p *Panel) ShowTab(i int) { p.tabs.SetSelected(i) }

// Layout draws the panel.
func (p *Panel) Layout(gtx giode.Context) giode.Dimensions {
	return p.panelView(p.tabs.Selected()).Layout(gtx)
}
