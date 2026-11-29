package boolean

import (
	"math"
	"testing"

	"designtool/internal/geom"
)

// stats summarizes a result path.
type stats struct {
	area     float64 // sum of signed contour areas
	contours int
	holes    int // contours with negative area
	points   int // vertices over all contours
}

func rect(x, y, w, h float64) geom.Path { return geom.RoundRectPath(geom.R(x, y, w, h), [4]float64{}) }

func circle(cx, cy, r float64) geom.Path {
	return geom.EllipsePath(geom.R(cx-r, cy-r, 2*r, 2*r))
}

func nz(paths ...geom.Path) []Shape {
	out := make([]Shape, len(paths))
	for i, p := range paths {
		out[i] = Shape{Path: p, Rule: NonZero}
	}
	return out
}

// ringArea is the signed shoelace area of a ring that repeats its first
// point at the end.
func ringArea(r []geom.Vec) float64 {
	s := 0.0
	for i := 0; i+1 < len(r); i++ {
		s += r[i].X*r[i+1].Y - r[i+1].X*r[i].Y
	}
	return s / 2
}

func measure(t *testing.T, p geom.Path) stats {
	t.Helper()
	var s stats
	for _, seg := range p {
		if seg.Kind == geom.SegQuad || seg.Kind == geom.SegCubic {
			t.Fatalf("result has a curve segment: %v", p)
		}
	}
	for _, r := range geom.Flatten(p, 0.1) {
		if r[0] != r[len(r)-1] {
			t.Fatalf("result has an open contour: %v", r)
		}
		a := ringArea(r)
		s.area += a
		s.contours++
		s.points += len(r) - 1
		if a < 0 {
			s.holes++
		}
	}
	return s
}

func mustApply(t *testing.T, op Op, shapes []Shape) geom.Path {
	t.Helper()
	p, err := Apply(op, shapes, 0)
	if err != nil {
		t.Fatalf("Apply(%v): %v", op, err)
	}
	return p
}

// winding is the winding number of p around the implicitly closed rings.
func winding(rings [][]geom.Vec, p geom.Vec) int {
	w := 0
	for _, r := range rings {
		for i := range r {
			a, b := r[i], r[(i+1)%len(r)]
			if a.Y <= p.Y {
				if b.Y > p.Y && (b.X-a.X)*(p.Y-a.Y)-(p.X-a.X)*(b.Y-a.Y) > 0 {
					w++
				}
			} else if b.Y <= p.Y && (b.X-a.X)*(p.Y-a.Y)-(p.X-a.X)*(b.Y-a.Y) < 0 {
				w--
			}
		}
	}
	return w
}

// oracle samples op over shapes on a pixel grid; it is the reference the
// polygon results are compared with.
type oracle struct {
	op     Op
	rules  []FillRule
	shapes [][][]geom.Vec
}

func newOracle(op Op, shapes []Shape) oracle {
	o := oracle{op: op}
	for _, s := range shapes {
		o.rules = append(o.rules, s.Rule)
		o.shapes = append(o.shapes, geom.Flatten(s.Path, 0.01))
	}
	return o
}

func (o oracle) inside(p geom.Vec) bool {
	w := make([]int32, len(o.shapes))
	for i, rings := range o.shapes {
		w[i] = int32(winding(rings, p))
	}
	return evaluator{op: o.op, rules: o.rules}.inside(w)
}

// compareRaster samples the cell centers of an n×n grid over box and
// returns the expected area and the fraction of cells where the result,
// filled with the nonzero rule, disagrees with the oracle.
func compareRaster(o oracle, result geom.Path, box geom.Rect, n int) (expected, mismatch float64) {
	res := geom.Flatten(result, 0.1)
	cw, ch := box.W/float64(n), box.H/float64(n)
	bad, in := 0, 0
	for i := range n {
		for j := range n {
			p := geom.V(box.X+(float64(i)+0.5)*cw, box.Y+(float64(j)+0.5)*ch)
			want := o.inside(p)
			if want {
				in++
			}
			if want != (winding(res, p) != 0) {
				bad++
			}
		}
	}
	return float64(in) * cw * ch, float64(bad) / float64(n*n)
}

func near(got, want, tol float64) bool { return math.Abs(got-want) <= tol }
