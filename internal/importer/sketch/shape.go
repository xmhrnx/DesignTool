package sketch

import (
	"strconv"

	"designtool/internal/geom"
	"designtool/internal/importer/sketch/curve"
	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// outlineTolerance is how far, as a fraction of the box, a Sketch
// polygon's points may be from the model's regular polygon for the
// layer to stay a POLYGON or STAR.
const outlineTolerance = 0.01

// rectRadii returns the corner radii of a rectangle: per point (top
// left, top right, bottom right, bottom left) when they differ, else
// one radius.
func rectRadii(l *wire.Layer) (float64, *[4]float64) {
	if len(l.Points) != 4 {
		return l.FixedRadius, nil
	}
	r := [4]float64{l.Points[0].CornerRadius, l.Points[1].CornerRadius, l.Points[2].CornerRadius, l.Points[3].CornerRadius}
	if r[0] == r[1] && r[1] == r[2] && r[2] == r[3] {
		if r[0] > 0 {
			return r[0], nil
		}
		return l.FixedRadius, nil
	}
	return 0, &r
}

// polygon keeps triangles, polygons and stars parametric when their
// points match the model's regular shape, and turns them into vectors
// of their points otherwise (Sketch stretches polygons to the box and
// lets their points be edited).
func (c *converter) polygon(n *model.Node, l *wire.Layer) {
	count := l.NumberOfPoints
	if l.Class == "triangle" {
		count = 3
	}
	box := geom.Rect{W: n.W, H: n.H}
	var regular geom.Path
	if n.Type == model.TypeStar {
		n.InnerRadius = l.Radius
		regular = geom.StarPath(box, count, l.Radius)
	} else {
		regular = geom.PolygonPath(box, count)
	}
	n.PointCount = count
	pts := c.outline(l)
	if count >= 3 && (len(pts) == 0 || sameOutline(pts, regular, outlineTolerance*max(n.W, n.H))) {
		return
	}
	n.Type, n.PointCount, n.InnerRadius = model.TypeVector, 0, 0
	n.PathData = pts.String()
	n.Data["sketchPointCount"] = strconv.Itoa(count)
}

// sameOutline reports whether two paths have the same segments with
// end points within tol of each other.
func sameOutline(a, b geom.Path, tol float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Kind != b[i].Kind {
			return false
		}
		if a[i].Kind != geom.SegClose && a[i].End().Dist(b[i].End()) > tol {
			return false
		}
	}
	return true
}

// outline returns the path of a shape layer in its own box.
func (c *converter) outline(l *wire.Layer) geom.Path {
	var w, h float64
	if l.Frame != nil {
		w, h = l.Frame.Width, l.Frame.Height
	}
	box := geom.Rect{W: w, H: h}
	switch l.Class {
	case "rectangle":
		r, radii := rectRadii(l)
		if radii != nil {
			return geom.RoundRectPath(box, *radii)
		}
		return geom.RoundRectPath(box, [4]float64{r, r, r, r})
	case "oval":
		return geom.EllipsePath(box)
	case "shapeGroup":
		return c.compound(l)
	}
	if len(l.Points) == 0 {
		c.count("%d shapes had no points and were left empty")
		return nil
	}
	p, err := curve.Build(l.Points, l.IsClosed, w, h)
	if err != nil {
		c.warnf("shape %q: %v; left empty", l.Name, err)
		return nil
	}
	return p
}
