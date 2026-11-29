package boolean

import (
	"testing"
	"time"

	"designtool/internal/geom"
)

// perfShapes returns operands with about 1000 edges each.
func perfShapes() map[string][]Shape {
	star := geom.StarPath(geom.R(0, 0, 1000, 1000), 500, 0.9)
	gon := geom.PolygonPath(geom.R(0, 0, 1000, 1000), 1000)
	return map[string][]Shape{
		"stars crossing everywhere": nz(star, star.Transform(geom.RotateAround(0.18, geom.V(500, 500)))),
		"offset polygons":           nz(gon, gon.Transform(geom.Translate(300, 200))),
		"identical polygons":        nz(gon, gon),
	}
}

func TestPerformance1000Edges(t *testing.T) {
	if testing.Short() {
		t.Skip("timing test")
	}
	for name, shapes := range perfShapes() {
		for _, op := range []Op{Union, Intersect, Subtract, Exclude} {
			best := time.Hour
			for range 3 {
				start := time.Now()
				if _, err := Apply(op, shapes, 0); err != nil {
					t.Fatal(err)
				}
				best = min(best, time.Since(start))
			}
			if best > 50*time.Millisecond {
				t.Errorf("%s %v took %v, want under 50ms", name, op, best)
			}
			t.Logf("%s %v: %v", name, op, best)
		}
	}
}

func BenchmarkApply(b *testing.B) {
	for name, shapes := range perfShapes() {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				if _, err := Apply(Union, shapes, 0); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
