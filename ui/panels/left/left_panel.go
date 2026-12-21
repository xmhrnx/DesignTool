package left

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"designtool/ui/session"
	"designtool/ui/widgets"
)

// Panel is the left side panel.
type Panel struct {
	tabs   *segmented.Control
	search *layerSearch
	find   *widgets.IconButton
	pages  *PagesList
	Layers *LayersTree
	assets *AssetsList
	kit    *KitList
}

// New builds the panel once.
func New(s *session.Session, layerMenu *menu.Menu) *Panel {
	p := &Panel{pages: NewPagesList(s), Layers: NewLayersTree(s, layerMenu), assets: NewAssetsList(s), kit: NewKitList(s)}
	p.tabs = newPanelTabs()
	p.search = newLayerSearch(s)
	p.find = widgets.NewIconButton("search", "Find layers ("+giode.FormatShortcut("Mod+F")+")", p.FindLayers).Size(24)
	return p
}

// FindLayers opens the layer finder and selects the previous query.
func (p *Panel) FindLayers() {
	p.ShowTab(0)
	p.search.open = true
	p.search.field.Focus()
	p.search.field.SelectAll()
}

// ShowTab switches to a tab: 0 layers, 1 assets, 2 kit.
func (p *Panel) ShowTab(i int) { p.tabs.SetSelected(i) }

// Layout draws the panel.
func (p *Panel) Layout(gtx giode.Context) giode.Dimensions {
	tab := p.tabs.Selected()
	if tab != 0 && p.search.open {
		p.search.close()
	}
	return p.panelView(tab).Layout(gtx)
}
