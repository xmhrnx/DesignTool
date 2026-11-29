package agent

import (
	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/model"
)

type stickyArgs struct {
	Text  string  `json:"text"`
	X     float64 `json:"x" description:"center, page coordinates"`
	Y     float64 `json:"y" description:"center, page coordinates"`
	Color string  `json:"color,omitempty" description:"yellow, orange, pink, purple, blue, green, gray or a hex color"`
}

type connectArgs struct {
	From       string      `json:"from,omitempty" description:"layer ID the connector starts at"`
	To         string      `json:"to,omitempty" description:"layer ID the connector ends at"`
	FromPoint  *[2]float64 `json:"fromPoint,omitempty" description:"[x,y] start point when not attached to a layer"`
	ToPoint    *[2]float64 `json:"toPoint,omitempty" description:"[x,y] end point when not attached to a layer"`
	Elbow      bool        `json:"elbow,omitempty" description:"right-angled route instead of a straight line"`
	StartArrow bool        `json:"startArrow,omitempty"`
	NoEndArrow bool        `json:"noEndArrow,omitempty" description:"no arrowhead at the end"`
	Label      string      `json:"label,omitempty" description:"layer name, e.g. what the link means"`
}

func (t *tools) boardTools() {
	add(t, "add_sticky", "Adds a sticky note (for whiteboarding, notes and feedback on the canvas).",
		func(e *editor.Editor, in stickyArgs) (any, error) {
			n, label, err := e.AddSticky(in.Text, geom.Vec{X: in.X, Y: in.Y}, in.Color)
			if err != nil {
				return nil, err
			}
			return map[string]string{"id": n.ID, "textId": label.ID}, nil
		})
	add(t, "connect", "Draws a connector between two layers (or points) that follows them when they move.",
		func(e *editor.Editor, in connectArgs) (any, error) {
			end := func(id string, pt *[2]float64) model.ConnectorEnd {
				if pt != nil {
					return model.ConnectorEnd{NodeID: id, At: geom.Vec{X: pt[0], Y: pt[1]}}
				}
				return model.ConnectorEnd{NodeID: id}
			}
			e.Begin("Connect")
			defer e.Commit()
			n, err := e.AddConnector(end(in.From, in.FromPoint), end(in.To, in.ToPoint), in.Elbow)
			if err != nil {
				return nil, err
			}
			if in.StartArrow || in.NoEndArrow || in.Label != "" {
				e.Update(n.ID, func(n *model.Node) {
					n.Connector.StartArrow, n.Connector.EndArrow = in.StartArrow, !in.NoEndArrow
					if in.Label != "" {
						n.Name = in.Label
					}
				}, "connector")
			}
			return map[string]string{"id": n.ID}, nil
		})
}
