package curve

import "designtool/internal/geom"

// vertex is a curve point decoded into box coordinates.
type vertex struct {
	at       geom.Vec
	from, to geom.Vec // outgoing and incoming control points
	hasFrom  bool
	hasTo    bool
}
