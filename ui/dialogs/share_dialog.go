package dialogs

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/checkbox"
	"github.com/xmhrnx/giode/ui/components/input"
	"github.com/xmhrnx/giode/ui/components/scroll"

	"designtool/internal/collab"
	"designtool/internal/model"
	"designtool/internal/prefs"
	"designtool/ui/session"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// Share hosts the open file for others (people and AI agents) or joins
// someone else's session.
type Share struct {
	s       *session.Session
	open    bool
	dialog  *giode.DialogElement
	scroll  *scroll.Scroll
	close   *widgets.IconButton
	name    *widgets.TextField
	port    *input.Input
	public  *checkbox.Checkbox
	start   *widgets.TextButton
	address *input.Input
	token   *input.Input
	join    *widgets.TextButton
	stop    *widgets.TextButton
	copy    *widgets.TextButton
	copyMCP *widgets.TextButton
	busy    bool
	err     string
}

// NewShare builds the dialog once.
func NewShare(s *session.Session) *Share {
	d := &Share{s: s}
	d.close = widgets.NewIconButton("close", "Close", func() { d.open = false }).Size(26)
	d.name = widgets.NewTextField("Your name", func() string { return s.Editor.Me().Name }, func(v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		s.Editor.SetMe(model.Author{Name: v, Kind: model.AuthorHuman})
		s.Error(prefs.SetName(v))
	})
	d.port = giode.Input.Text("7700", theme.Field).Label("Port")
	d.port.SetText("7700")
	d.public = giode.Input.Checkbox("Let other computers connect (LAN or internet)")
	d.public.SetChecked(true)
	d.start = widgets.NewTextButton("Start sharing", "share", true, d.host)
	d.address = giode.Input.Text("Address, e.g. 192.168.1.20:7700 or https://design.example.com", theme.Field).Label("Session address")
	d.token = giode.Input.Text("Session token", theme.Field).Label("Session token")
	d.join = widgets.NewTextButton("Join", "users", true, d.joinSession)
	d.stop = widgets.NewTextButton("Stop", "close", false, func() { s.Collab.Stop() })
	d.copy = widgets.NewTextButton("Copy invite", "copy", true, func() {
		s.App.SetClipboard(d.invite())
		s.Notify("Invite copied: send it to the people and agents you work with")
	})
	d.copyMCP = widgets.NewTextButton("Copy agent setup", "robot", false, func() {
		s.App.SetClipboard(d.agentSetup())
		s.Notify("Agent setup copied")
	})
	d.scroll = giode.Scroll(d.body, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}})
	d.dialog = giode.Dialog(&d.open, d.content, panelStyles)
	return d
}

// Show opens the dialog.
func (d *Share) Show() { d.open = true }

// JoinNow joins a session right away (from the command line).
func (d *Share) JoinNow(address, token string) {
	d.address.SetText(address)
	d.token.SetText(token)
	d.joinSession()
}

func (d *Share) host() {
	port, err := strconv.Atoi(strings.TrimSpace(d.port.Text()))
	if err != nil || port <= 0 || port > 65535 {
		d.err = "The port must be a number from 1 to 65535."
		return
	}
	d.err = ""
	if err := d.s.Collab.Host(port, d.public.Checked(), collab.NewToken()); err != nil {
		d.err = err.Error()
	}
}

func (d *Share) joinSession() {
	addr, token := strings.TrimSpace(d.address.Text()), strings.TrimSpace(d.token.Text())
	if addr == "" {
		d.err = "Enter the session address the host gave you."
		return
	}
	d.err, d.busy = "", true
	app := d.s.App
	go func() {
		err := d.s.Collab.Join(addr, token)
		app.Post(func() {
			d.busy = false
			if err != nil {
				d.err = err.Error()
				return
			}
			d.s.Canvas.ZoomToFit()
			d.s.Notify("Joined the session")
		})
	}()
}

// addresses lists the URLs others can use to reach this computer.
func (d *Share) addresses() []string {
	srv := d.s.Collab.Server()
	if srv == nil {
		return nil
	}
	host, port, err := net.SplitHostPort(srv.Addr())
	if err != nil {
		return []string{srv.Addr()}
	}
	scheme := "http://"
	if srv.TLS() {
		scheme = "https://"
	}
	if host != "0.0.0.0" && host != "::" {
		return []string{scheme + srv.Addr()}
	}
	var out []string
	if ifaces, err := net.InterfaceAddrs(); err == nil {
		for _, a := range ifaces {
			if ipn, ok := a.(*net.IPNet); ok && !ipn.IP.IsLoopback() && ipn.IP.To4() != nil {
				out = append(out, scheme+net.JoinHostPort(ipn.IP.String(), port))
			}
		}
	}
	return append(out, scheme+net.JoinHostPort("127.0.0.1", port))
}

// invite is the text to send collaborators.
func (d *Share) invite() string {
	srv := d.s.Collab.Server()
	if srv == nil {
		return ""
	}
	addrs := d.addresses()
	return fmt.Sprintf("Join my Design Tool session for %q\n\nPeople: File ▸ Share… ▸ Join, address %s, token %s\n  or run: designtool join -token %s %s\n\n%s",
		d.s.Editor.Doc.Name, addrs[0], srv.Token(), srv.Token(), addrs[0], d.agentSetup())
}

// agentSetup tells an AI agent how to connect.
func (d *Share) agentSetup() string {
	srv := d.s.Collab.Server()
	if srv == nil {
		return ""
	}
	addr := d.addresses()[0]
	return fmt.Sprintf("AI agents (MCP): %s/mcp?name=Claude with header \"Authorization: Bearer %s\"\n  Claude Code: claude mcp add --transport http designtool %s/mcp?name=Claude --header \"Authorization: Bearer %s\"",
		addr, srv.Token(), addr, srv.Token())
}

func (d *Share) body() giode.Element {
	kids := []giode.Element{widgets.Labeled("Your name", d.name)}
	switch d.s.Collab.Mode() {
	case session.Hosting:
		kids = append(kids, d.hosting()...)
	case session.Joined:
		kids = append(kids, d.joined()...)
	default:
		kids = append(kids, d.solo()...)
	}
	if d.err != "" {
		kids = append(kids, giode.Text(d.err, giode.Styles{Color: "theme.danger", FontSize: theme.FontBody, LineHeight: 17}))
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: 14, Padding: giode.Inset{Right: 8}}, kids...)
}

func (d *Share) solo() []giode.Element {
	label := "Join"
	if d.busy {
		label = "Joining…"
	}
	d.join.SetLabel(label)
	return []giode.Element{
		card("Host this file",
			note("People join with the address and token; AI agents connect to the same address over MCP and work as teammates: they read comments, reply and edit."),
			widgets.Labeled("Port", giode.Box(giode.Styles{Width: 100}, d.port)),
			d.public,
			giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd}, d.start)),
		card("Join a session",
			d.address, d.token,
			note("Joining replaces the open file with the shared one; save a copy first if you need it."),
			giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd}, d.join)),
	}
}

func (d *Share) hosting() []giode.Element {
	srv := d.s.Collab.Server()
	if srv == nil {
		return nil
	}
	d.stop.SetLabel("Stop sharing")
	var addrs []giode.Element
	for _, a := range d.addresses() {
		addrs = append(addrs, giode.Text(a, giode.Styles{Color: "theme.text", FontSize: 12, FontFamily: "Go Mono"}).Selectable("share-addr-"+a))
	}
	return []giode.Element{
		card("Sharing this file",
			giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
				giode.Box(giode.Styles{Width: 8, Height: 8, BorderRadius: 4, Background: "theme.success"}),
				giode.Text("Live. Everyone with the token can edit.", theme.Body)),
			giode.Text("Addresses", theme.Small), giode.Stack(giode.Styles{Gap: 3}, addrs...),
			giode.Text("Token", theme.Small),
			giode.Text(srv.Token(), giode.Styles{Color: "theme.text", FontSize: 12, FontFamily: "Go Mono"}).Selectable("share-token"),
			note("Over the internet, put the port behind HTTPS (designtool serve takes -tls-cert and -tls-key) or a tunnel. Anyone with the token has full access."),
			giode.Row(giode.Styles{Width: -1, Gap: 6, Justify: giode.JustifyEnd}, d.stop, d.copyMCP, d.copy)),
		card("People and agents", widgets.PeopleList(d.s.Team.List(), d.s.Collab.MeID())),
	}
}

func (d *Share) joined() []giode.Element {
	st, err := d.s.Collab.Status()
	state := map[collab.Status]string{collab.Connected: "Connected", collab.Connecting: "Connecting…",
		collab.Reconnecting: "Reconnecting…", collab.Disconnected: "Disconnected"}[st]
	if state == "" {
		state = "Connecting…"
	}
	if err != nil && st != collab.Connected {
		state += " — " + err.Error()
	}
	d.stop.SetLabel("Leave")
	agentURL := ""
	if cl := d.s.Collab.Client(); cl != nil {
		agentURL = cl.MCPURL()
	}
	return []giode.Element{
		card("Joined session",
			giode.Text(state, theme.Body),
			note("Agents can join this session too, at "+agentURL+" with the same token."),
			giode.Row(giode.Styles{Width: -1, Justify: giode.JustifyEnd}, d.stop)),
		card("People and agents", widgets.PeopleList(d.s.Team.List(), d.s.Collab.MeID())),
	}
}

// card groups a section of the dialog.
func card(title string, kids ...giode.Element) giode.Element {
	return giode.Stack(giode.Styles{Width: -1, Gap: 10, Padding: giode.UniformInset(14), BorderRadius: 10, BorderWidth: 1, BorderColor: "theme.divider"},
		append([]giode.Element{giode.Text(title, theme.Title)}, kids...)...)
}

func (d *Share) content() giode.Element {
	return giode.Stack(giode.Styles{Width: 520, Height: 560, Gap: 12},
		header("Share and collaborate", d.close),
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, d.scroll))
}

// Layout draws the dialog while open.
func (d *Share) Layout(gtx giode.Context) giode.Dimensions { return d.dialog.Layout(gtx) }
