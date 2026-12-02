package left

import (
	"fmt"
	"strings"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/input"
	"github.com/xmhrnx/giode/ui/components/scroll"

	"designtool/internal/model"
	"designtool/ui/session"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// AssetsList shows the document's components (click to place an
// instance) and shared styles (click to apply to the selection).
type AssetsList struct {
	s      *session.Session
	search *input.Input
	scroll *scroll.Scroll
}

// NewAssetsList builds the list once.
func NewAssetsList(s *session.Session) *AssetsList {
	a := &AssetsList{s: s}
	st := theme.Field
	a.search = giode.Input.Text("Search assets", st).Label("Search assets")
	a.scroll = giode.Scroll(a.content, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}})
	return a
}

func (a *AssetsList) content() giode.Element {
	q := strings.ToLower(strings.TrimSpace(a.search.Text()))
	e := a.s.Editor
	var kids []giode.Element
	comps := e.Doc.Components()
	kids = append(kids, heading(fmt.Sprintf("Components · %d", len(comps))))
	shown := 0
	for _, c := range comps {
		if q != "" && !strings.Contains(strings.ToLower(c.Name), q) {
			continue
		}
		id := c.ID
		hint := fmt.Sprintf("%d × %d", int(c.W), int(c.H))
		if n := len(e.Doc.Instances(id)); n > 0 {
			hint += fmt.Sprintf(" · %d in use", n)
		}
		kids = append(kids, assetTile("asset-comp", id, "component", c.Name, hint, func() { a.place(id) }))
		shown++
	}
	if shown == 0 {
		kids = append(kids, widgets.Empty("Select a frame and press "+giode.FormatShortcut("Mod+Alt+K")+" to make a component."))
	}
	kids = append(kids, heading(fmt.Sprintf("Styles · %d", len(e.Doc.Styles))))
	for _, st := range e.Doc.Styles {
		if q != "" && !strings.Contains(strings.ToLower(st.Name), q) {
			continue
		}
		id := st.ID
		kids = append(kids, assetTile("asset-style", id, styleIcon(st), st.Name, strings.ToLower(string(st.Type))+" style · click to apply", func() {
			a.s.Error(e.ApplyStyle(id, e.Selection()...))
		}))
	}
	return giode.Stack(giode.Styles{Width: -1, Padding: giode.SymmetricInset(6, 0)}, kids...)
}

func styleIcon(st *model.Style) string {
	switch st.Type {
	case model.StyleText:
		return "text"
	case model.StyleEffect:
		return "shadow"
	}
	return "fill"
}

// place drops an instance in the middle of the view.
func (a *AssetsList) place(compID string) {
	e := a.s.Editor
	c := e.Node(compID)
	if c == nil {
		return
	}
	at := a.s.Canvas.DocCenter()
	inst, err := e.CreateInstance(compID, nil, float64(int(at.X-c.W/2)), float64(int(at.Y-c.H/2)))
	if err != nil {
		a.s.Error(err)
		return
	}
	e.Select(inst.ID)
}

// Layout draws the list.
func (a *AssetsList) Layout(gtx giode.Context) giode.Dimensions {
	return giode.Stack(giode.Styles{Width: -1, Height: -1},
		giode.Box(giode.Styles{Width: -1, Padding: giode.SymmetricInset(10, 8)}, a.search),
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, a.scroll),
	).Layout(gtx)
}
