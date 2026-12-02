// Package right is the right side panel: the Design inspector, the
// Prototype interactions and the Code view.
package right

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/scroll"

	"designtool/internal/model"
	"designtool/ui/session"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// PrototypeTab edits the interactions of the selected layer.
type PrototypeTab struct {
	s      *session.Session
	scroll *scroll.Scroll
	add    *widgets.IconButton
	flow   *widgets.IconButton
}

var (
	triggerLabels = []string{"On click", "On hover", "On press", "On drag", "After delay"}
	triggerValues = []string{string(model.TriggerClick), string(model.TriggerHover), string(model.TriggerPress), string(model.TriggerDrag), string(model.TriggerAfterDelay)}
	actionLabels  = []string{"Navigate to", "Open overlay", "Back", "Close overlay", "Open link"}
	actionValues  = []string{string(model.ActionNavigate), string(model.ActionOverlay), string(model.ActionBack), string(model.ActionClose), string(model.ActionURL)}
	transLabels   = []string{"Instant", "Dissolve", "Slide in", "Push", "Smart animate"}
	transValues   = []string{string(model.TransitionInstant), string(model.TransitionDissolve), string(model.TransitionSlideIn), string(model.TransitionPush), string(model.TransitionSmart)}
)

// NewPrototypeTab builds the tab once.
func NewPrototypeTab(s *session.Session) *PrototypeTab {
	p := &PrototypeTab{s: s}
	p.add = widgets.NewIconButton("plus", "Add interaction", func() {
		s.Editor.UpdateSelection("Add interaction", func(n *model.Node) {
			n.Interactions = append(n.Interactions, model.Interaction{Trigger: model.TriggerClick, Action: model.ActionNavigate,
				Transition: model.TransitionDissolve, DurationMs: 300})
		}, "interactions")
	}).Size(24)
	p.flow = widgets.NewIconButton("play", "Start a flow here", p.toggleFlow).Size(24).Active(func() bool {
		sel := s.Editor.SelectedNodes()
		return len(sel) == 1 && isFlowStart(s.Editor.Page(), sel[0].ID)
	})
	p.scroll = giode.Scroll(p.content, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}})
	return p
}

func isFlowStart(p *model.Page, id string) bool {
	for _, f := range p.FlowStarts {
		if f.NodeID == id {
			return true
		}
	}
	return false
}

// toggleFlow marks the selected top-level frame as a flow start.
func (p *PrototypeTab) toggleFlow() {
	e := p.s.Editor
	sel := e.SelectedNodes()
	if len(sel) != 1 || sel[0].Parent() != nil {
		p.s.Notify("Select a top-level frame to start a flow")
		return
	}
	n := sel[0]
	pg := e.Page()
	e.Do("Flow start", func() {
		e.Update(n.ID, func(*model.Node) {})
		var out []model.FlowStart
		found := false
		for _, f := range pg.FlowStarts {
			if f.NodeID == n.ID {
				found = true
				continue
			}
			out = append(out, f)
		}
		if !found {
			out = append(out, model.FlowStart{NodeID: n.ID, Name: "Flow " + n.Name})
		}
		e.SetFlowStarts(pg.ID, out)
	})
}

// destinations lists top-level frames to navigate to.
func (p *PrototypeTab) destinations() (labels, values []string) {
	labels, values = []string{"—"}, []string{""}
	for _, n := range p.s.Editor.Page().Children {
		if n.Type.IsFrameLike() {
			labels = append(labels, n.Name)
			values = append(values, n.ID)
		}
	}
	return labels, values
}

func (p *PrototypeTab) edit(i int, fn func(*model.Interaction)) {
	p.s.Editor.UpdateSelection("Interaction", func(n *model.Node) {
		if i < len(n.Interactions) {
			list := append([]model.Interaction(nil), n.Interactions...)
			fn(&list[i])
			n.Interactions = list
		}
	}, "interactions")
}

func (p *PrototypeTab) get(i int) model.Interaction {
	if sel := p.s.Editor.SelectedNodes(); len(sel) > 0 && i < len(sel[0].Interactions) {
		return sel[0].Interactions[i]
	}
	return model.Interaction{}
}

func (p *PrototypeTab) row(i int) giode.Element {
	dl, dv := p.destinations()
	sel := func(scope string, labels, values []string, get func(model.Interaction) string, set func(*model.Interaction, string)) giode.Element {
		return giode.Keyed(scope, scope+joinKeys(i, values), func() *widgets.SelectField {
			return widgets.NewSelectField(labels, values, func() string { return get(p.get(i)) },
				func(v string) { p.edit(i, func(x *model.Interaction) { set(x, v) }) })
		})
	}
	remove := giode.Keyed("proto-remove", i, func() *widgets.IconButton {
		return widgets.NewIconButton("minus", "Remove interaction", func() {
			p.s.Editor.UpdateSelection("Remove interaction", func(n *model.Node) {
				if i < len(n.Interactions) {
					n.Interactions = append(append([]model.Interaction(nil), n.Interactions[:i]...), n.Interactions[i+1:]...)
				}
			}, "interactions")
		}).Size(22)
	})
	return giode.Stack(giode.Styles{Width: -1, Gap: 6, Padding: giode.SymmetricInset(0, 6)},
		giode.Row(giode.Styles{Width: -1, Gap: 6, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1, Width: -1}, sel("proto-trigger", triggerLabels, triggerValues,
				func(x model.Interaction) string { return string(x.Trigger) },
				func(x *model.Interaction, v string) { x.Trigger = model.Trigger(v) })),
			remove),
		widgets.Labeled("Action", sel("proto-action", actionLabels, actionValues,
			func(x model.Interaction) string { return string(x.Action) },
			func(x *model.Interaction, v string) { x.Action = model.ActionKind(v) })),
		widgets.Labeled("Destination", sel("proto-dest", dl, dv,
			func(x model.Interaction) string { return x.DestinationID },
			func(x *model.Interaction, v string) { x.DestinationID = v })),
		widgets.Labeled("Animation", sel("proto-trans", transLabels, transValues,
			func(x model.Interaction) string { return string(x.Transition) },
			func(x *model.Interaction, v string) { x.Transition = model.TransitionKind(v) })),
	)
}

func (p *PrototypeTab) content() giode.Element {
	sel := p.s.Editor.SelectedNodes()
	if len(sel) == 0 {
		return widgets.Empty("Select a layer to add interactions: what a click, hover or delay does in a prototype.")
	}
	var rows []giode.Element
	for i := range sel[0].Interactions {
		rows = append(rows, p.row(i))
	}
	if len(rows) == 0 {
		rows = append(rows, giode.Text("No interactions yet.", theme.Subtle))
	}
	return widgets.Section("Interactions", []giode.Element{p.flow, p.add}, rows...)
}

// Layout draws the tab.
func (p *PrototypeTab) Layout(gtx giode.Context) giode.Dimensions { return p.scroll.Layout(gtx) }

func joinKeys(i int, values []string) string {
	s := string(rune('0' + i%10))
	for _, v := range values {
		s += "|" + v
	}
	return s
}
