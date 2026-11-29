package dialogs

import (
	"image"

	"github.com/xmhrnx/giode"

	"designtool/ui/widgets"
)

// About shows the app's name, icon and how AI agents connect.
type About struct {
	open   bool
	dialog *giode.DialogElement
	close  *widgets.IconButton
	logo   image.Image
	addr   string
}

// NewAbout builds the dialog once.
func NewAbout(logo image.Image, mcpAddr string) *About {
	d := &About{logo: logo, addr: mcpAddr}
	d.close = widgets.NewIconButton("close", "Close", func() { d.open = false }).Size(26)
	d.dialog = giode.Dialog(&d.open, d.content, panelStyles)
	return d
}

// Show opens the dialog.
func (d *About) Show() { d.open = true }

func (d *About) content() giode.Element {
	ai := "The MCP server is off (DESIGNTOOL_MCP=0)."
	if d.addr != "" {
		ai = "AI agents connect over MCP at http://" + d.addr + "/mcp, or run \"designtool mcp --stdio\" for a headless server."
	}
	return giode.Stack(giode.Styles{Width: 380, Gap: 12, Align: giode.AlignCenter},
		giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd}, d.close),
		giode.IconImage(d.logo, giode.Styles{Width: 96, Height: 96}),
		giode.Text("Design Tool", giode.Styles{Color: "theme.text", FontSize: 20, FontWeight: giode.FontWeightBold}),
		giode.Text("Version 0.1 · built with Giode", giode.Styles{Color: "theme.muted", FontSize: 12}),
		giode.Box(giode.Styles{Padding: giode.SymmetricInset(8, 4)}, note(ai)),
	)
}

// Layout draws the dialog while open.
func (d *About) Layout(gtx giode.Context) giode.Dimensions { return d.dialog.Layout(gtx) }
