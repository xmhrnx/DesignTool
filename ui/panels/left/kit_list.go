package left

import (
	"fmt"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/scroll"

	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/internal/spec"
	"designtool/internal/wireframe"
	"designtool/ui/session"
)

// KitList offers device frames, wireframe blocks and screen templates.
type KitList struct {
	s      *session.Session
	scroll *scroll.Scroll
}

// NewKitList builds the list once.
func NewKitList(s *session.Session) *KitList {
	k := &KitList{s: s}
	k.scroll = giode.Scroll(k.content, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}})
	return k
}

func (k *KitList) content() giode.Element {
	kids := []giode.Element{heading("Templates")}
	for _, t := range wireframe.Templates() {
		tp := t
		kids = append(kids, assetTile("kit-template", tp.Key, "kit", tp.Name, "Whole screen", func() { k.insert(tp.Build()) }))
	}
	cat := ""
	for _, b := range wireframe.Blocks() {
		if b.Category != cat {
			cat = b.Category
			kids = append(kids, heading(cat))
		}
		bl := b
		kids = append(kids, assetTile("kit-block", bl.Key, "rect", bl.Name, "Wireframe block", func() { k.insert(bl.Build()) }))
	}
	group := ""
	for _, d := range wireframe.Devices {
		if d.Group != group {
			group = d.Group
			kids = append(kids, heading("Frames · "+group))
		}
		dv := d
		kids = append(kids, assetTile("kit-device", dv.Name, "frame", dv.Name, fmt.Sprintf("%d × %d", int(dv.Width), int(dv.Height)), func() { k.frame(dv) }))
	}
	return giode.Stack(giode.Styles{Width: -1, Padding: giode.SymmetricInset(6, 0)}, kids...)
}

// insert places a spec in the middle of the view, or inside the
// selected frame.
func (k *KitList) insert(s spec.Node) {
	e := k.s.Editor
	var parent *model.Node
	if sel := e.SelectedNodes(); len(sel) == 1 && sel[0].Type.IsFrameLike() && sel[0].Type != model.TypeInstance {
		parent = sel[0]
	}
	if parent == nil {
		at := k.s.Canvas.DocCenter()
		s.X, s.Y = float64(int(at.X)), float64(int(at.Y))
	}
	n, err := e.InsertSpec(parent, -1, s)
	if err != nil {
		k.s.Error(err)
		return
	}
	if parent == nil {
		e.MoveBy([]string{n.ID}, -float64(int(n.W/2)), -float64(int(n.H/2)))
	}
	e.Select(n.ID)
	k.s.Canvas.ZoomToSelection()
}

// frame adds an empty frame of a device size.
func (k *KitList) frame(d wireframe.Device) {
	e := k.s.Editor
	f := editor.NewNode(model.TypeFrame)
	at := k.s.Canvas.DocCenter()
	f.Name, f.W, f.H = d.Name, d.Width, d.Height
	f.X, f.Y = float64(int(at.X-d.Width/2)), float64(int(at.Y-d.Height/2))
	if _, err := e.Insert(nil, -1, f); err != nil {
		k.s.Error(err)
		return
	}
	e.Select(f.ID)
	k.s.Canvas.ZoomToSelection()
}

// Layout draws the list.
func (k *KitList) Layout(gtx giode.Context) giode.Dimensions { return k.scroll.Layout(gtx) }
