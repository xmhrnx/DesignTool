package left

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/menu"
	"github.com/xmhrnx/giode/ui/components/segmented"

	"designtool/ui/session"
	"designtool/ui/theme"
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
	p.tabs = giode.Input.Segmented("Layers", "Assets", "Kit")
	p.tabs.Styles(giode.Styles{Width: -1, FontSize: theme.FontBody})
	return p
}

// ShowTab switches to a tab: 0 layers, 1 assets, 2 kit.
func (p *Panel) ShowTab(i int) { p.tabs.SetSelected(i) }

// Layout draws the panel.
func (p *Panel) Layout(gtx giode.Context) giode.Dimensions {
	var body giode.Element
	switch p.tabs.Selected() {
	case 1:
		body = p.assets
	case 2:
		body = p.kit
	default:
		body = giode.Stack(giode.Styles{Width: -1, Height: -1}, p.pages,
			giode.Box(giode.Styles{Width: -1, Padding: giode.Inset{Top: 8, Left: 12, Bottom: 4}}, giode.Text("Layers", theme.Strong)),
			giode.Box(giode.Styles{Width: -1, FlexGrow: 1, Padding: giode.SymmetricInset(6, 0)}, p.Layers))
	}
	return giode.Row(giode.Styles{Width: theme.LeftPanelWidth, Height: -1, Wrap: giode.WrapNoWrap},
		giode.Stack(giode.Styles{Width: -1, FlexGrow: 1, Height: -1, Background: "theme.panel"},
			giode.Box(giode.Styles{Width: -1, Padding: giode.SymmetricInset(10, 8)}, p.tabs),
			giode.Divider(giode.Styles{Color: "theme.divider"}),
			giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, body)),
		giode.Box(giode.Styles{Width: 1, Height: -1, Background: "theme.border"}),
	).Layout(gtx)
}
