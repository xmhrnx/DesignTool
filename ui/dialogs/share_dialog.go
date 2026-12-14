package dialogs

import (
	"strconv"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"designtool/internal/collab"
	"designtool/internal/model"
	"designtool/internal/prefs"
	"designtool/ui/session"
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
	d.close = newCloseButton(func() { d.open = false })
	d.name = participantNameField(func() string { return s.Editor.Me().Name }, func(v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		s.Editor.SetMe(model.Author{Name: v, Kind: model.AuthorHuman})
		s.Error(prefs.SetName(v))
	})
	d.port = newPortField()
	d.port.SetText("7700")
	d.public = newPublicCheckbox()
	d.public.SetChecked(true)
	d.start = startSharingButton(d.host)
	d.address = newAddressField()
	d.token = newTokenField()
	d.join = joinSessionButton(d.joinSession)
	d.stop = stopSharingButton(s.Collab.Stop)
	d.copy = copyInviteButton(func() {
		s.App.SetClipboard(d.invite())
		s.Notify("Invite copied: send it to the people and agents you work with")
	})
	d.copyMCP = copySetupButton(func() {
		s.App.SetClipboard(d.agentSetup())
		s.Notify("Agent setup copied")
	})
	d.scroll = newDialogScroll(d.body)
	d.dialog = newDialog(&d.open, d.content)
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
	if d.busy {
		return
	}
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
	if d.busy {
		return
	}
	addr, token := strings.TrimSpace(d.address.Text()), strings.TrimSpace(d.token.Text())
	if addr == "" {
		d.err = "Enter the session address the host gave you."
		return
	}
	d.err, d.busy = "", true
	app := d.s.App
	name := d.s.Editor.Me().Name
	go func() {
		err := d.s.Collab.Join(addr, token, name)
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

func (d *Share) sessionCards() []giode.Element {
	switch d.s.Collab.Mode() {
	case session.Hosting:
		return d.hosting()
	case session.Joined:
		return d.joined()
	default:
		return d.solo()
	}
}

func (d *Share) solo() []giode.Element {
	label := "Join"
	if d.busy {
		label = "Joining…"
	}
	d.join.SetLabel(label)
	return []giode.Element{
		d.hostForm(),
		d.joinForm(),
	}
}

func (d *Share) hosting() []giode.Element {
	srv := d.s.Collab.Server()
	if srv == nil {
		return nil
	}
	d.stop.SetLabel("Stop sharing")
	var addrs []giode.Element
	for _, a := range addresses(srv) {
		addrs = append(addrs, d.addressLine(a))
	}
	return []giode.Element{
		d.hostingCard(addrs, srv),
		d.peopleCard(),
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
		d.joinedCard(state, agentURL),
		d.peopleCard(),
	}
}

// Layout draws the dialog while open.
func (d *Share) Layout(gtx giode.Context) giode.Dimensions { return d.dialog.Layout(gtx) }
