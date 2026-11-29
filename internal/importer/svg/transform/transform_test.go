package transform

import (
	"math"
	"testing"

	"designtool/internal/geom"
)

func TestParseAndDecompose(t *testing.T) {
	m, err := Parse("translate(10, 20) rotate(90) scale(2 3)")
	if err != nil {
		t.Fatal(err)
	}
	p := m.Apply(geom.Vec{X: 1, Y: 0})
	if math.Abs(p.X-10) > 1e-9 || math.Abs(p.Y-22) > 1e-9 {
		t.Fatalf("apply = %+v", p)
	}
	parts, ok := Decompose(m)
	if !ok || math.Abs(parts.Rotation-90) > 1e-9 || math.Abs(parts.SX-2) > 1e-9 || math.Abs(parts.SY-3) > 1e-9 {
		t.Fatalf("parts = %+v %v", parts, ok)
	}
	sk, _ := Parse("skewX(30)")
	if _, ok := Decompose(sk); ok {
		t.Fatal("skew should not decompose")
	}
	if _, err := Parse("wobble(1)"); err == nil {
		t.Fatal("want an error for unknown functions")
	}
}
