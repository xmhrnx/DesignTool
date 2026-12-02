package inspector

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/segmented"

	"designtool/internal/model"
	"designtool/ui/widgets"
)

// connectorSection sets how a connector is routed and its arrowheads.
type connectorSection struct {
	c      ctx
	route  *segmented.Control
	arrows *segmented.Control
}

func newConnectorSection(c ctx) *connectorSection {
	s := &connectorSection{c: c}
	s.route = giode.Input.Segmented("Straight", "Elbow").OnChange(func(i int) {
		s.set("Connector route", func(k *model.Connector) { k.Elbow = i == 1 })
	})
	s.arrows = giode.Input.Segmented("None", "End", "Both").OnChange(func(i int) {
		s.set("Connector arrows", func(k *model.Connector) { k.EndArrow, k.StartArrow = i > 0, i == 2 })
	})
	for _, sc := range []*segmented.Control{s.route, s.arrows} {
		sc.Styles(giode.Styles{Width: -1, FontSize: 12})
	}
	return s
}

func (s *connectorSection) set(label string, fn func(*model.Connector)) {
	s.c.all(label, func(n *model.Node) {
		if n.Connector != nil {
			fn(n.Connector)
		}
	}, "connector")
}

func (s *connectorSection) view() giode.Element {
	n := s.c.first()
	if n == nil || n.Connector == nil {
		return nil
	}
	k := n.Connector
	route, arrows := 0, 0
	if k.Elbow {
		route = 1
	}
	if k.EndArrow {
		arrows = 1
		if k.StartArrow {
			arrows = 2
		}
	}
	if s.route.Selected() != route {
		s.route.SetSelected(route)
	}
	if s.arrows.Selected() != arrows {
		s.arrows.SetSelected(arrows)
	}
	return widgets.Section("Connector", nil, s.route, s.arrows)
}
