package pathedit

import "designtool/internal/geom"

// Ref points at an anchor: contour and anchor index.
type Ref struct {
	Contour int
	Anchor  int
}

// Part is what of an anchor is grabbed.
type Part int

// Grabbable parts.
const (
	PartAnchor Part = iota
	PartIn
	PartOut
)

// Get returns the anchor ref points at.
func Get(cs []Contour, r Ref) *Anchor { return &cs[r.Contour].Anchors[r.Anchor] }

// Move drags part of an anchor to p. Moving the anchor carries its
// handles; moving a handle mirrors the other one unless free is set.
func Move(cs []Contour, r Ref, part Part, p geom.Vec, free bool) {
	a := Get(cs, r)
	switch part {
	case PartAnchor:
		d := p.Sub(a.At)
		a.At = p
		a.In, a.Out = a.In.Add(d), a.Out.Add(d)
	case PartOut:
		a.Out, a.HasOut = p, true
		if !free {
			a.In, a.HasIn = a.At.Mul(2).Sub(p), true
		}
	case PartIn:
		a.In, a.HasIn = p, true
		if !free {
			a.Out, a.HasOut = a.At.Mul(2).Sub(p), true
		}
	}
}

// Delete removes an anchor; a contour left with one anchor goes away.
func Delete(cs []Contour, r Ref) []Contour {
	c := &cs[r.Contour]
	c.Anchors = append(c.Anchors[:r.Anchor], c.Anchors[r.Anchor+1:]...)
	if len(c.Anchors) < 2 {
		return append(cs[:r.Contour], cs[r.Contour+1:]...)
	}
	return cs
}

// ToggleSmooth makes a corner smooth (handles a third of the way to the
// neighbors) or a smooth point a corner.
func ToggleSmooth(cs []Contour, r Ref) {
	c := cs[r.Contour]
	a := Get(cs, r)
	if a.HasIn || a.HasOut {
		a.HasIn, a.HasOut = false, false
		return
	}
	n := len(c.Anchors)
	prev, next := c.Anchors[(r.Anchor-1+n)%n].At, c.Anchors[(r.Anchor+1)%n].At
	dir := next.Sub(prev).Mul(1.0 / 6)
	a.Mirror(a.At.Add(dir))
}

// Transform maps every point of the contours.
func Transform(cs []Contour, m geom.Affine) {
	for i := range cs {
		for j := range cs[i].Anchors {
			a := &cs[i].Anchors[j]
			a.At, a.In, a.Out = m.Apply(a.At), m.Apply(a.In), m.Apply(a.Out)
		}
	}
}
