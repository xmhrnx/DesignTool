package boolean

import (
	"testing"

	"designtool/internal/geom"
)

func TestApplyDegenerate(t *testing.T) {
	a := rect(0, 0, 10, 10)
	star := geom.StarPath(geom.R(0, 0, 100, 100), 5, 0.4)
	starArea := measure(t, mustApply(t, Union, nz(star))).area
	c := circle(50, 50, 30)
	tests := []struct {
		name            string
		op              Op
		shapes          []geom.Path
		area            float64
		contours, holes int
		points          int // 0 means do not check
	}{
		{"shared edge union", Union, []geom.Path{a, rect(10, 0, 10, 10)}, 200, 1, 0, 4},
		{"shared edge intersect", Intersect, []geom.Path{a, rect(10, 0, 10, 10)}, 0, 0, 0, 0},
		{"shared edge subtract", Subtract, []geom.Path{a, rect(10, 0, 10, 10)}, 100, 1, 0, 4},
		{"shared edge exclude", Exclude, []geom.Path{a, rect(10, 0, 10, 10)}, 200, 1, 0, 4},
		{"partial shared edge", Union, []geom.Path{a, rect(10, 5, 10, 10)}, 200, 1, 0, 8},
		{"shared edge inside", Union, []geom.Path{a, rect(0, 0, 5, 10)}, 100, 1, 0, 4},
		{"shared edge inside subtract", Subtract, []geom.Path{a, rect(0, 0, 5, 10)}, 50, 1, 0, 4},
		{"row of three", Union, []geom.Path{a, rect(10, 0, 10, 10), rect(20, 0, 10, 10)}, 300, 1, 0, 4},
		{"grid of four", Union, []geom.Path{a, rect(10, 0, 10, 10), rect(0, 10, 10, 10), rect(10, 10, 10, 10)}, 400, 1, 0, 4},
		{"corner touch union", Union, []geom.Path{a, rect(10, 10, 10, 10)}, 200, 2, 0, 8},
		{"corner touch intersect", Intersect, []geom.Path{a, rect(10, 10, 10, 10)}, 0, 0, 0, 0},
		{"identical union", Union, []geom.Path{a, a}, 100, 1, 0, 4},
		{"identical intersect", Intersect, []geom.Path{a, a}, 100, 1, 0, 4},
		{"identical subtract", Subtract, []geom.Path{a, a}, 0, 0, 0, 0},
		{"identical exclude", Exclude, []geom.Path{a, a}, 0, 0, 0, 0},
		{"identical triple exclude", Exclude, []geom.Path{a, a, a}, 100, 1, 0, 4},
		{"identical stars", Union, []geom.Path{star, star}, starArea, 1, 0, 10},
		{"identical stars subtract", Subtract, []geom.Path{star, star}, 0, 0, 0, 0},
		{"identical circles intersect", Intersect, []geom.Path{c, c}, measure(t, mustApply(t, Union, nz(c))).area, 1, 0, 0},
		{"identical circles exclude", Exclude, []geom.Path{c, c}, 0, 0, 0, 0},
		{"reversed identical", Union, []geom.Path{a, geom.MustParsePath("M0 0 V10 H10 V0 Z")}, 100, 1, 0, 4},
		{"hole touching outer", Subtract, []geom.Path{a, rect(0, 2, 5, 5)}, 75, 1, 0, 8},
		{"hole touching at vertex", Subtract, []geom.Path{a, geom.MustParsePath("M0 5 L5 2 L5 8 Z")}, 85, 1, 0, 8},
		{"bowtie", Union, []geom.Path{geom.MustParsePath("M0 0 L10 10 L10 0 L0 10 Z")}, 50, 2, 0, 6},
		{"zero area input", Union, []geom.Path{geom.MustParsePath("M0 0 L10 0 L20 0 Z"), a}, 100, 1, 0, 4},
		{"open subpath", Union, []geom.Path{geom.MustParsePath("M0 0 H10 V10 H0")}, 100, 1, 0, 4},
		{"sliver dropped", Exclude, []geom.Path{a, rect(0, 0, 10, 10.0000001)}, 0, 0, 0, 0},
		{"collinear input points", Union, []geom.Path{geom.MustParsePath("M0 0 H3 H5 H10 V4 V10 H0 Z")}, 100, 1, 0, 4},
		{"nested squares exclude", Exclude, []geom.Path{rect(0, 0, 40, 40), rect(10, 10, 20, 20), rect(15, 15, 10, 10)}, 1600 - 400 + 100, 3, 1, 12},
		{"t junction", Union, []geom.Path{a, rect(3, 10, 4, 5)}, 120, 1, 0, 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustApply(t, tt.op, nz(tt.shapes...))
			s := measure(t, p)
			if !near(s.area, tt.area, 1e-3+1e-3*tt.area) || s.contours != tt.contours || s.holes != tt.holes {
				t.Fatalf("got area %v, %d contours, %d holes; want %v, %d, %d\n%v",
					s.area, s.contours, s.holes, tt.area, tt.contours, tt.holes, p)
			}
			if tt.points > 0 && s.points != tt.points {
				t.Fatalf("got %d points, want %d: %v", s.points, tt.points, p)
			}
		})
	}
}

func TestFillRules(t *testing.T) {
	pentagram := geom.MustParsePath("M50 0 L79.389 90.451 L2.447 34.549 L97.553 34.549 L20.611 90.451 Z")
	two := geom.MustParsePath("M0 0 H100 V100 H0 Z M20 20 H80 V80 H20 Z") // same direction
	tests := []struct {
		name     string
		path     geom.Path
		rule     FillRule
		contours int
		holes    int
	}{
		{"pentagram nonzero", pentagram, NonZero, 1, 0},
		{"pentagram evenodd", pentagram, EvenOdd, 5, 0},
		{"nested nonzero", two, NonZero, 1, 0},
		{"nested evenodd", two, EvenOdd, 2, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shapes := []Shape{{Path: tt.path, Rule: tt.rule}}
			p := mustApply(t, Union, shapes)
			s := measure(t, p)
			want, bad := compareRaster(newOracle(Union, shapes), p, geom.R(-1, -1, 102, 102), 300)
			if s.contours != tt.contours || s.holes != tt.holes || bad > 0.005 || !near(s.area, want, 0.01*want) {
				t.Fatalf("got %d contours, %d holes, area %v (raster %v, %.2f%% mismatch)",
					s.contours, s.holes, s.area, want, bad*100)
			}
		})
	}
}

func TestHolesHaveOppositeWinding(t *testing.T) {
	p := mustApply(t, Subtract, nz(rect(0, 0, 100, 100), circle(50, 50, 20), rect(10, 10, 10, 10)))
	rings := geom.Flatten(p, 0.1)
	if len(rings) != 3 {
		t.Fatalf("got %d contours, want 3", len(rings))
	}
	pos, neg := 0, 0
	for _, r := range rings {
		if ringArea(r) > 0 {
			pos++
		} else {
			neg++
		}
	}
	if pos != 1 || neg != 2 {
		t.Fatalf("got %d outer and %d hole contours, want 1 and 2", pos, neg)
	}
}

func TestDeterministicAndIdempotent(t *testing.T) {
	shapes := nz(geom.StarPath(geom.R(0, 0, 100, 100), 7, 0.5), circle(60, 40, 35), rect(20, 20, 30, 70))
	first := mustApply(t, Union, shapes).String()
	for range 3 {
		if got := mustApply(t, Union, shapes).String(); got != first {
			t.Fatalf("results differ between runs:\n%s\n%s", first, got)
		}
	}
	p := mustApply(t, Union, shapes)
	again := mustApply(t, Union, nz(p))
	if a, b := measure(t, p), measure(t, again); !near(a.area, b.area, 1e-6*a.area) || a.contours != b.contours {
		t.Fatalf("re-applying changed the result: %+v vs %+v", a, b)
	}
}
