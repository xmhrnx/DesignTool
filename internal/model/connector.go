package model

import "designtool/internal/geom"

// Connector makes a vector layer a line between two layers (or points)
// that follows them when they move. The editor rewrites the layer's path
// and box from it.
type Connector struct {
	Start ConnectorEnd `json:"start"`
	End   ConnectorEnd `json:"end"`
	// Elbow routes with horizontal and vertical segments instead of a
	// straight line.
	Elbow bool `json:"elbow,omitempty"`
	// StartArrow and EndArrow draw arrowheads.
	StartArrow bool `json:"startArrow,omitempty"`
	EndArrow   bool `json:"endArrow,omitempty"`
	// Origin is the layer's position when it was last routed, so moving
	// the layer itself moves its free ends.
	Origin *geom.Vec `json:"origin,omitempty"`
}

// IsSticky reports whether n is a sticky note.
func (n *Node) IsSticky() bool { return n.Data["kind"] == "sticky" }

// ConnectorEnd is where a connector ends: on a layer when NodeID is
// set, else at At (page coordinates). At also keeps the last attached
// point, so a connector whose layer is deleted stays where it was.
type ConnectorEnd struct {
	NodeID string   `json:"nodeId,omitempty"`
	At     geom.Vec `json:"at"`
}
