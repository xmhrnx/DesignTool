package shading

import (
	"math"
	"testing"

	"designtool/internal/model"
)

func TestNormalizePremultiplied(t *testing.T) {
	stops := []model.ColorStop{
		{Position: 0.8, Color: model.Color{R: 0, G: 0, B: 1, A: 0}},
		{Position: 0.2, Color: model.Color{R: 1, G: 0, B: 0, A: 1}},
	}
	s := normalize(stops)
	if s[0].pos != 0 || s[len(s)-1].pos != 1 {
		t.Fatalf("stops do not span [0, 1]: %+v", s)
	}
	if len(s) != 4+premulSteps-1 {
		t.Fatalf("want the fading interval subdivided, got %d stops", len(s))
	}
	for _, st := range s {
		if st.color.B > 1e-9 {
			t.Errorf("premultiplied fade picked up the transparent stop's blue: %+v", st)
		}
	}
	if !VaryingAlpha(stops) || VaryingAlpha(stops[:1]) {
		t.Error("VaryingAlpha wrong")
	}
}

func TestPlaceLinear(t *testing.T) {
	g := Place(model.Paint{Type: model.PaintLinear, Angle: 180}, 100, 50)
	want := []float64{50, 0, 50, 50}
	for i, v := range want {
		if math.Abs(g.Coords[i]-v) > 1e-9 {
			t.Fatalf("Coords = %v, want %v", g.Coords, want)
		}
	}
	if r := Place(model.Paint{Type: model.PaintRadial}, 100, 50); !r.Radial || r.Matrix.A != 50 || r.Matrix.D != 25 {
		t.Errorf("radial geometry %+v", r)
	}
}
