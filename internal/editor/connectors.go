package editor

import (
	"fmt"
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// connectorGap keeps connector ends just off the layers they join.
const connectorGap = 4

// AddConnector joins two ends with a new connector on the current page.
func (e *Editor) AddConnector(start, end model.ConnectorEnd, elbow bool) (*model.Node, error) {
	for _, id := range []string{start.NodeID, end.NodeID} {
		if id != "" && e.Doc.Node(id) == nil {
			return nil, fmt.Errorf("no layer %q", id)
		}
	}
	e.Begin("Connect")
	defer e.Commit()
	n := NewNode(model.TypeVector)
	n.Name = "Connector"
	n.Strokes = []model.Paint{model.SolidHex("#5b5b66")}
	n.Stroke = model.Stroke{Weight: 2, Align: model.StrokeCenter, Cap: model.CapRound, Join: model.JoinRound}
	n.Connector = &model.Connector{Start: start, End: end, Elbow: elbow, EndArrow: true}
	e.route(n)
	if _, err := e.Insert(nil, -1, n); err != nil {
		return nil, err
	}
	e.Select(n.ID)
	return n, nil
}

// SetConnectorEnd moves one end of a connector (end: false for the start).
func (e *Editor) SetConnectorEnd(id string, atEnd bool, to model.ConnectorEnd) {
	e.Update(id, func(n *model.Node) {
		if n.Connector == nil {
			return
		}
		if atEnd {
			n.Connector.End = to
		} else {
			n.Connector.Start = to
		}
		e.route(n)
	}, "connector")
}

// routeConnectors re-routes the connectors on the pages being edited, so
// they follow the layers they join.
func (e *Editor) routeConnectors() {
	for _, p := range e.Doc.Pages {
		model.WalkAll(p.Children, func(n *model.Node) bool {
			if n.Connector != nil {
				e.reroute(n)
			}
			return n.Type.IsContainer()
		})
	}
}

// reroute updates a connector whose route changed.
func (e *Editor) reroute(n *model.Node) {
	probe := n.CloneShallow()
	probe.SetParent(n.Parent())
	moved := e.route(probe)
	if moved || probe.PathData != n.PathData || probe.X != n.X || probe.Y != n.Y || probe.W != n.W || probe.H != n.H {
		e.touch(n)
		n.PathData, n.X, n.Y, n.W, n.H, n.Rotation = probe.PathData, probe.X, probe.Y, probe.W, probe.H, 0
		n.Connector = probe.Connector
	}
}

// route computes a connector's path and box from its ends. A free end
// follows the layer when the layer itself was moved; it reports whether
// that happened.
func (e *Editor) route(n *model.Node) bool {
	c := n.Connector
	toParent, toPage := geom.Identity, geom.Identity
	if p := n.Parent(); p != nil {
		toPage = p.WorldTransform()
		toParent = toPage.Invert()
	}
	// The layer was dragged: move its free ends with it.
	moved := false
	if o := c.Origin; o != nil && (o.X != n.X || o.Y != n.Y) {
		d := toPage.Apply(geom.Vec{X: n.X, Y: n.Y}).Sub(toPage.Apply(*o))
		if c.Start.NodeID == "" || e.Doc.Node(c.Start.NodeID) == nil {
			c.Start.At = c.Start.At.Add(d)
		}
		if c.End.NodeID == "" || e.Doc.Node(c.End.NodeID) == nil {
			c.End.At = c.End.At.Add(d)
		}
		moved = true
	}
	a, ra := e.endBox(c.Start)
	b, rb := e.endBox(c.End)
	var pts []geom.Vec
	if c.Elbow {
		pts = elbowRoute(a, b, ra, rb)
	} else {
		pa, pb := a, b
		if ra != nil {
			pa = edgePoint(*ra, b, connectorGap)
		}
		if rb != nil {
			pb = edgePoint(*rb, a, connectorGap)
		}
		pts = []geom.Vec{pa, pb}
	}
	c.Start.At, c.End.At = pts[0], pts[len(pts)-1]
	path := polyline(pts)
	if c.EndArrow {
		path = append(path, arrowHead(pts[len(pts)-2], pts[len(pts)-1])...)
	}
	if c.StartArrow {
		path = append(path, arrowHead(pts[1], pts[0])...)
	}
	local := path.Transform(toParent)
	box := local.TightBounds()
	n.X, n.Y, n.W, n.H, n.Rotation = box.X, box.Y, math.Max(box.W, 1), math.Max(box.H, 1), 0
	n.PathData = local.Transform(geom.Translate(-box.X, -box.Y)).String()
	c.Origin = &geom.Vec{X: n.X, Y: n.Y}
	return moved
}

// endBox is an end's point and, when attached, its layer's page box.
func (e *Editor) endBox(end model.ConnectorEnd) (geom.Vec, *geom.Rect) {
	if end.NodeID == "" {
		return end.At, nil
	}
	t := e.Doc.Node(end.NodeID)
	if t == nil || t.Hidden {
		return end.At, nil
	}
	r := t.WorldTransform().BoundsOf(geom.Rect{W: t.W, H: t.H})
	return r.Center(), &r
}

// edgePoint is where the line from r's center toward to leaves r, plus gap.
func edgePoint(r geom.Rect, to geom.Vec, gap float64) geom.Vec {
	c := r.Center()
	d := to.Sub(c)
	if d.X == 0 && d.Y == 0 {
		return c
	}
	sx, sy := math.Inf(1), math.Inf(1)
	if d.X != 0 {
		sx = (r.W/2 + gap) / math.Abs(d.X)
	}
	if d.Y != 0 {
		sy = (r.H/2 + gap) / math.Abs(d.Y)
	}
	s := math.Min(math.Min(sx, sy), 1)
	return c.Add(d.Mul(s))
}

// elbowRoute leaves and enters the boxes on the sides facing each other.
func elbowRoute(a, b geom.Vec, ra, rb *geom.Rect) []geom.Vec {
	d := b.Sub(a)
	if math.Abs(d.X) >= math.Abs(d.Y) {
		sx := math.Copysign(1, d.X)
		if ra != nil {
			a.X += sx * (ra.W/2 + connectorGap)
		}
		if rb != nil {
			b.X -= sx * (rb.W/2 + connectorGap)
		}
		mid := (a.X + b.X) / 2
		return dedupe([]geom.Vec{a, {X: mid, Y: a.Y}, {X: mid, Y: b.Y}, b})
	}
	sy := math.Copysign(1, d.Y)
	if ra != nil {
		a.Y += sy * (ra.H/2 + connectorGap)
	}
	if rb != nil {
		b.Y -= sy * (rb.H/2 + connectorGap)
	}
	mid := (a.Y + b.Y) / 2
	return dedupe([]geom.Vec{a, {X: a.X, Y: mid}, {X: b.X, Y: mid}, b})
}

func dedupe(pts []geom.Vec) []geom.Vec {
	out := pts[:1]
	for _, p := range pts[1:] {
		if p != out[len(out)-1] {
			out = append(out, p)
		}
	}
	if len(out) == 1 {
		out = append(out, out[0])
	}
	return out
}

func polyline(pts []geom.Vec) geom.Path {
	p := geom.Path{{Kind: geom.SegMove, Pts: [3]geom.Vec{pts[0]}}}
	for _, q := range pts[1:] {
		p = append(p, geom.Segment{Kind: geom.SegLine, Pts: [3]geom.Vec{q}})
	}
	return p
}

// arrowHead is an open "V" at tip pointing away from from.
func arrowHead(from, tip geom.Vec) geom.Path {
	d := tip.Sub(from)
	l := math.Hypot(d.X, d.Y)
	if l == 0 {
		return nil
	}
	u := d.Mul(1 / l)
	const size, spread = 10.0, 0.5
	back := tip.Sub(u.Mul(size))
	n := geom.Vec{X: -u.Y, Y: u.X}.Mul(size * spread)
	return geom.Path{
		{Kind: geom.SegMove, Pts: [3]geom.Vec{back.Add(n)}},
		{Kind: geom.SegLine, Pts: [3]geom.Vec{tip}},
		{Kind: geom.SegLine, Pts: [3]geom.Vec{back.Sub(n)}},
	}
}
