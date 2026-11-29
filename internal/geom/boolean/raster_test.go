package boolean

import (
	"testing"

	"designtool/internal/geom"
)

func TestApplyAgainstRaster(t *testing.T) {
	star := geom.StarPath(geom.R(0, 0, 100, 100), 5, 0.4)
	rot := star.Transform(geom.RotateAround(36, geom.V(50, 50)))
	rr := geom.RoundRectPath(geom.R(10, 30, 80, 40), [4]float64{20, 5, 20, 0})
	tilted := rect(20, 20, 60, 60).Transform(geom.RotateAround(30, geom.V(50, 50)))
	cases := []struct {
		name   string
		shapes []geom.Path
	}{
		{"star and rotated star", []geom.Path{star, rot}},
		{"star and circle", []geom.Path{star, circle(50, 50, 30)}},
		{"round rect and circle", []geom.Path{rr, circle(80, 50, 20)}},
		{"tilted squares", []geom.Path{rect(20, 20, 60, 60), tilted}},
		{"three circles", []geom.Path{circle(40, 40, 25), circle(60, 40, 25), circle(50, 60, 25)}},
		{"star and round rect", []geom.Path{star, rr}},
	}
	for _, c := range cases {
		for _, op := range []Op{Union, Subtract, Intersect, Exclude} {
			t.Run(c.name+" "+op.String(), func(t *testing.T) {
				shapes := nz(c.shapes...)
				p := mustApply(t, op, shapes)
				s := measure(t, p)
				want, bad := compareRaster(newOracle(op, shapes), p, geom.R(-10, -10, 120, 120), 240)
				if bad > 0.01 || !near(s.area, want, 0.02*want+2) {
					t.Fatalf("area %v, raster %v, %.2f%% cells differ", s.area, want, bad*100)
				}
			})
		}
	}
}
