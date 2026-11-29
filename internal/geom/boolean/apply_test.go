package boolean

import (
	"math"
	"testing"

	"designtool/internal/geom"
)

func TestApplyRectangles(t *testing.T) {
	a, b := rect(0, 0, 10, 10), rect(5, 5, 10, 10)
	inner := rect(25, 25, 50, 50)
	big := rect(0, 0, 100, 100)
	tests := []struct {
		name            string
		op              Op
		shapes          []geom.Path
		area            float64
		contours, holes int
	}{
		{"overlap union", Union, []geom.Path{a, b}, 175, 1, 0},
		{"overlap intersect", Intersect, []geom.Path{a, b}, 25, 1, 0},
		{"overlap subtract", Subtract, []geom.Path{a, b}, 75, 1, 0},
		{"overlap exclude", Exclude, []geom.Path{a, b}, 150, 2, 0},
		{"disjoint union", Union, []geom.Path{a, rect(20, 0, 10, 10)}, 200, 2, 0},
		{"disjoint intersect", Intersect, []geom.Path{a, rect(20, 0, 10, 10)}, 0, 0, 0},
		{"disjoint subtract", Subtract, []geom.Path{a, rect(20, 0, 10, 10)}, 100, 1, 0},
		{"disjoint exclude", Exclude, []geom.Path{a, rect(20, 0, 10, 10)}, 200, 2, 0},
		{"inside union", Union, []geom.Path{big, inner}, 10000, 1, 0},
		{"inside intersect", Intersect, []geom.Path{big, inner}, 2500, 1, 0},
		{"inside subtract", Subtract, []geom.Path{big, inner}, 7500, 2, 1},
		{"inside exclude", Exclude, []geom.Path{big, inner}, 7500, 2, 1},
		{"inner minus outer", Subtract, []geom.Path{inner, big}, 0, 0, 0},
		{"three way union", Union, []geom.Path{a, b, rect(12, 0, 5, 5)}, 200, 1, 0},
		{"three way intersect", Intersect, []geom.Path{a, b, rect(6, 6, 2, 2)}, 4, 1, 0},
		{"subtract two", Subtract, []geom.Path{big, rect(10, 10, 10, 10), rect(50, 50, 10, 10)}, 9800, 3, 2},
		{"exclude three", Exclude, []geom.Path{rect(0, 0, 3, 1), rect(1, 0, 3, 1), rect(2, 0, 3, 1)}, 3, 3, 0},
		{"single shape union", Union, []geom.Path{a}, 100, 1, 0},
		{"single shape subtract", Subtract, []geom.Path{a}, 100, 1, 0},
		{"union of nothing", Union, nil, 0, 0, 0},
		{"cross shape", Union, []geom.Path{rect(0, 10, 30, 10), rect(10, 0, 10, 30)}, 500, 1, 0},
		{"frame", Subtract, []geom.Path{rect(0, 0, 30, 30), rect(10, 10, 10, 10)}, 800, 2, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := measure(t, mustApply(t, tt.op, nz(tt.shapes...)))
			if !near(s.area, tt.area, 1e-6) || s.contours != tt.contours || s.holes != tt.holes {
				t.Fatalf("got area %v, %d contours, %d holes; want %v, %d, %d",
					s.area, s.contours, s.holes, tt.area, tt.contours, tt.holes)
			}
		})
	}
}

func TestApplyCurves(t *testing.T) {
	r := 10.0
	lens := 2*r*r*math.Acos(0.5) - 5*math.Sqrt(4*r*r-100)
	circ := math.Pi * r * r
	rr := geom.RoundRectPath(geom.R(0, 0, 100, 50), [4]float64{10, 10, 10, 10})
	rrArea := 5000 - (4-math.Pi)*100
	tests := []struct {
		name            string
		op              Op
		shapes          []geom.Path
		area            float64
		contours, holes int
	}{
		{"circle self union", Union, []geom.Path{circle(0, 0, r)}, circ, 1, 0},
		{"circles union", Union, []geom.Path{circle(0, 0, r), circle(10, 0, r)}, 2*circ - lens, 1, 0},
		{"circles intersect", Intersect, []geom.Path{circle(0, 0, r), circle(10, 0, r)}, lens, 1, 0},
		{"circles subtract", Subtract, []geom.Path{circle(0, 0, r), circle(10, 0, r)}, circ - lens, 1, 0},
		{"circles exclude", Exclude, []geom.Path{circle(0, 0, r), circle(10, 0, r)}, 2 * (circ - lens), 2, 0},
		{"circle hole", Subtract, []geom.Path{rect(-20, -20, 40, 40), circle(0, 0, r)}, 1600 - circ, 2, 1},
		{"tangent circles", Union, []geom.Path{circle(0, 0, r), circle(20, 0, r)}, 2 * circ, 2, 0},
		{"round rect", Union, []geom.Path{rr}, rrArea, 1, 0},
		{"round rect identical", Intersect, []geom.Path{rr, rr}, rrArea, 1, 0},
		{"round rect minus half", Subtract, []geom.Path{rr, rect(50, -10, 60, 70)}, rrArea / 2, 1, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := measure(t, mustApply(t, tt.op, nz(tt.shapes...)))
			if !near(s.area, tt.area, 0.01*tt.area) || s.contours != tt.contours || s.holes != tt.holes {
				t.Fatalf("got area %v, %d contours, %d holes; want %v, %d, %d",
					s.area, s.contours, s.holes, tt.area, tt.contours, tt.holes)
			}
		})
	}
}
