package geom

import (
	"math"
	"testing"
)

func TestAffineInvert(t *testing.T) {
	m := Translate(10, 5).Mul(Rotate(30)).Mul(Scale(2, 3))
	p := Vec{7, -4}
	got := m.Invert().Apply(m.Apply(p))
	if math.Abs(got.X-p.X) > 1e-9 || math.Abs(got.Y-p.Y) > 1e-9 {
		t.Fatalf("round trip = %v, want %v", got, p)
	}
}

func TestParsePathRelativeAndArc(t *testing.T) {
	p, err := ParsePath("m10 10 h20 v20 l-20 0z M0 0 a5 5 0 1 0 10 0")
	if err != nil {
		t.Fatal(err)
	}
	if p[1].Pts[0] != (Vec{30, 10}) || p[2].Pts[0] != (Vec{30, 30}) {
		t.Fatalf("relative commands wrong: %v", p)
	}
	last := p[len(p)-1]
	if last.Kind != SegCubic || last.End() != (Vec{10, 0}) {
		t.Fatalf("arc should end at 10,0: %+v", last)
	}
}

func TestParsePathCompactFlags(t *testing.T) {
	if _, err := ParsePath("M0 0a1 1 0 011 1"); err != nil {
		t.Fatal(err)
	}
}

func TestBoundsOfRotated(t *testing.T) {
	b := RotateAround(90, Vec{5, 5}).BoundsOf(R(0, 0, 10, 10))
	if math.Abs(b.W-10) > 1e-9 || math.Abs(b.X) > 1e-9 {
		t.Fatalf("bounds = %+v", b)
	}
}
