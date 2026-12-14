package left

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"designtool/ui/session"
)

// Panel is the left side panel.
type Panel struct {
	tabs   *segmented.Control
	pages  *PagesList
	Layers *LayersTree
	assets *AssetsList
	kit    *KitList
}

// New builds the panel once.
func New(s *session.Session, layerMenu *menu.Menu) *Panel {
	p := &Panel{pages: NewPagesList(s), Layers: NewLayersTree(s, layerMenu), assets: NewAssetsList(s), kit: NewKitList(s)}
	p.tabs = newPanelTabs()
	return p
}

// ShowTab switches to a tab: 0 layers, 1 assets, 2 kit.
func (p *Panel) ShowTab(i int) { p.tabs.SetSelected(i) }

// Layout draws the panel.
func (p *Panel) Layout(gtx giode.Context) giode.Dimensions {
	return p.panelView(p.tabs.Selected()).Layout(gtx)
}
