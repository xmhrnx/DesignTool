package curve

import (
	"testing"

	"designtool/internal/importer/sketch/wire"
)

func TestBuildClosedCurve(t *testing.T) {
	pts := []wire.CurvePoint{
		{Point: "{0, 0}", CurveFrom: "{0.5, 0}", HasCurveFrom: true, CurveMode: wire.CurveAsymmetric, CurveTo: "{0, 0}"},
		{Point: "{1, 1}", CurveTo: "{1, 0.5}", HasCurveTo: true, CurveMode: wire.CurveAsymmetric, CurveFrom: "{1, 1}"},
		{Point: "{0, 1}", CurveMode: wire.CurveStraight, CurveFrom: "{0, 1}", CurveTo: "{0, 1}"},
	}
	p, err := Build(pts, true, 100, 50)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := p.String(), "M0 0 C50 0 100 25 100 50 L0 50 L0 0 Z"; got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
}

func TestParsePointError(t *testing.T) {
	if _, err := ParsePoint("{1}"); err == nil {
		t.Error("want an error for a point without y")
	}
	if v, err := ParsePoint("{0.25, -1e-1}"); err != nil || v.X != 0.25 || v.Y != -0.1 {
		t.Errorf("ParsePoint = %v, %v", v, err)
	}
}
