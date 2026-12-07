package geom

import "testing"

func TestSimplify(t *testing.T) {
	p := EllipsePath(Rect{W: 100, H: 100})
	fine, coarse := Simplify(p, 0.1), Simplify(p, 5)
	if len(coarse) >= len(fine) || len(coarse) < 4 {
		t.Fatalf("fine %d, coarse %d segments", len(fine), len(coarse))
	}
	b := coarse.Bounds()
	if b.W < 95 || b.H < 95 {
		t.Fatalf("bounds %v", b)
	}
	if len(Simplify(EllipsePath(Rect{W: 1, H: 1}), 5)) != 0 {
		t.Fatal("a dot should vanish")
	}
}
