package boolean

import (
	"errors"
	"math"
	"testing"

	"designtool/internal/geom"
)

func TestApplyErrors(t *testing.T) {
	ok := rect(0, 0, 10, 10)
	nan := geom.Path{{Kind: geom.SegMove, Pts: [3]geom.Vec{{X: math.NaN()}}}, {Kind: geom.SegLine, Pts: [3]geom.Vec{{X: 1, Y: 1}}}, {Kind: geom.SegLine, Pts: [3]geom.Vec{{X: 1}}}}
	tests := []struct {
		name   string
		op     Op
		shapes []Shape
		tol    float64
		want   error
	}{
		{"unknown op", Op(42), nz(ok), 0, ErrUnknownOp},
		{"negative op", Op(-1), nz(ok), 0, ErrUnknownOp},
		{"unknown rule", Union, []Shape{{Path: ok}, {Path: ok, Rule: FillRule(7)}}, 0, ErrUnknownFillRule},
		{"nan point", Union, nz(ok, nan), 0, ErrNonFinite},
		{"infinite tolerance", Union, nz(ok), math.Inf(1), ErrNonFinite},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := Apply(tt.op, tt.shapes, tt.tol)
			if !errors.Is(err, tt.want) || p != nil {
				t.Fatalf("got %v, %v; want error %v", p, err, tt.want)
			}
		})
	}
}

func TestApplyTolerances(t *testing.T) {
	for _, tol := range []float64{-1, 0, math.NaN(), 0.01, 1} {
		p, err := Apply(Union, nz(circle(0, 0, 50)), tol)
		if err != nil {
			t.Fatalf("tolerance %v: %v", tol, err)
		}
		if s := measure(t, p); !near(s.area, math.Pi*2500, 0.02*math.Pi*2500) || s.contours != 1 {
			t.Fatalf("tolerance %v: %+v", tol, s)
		}
	}
}

func TestStrings(t *testing.T) {
	for _, c := range []struct{ got, want string }{
		{Union.String(), "union"}, {Subtract.String(), "subtract"},
		{Intersect.String(), "intersect"}, {Exclude.String(), "exclude"},
		{Op(9).String(), "Op(9)"}, {NonZero.String(), "nonzero"},
		{EvenOdd.String(), "evenodd"}, {FillRule(3).String(), "FillRule(3)"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}
