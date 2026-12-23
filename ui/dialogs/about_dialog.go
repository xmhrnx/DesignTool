package dialogs

import (
	"image"

	"designtool/ui/widgets"
	"github.com/xmhrnx/giode/v2"
)

// About shows the app's name, icon and how AI agents connect.
type About struct {
	open     bool
	settings bool
	dialog   *giode.DialogElement
	close    *widgets.IconButton
	logo     image.Image
	addr     string
}

// NewAbout builds the dialog once.
func NewAbout(logo image.Image, mcpAddr string) *About {
	d := &About{logo: logo, addr: mcpAddr}
	d.close = newCloseButton(func() { d.open = false })
	d.dialog = newDialog(&d.open, d.content)
	return d
}

// Show opens the dialog.
func (d *About) Show()         { d.settings = false; d.open = true }
func (d *About) ShowSettings() { d.settings = true; d.open = true }

func (d *About) agentHelp() string {
	ai := "The MCP server is off (DESIGNTOOL_MCP=0)."
	if d.addr != "" {
		ai = "AI agents connect over MCP at http://" + d.addr + "/mcp, or run \"designtool mcp --stdio\" for a headless server."
	}
	return ai
}

// Layout draws the dialog while open.
func (d *About) Layout(gtx giode.Context) giode.Dimensions { return d.dialog.Layout(gtx) }
