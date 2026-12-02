package inspector

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/scroll"

	"designtool/ui/commands"
	"designtool/ui/session"
)

// Inspector is the Design tab.
type Inspector struct {
	c          ctx
	scroll     *scroll.Scroll
	page       *pageSection
	align      *alignSection
	transform  *transformSection
	layout     *layoutSection
	connector  *connectorSection
	sizing     *sizingSection
	instance   *instanceSection
	component  *componentSection
	appearance *appearanceSection
	text       *textSection
	fill       *fillSection
	stroke     *strokeSection
	effects    *effectsSection
	grids      *gridsSection
	bindings   *bindingsSection
	export     *exportSection
}

// Hooks are the dialogs the inspector opens.
type Hooks struct {
	ShowVariables func()
	Export        func()
}

// New builds the inspector once.
func New(s *session.Session, reg *commands.Registry, h Hooks) *Inspector {
	c := ctx{s: s}
	in := &Inspector{
		c: c, page: newPageSection(c, h.ShowVariables), align: newAlignSection(reg),
		transform: newTransformSection(c), layout: newLayoutSection(c), connector: newConnectorSection(c), sizing: newSizingSection(c),
		instance: newInstanceSection(c), component: newComponentSection(c), appearance: newAppearanceSection(c),
		text: newTextSection(c), fill: newFillSection(c), stroke: newStrokeSection(c), effects: newEffectsSection(c),
		bindings: newBindingsSection(c), grids: newGridsSection(c), export: newExportSection(h.Export),
	}
	in.scroll = giode.Scroll(in.content, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}})
	return in
}

func (in *Inspector) content() giode.Element {
	if in.c.first() == nil {
		return in.page.view()
	}
	var kids []giode.Element
	for _, el := range []giode.Element{
		in.align.view(), in.instance.view(), in.component.view(), in.transform.view(), in.connector.view(), in.layout.view(),
		in.sizing.view(), in.appearance.view(), in.text.view(), in.fill.view(), in.stroke.view(),
		in.effects.view(), in.grids.view(), in.bindings.view(), in.export.view(),
	} {
		if el != nil {
			kids = append(kids, el)
		}
	}
	return giode.Stack(giode.Styles{Width: -1}, kids...)
}

// Layout draws the inspector.
func (in *Inspector) Layout(gtx giode.Context) giode.Dimensions { return in.scroll.Layout(gtx) }
