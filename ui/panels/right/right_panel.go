package right

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/segmented"

	"designtool/ui/theme"
)

// Panel is the right side panel with its three tabs.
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
	p.tabs = giode.Input.Segmented("Design", "Flow", "Code", "Chat")
	p.tabs.Styles(giode.Styles{Width: -1, FontSize: 11})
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
	var body giode.Element = p.design
	switch p.tabs.Selected() {
	case 1:
		body = p.prototype
	case 2:
		body = p.code
	case 3:
		body = p.comments
	}
	return giode.Row(giode.Styles{Width: theme.RightPanelWidth, Height: -1, Wrap: giode.WrapNoWrap},
		giode.Box(giode.Styles{Width: 1, Height: -1, Background: "theme.border"}),
		giode.Stack(giode.Styles{Width: -1, FlexGrow: 1, Height: -1, Background: "theme.panel"},
			giode.Box(giode.Styles{Width: -1, Padding: giode.SymmetricInset(10, 8)}, p.tabs),
			giode.Divider(giode.Styles{Color: "theme.divider"}),
			giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, body)),
	).Layout(gtx)
}
