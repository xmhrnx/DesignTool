package boolean

import (
	"math/rand/v2"
	"testing"

	"designtool/internal/geom"
)

// randomRects returns n rectangles with integer corners in [0, size], so
// shared edges, coincident vertices and identical rectangles are common.
func randomRects(r *rand.Rand, n, size int) []geom.Path {
	out := make([]geom.Path, n)
	for i := range out {
		x, y := r.IntN(size), r.IntN(size)
		w, h := 1+r.IntN(size-x), 1+r.IntN(size-y)
		out[i] = rect(float64(x), float64(y), float64(w), float64(h))
	}
	return out
}

// TestRandomRectanglesExact compares results on integer rectangles with a
// unit-pixel grid, which is exact for them.
func TestRandomRectanglesExact(t *testing.T) {
	const size = 12
	r := rand.New(rand.NewPCG(1, 2))
	for iter := range 400 {
		shapes := nz(randomRects(r, 2+r.IntN(4), size)...)
		for _, op := range []Op{Union, Intersect, Subtract, Exclude} {
			p := mustApply(t, op, shapes)
			s := measure(t, p)
			want, bad := compareRaster(newOracle(op, shapes), p, geom.R(0, 0, size, size), size)
			if bad != 0 || !near(s.area, want, 1e-6) {
				t.Fatalf("iter %d %v: area %v, want %v, %.0f cells differ\nshapes %v\nresult %v",
					iter, op, s.area, want, bad*size*size, shapes, p)
			}
		}
	}
}

// TestRandomRectanglesEstimate uses arbitrary real-valued, rotated
// rectangles and compares union and intersection areas with a pixel-grid
// estimate.
func TestRandomRectanglesEstimate(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for iter := range 60 {
		n := 2 + r.IntN(4)
		paths := make([]geom.Path, n)
		for i := range paths {
			w, h := 10+r.Float64()*50, 10+r.Float64()*50
			m := geom.Translate(r.Float64()*60, r.Float64()*60).Mul(geom.Rotate(r.Float64() * 90))
			paths[i] = rect(-w/2, -h/2, w, h).Transform(m)
		}
		shapes := nz(paths...)
		for _, op := range []Op{Union, Intersect} {
			p := mustApply(t, op, shapes)
			s := measure(t, p)
			want, bad := compareRaster(newOracle(op, shapes), p, geom.R(-50, -50, 160, 160), 320)
			if bad > 0.002 || !near(s.area, want, 0.01*want+5) {
				t.Fatalf("iter %d %v: area %v, raster %v, %.3f%% cells differ", iter, op, s.area, want, bad*100)
			}
		}
	}
}

// FuzzRectangles checks the area identities |A∪B| = |A|+|B|-|A∩B| and
// |A⊕B| = |A∪B|-|A∩B| for arbitrary rectangles.
func FuzzRectangles(f *testing.F) {
	f.Add(0.0, 0.0, 10.0, 10.0, 5.0, 5.0, 10.0, 10.0)
	f.Add(0.0, 0.0, 10.0, 10.0, 10.0, 0.0, 10.0, 10.0)
	f.Add(0.0, 0.0, 10.0, 10.0, 0.0, 0.0, 10.0, 10.0)
	f.Add(0.0, 0.0, 1e-3, 5.0, 1e-4, 1.0, 3.0, 1e-3)
	f.Fuzz(func(t *testing.T, ax, ay, aw, ah, bx, by, bw, bh float64) {
		for _, v := range []float64{ax, ay, aw, ah, bx, by, bw, bh} {
			if !(v > -1e4 && v < 1e4) {
				t.Skip()
			}
		}
		if aw < 1 || ah < 1 || bw < 1 || bh < 1 {
			t.Skip()
		}
		shapes := nz(rect(ax, ay, aw, ah), rect(bx, by, bw, bh))
		area := func(op Op) float64 { return measure(t, mustApply(t, op, shapes)).area }
		u, i, x := area(Union), area(Intersect), area(Exclude)
		tol := 1e-6*(aw*ah+bw*bh+1) + 0.02*(aw+ah+bw+bh)
		if !near(u, aw*ah+bw*bh-i, tol) || !near(x, u-i, tol) {
			t.Fatalf("union %v intersect %v exclude %v; areas %v %v", u, i, x, aw*ah, bw*bh)
		}
	})
}
