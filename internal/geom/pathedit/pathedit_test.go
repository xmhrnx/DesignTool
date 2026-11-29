package pathedit

import (
	"testing"

	"designtool/internal/geom"
)

func TestRoundTrip(t *testing.T) {
	src := geom.EllipsePath(geom.R(0, 0, 100, 50))
	cs := FromPath(src)
	if len(cs) != 1 || len(cs[0].Anchors) != 4 || !cs[0].Closed {
		t.Fatalf("contours = %+v", cs)
	}
	back := ToPath(cs)
	if got, want := back.String(), src.String(); got != want {
		t.Fatalf("round trip\n got %s\nwant %s", got, want)
	}
}

func TestMoveAnchorAndHandle(t *testing.T) {
	cs := FromPath(geom.MustParsePath("M0 0 L10 0 L10 10"))
	Move(cs, Ref{0, 1}, PartAnchor, geom.V(20, 0), false)
	Move(cs, Ref{0, 1}, PartOut, geom.V(25, 5), false)
	a := Get(cs, Ref{0, 1})
	if a.At != geom.V(20, 0) || a.In != geom.V(15, -5) {
		t.Fatalf("anchor = %+v", a)
	}
	if got := ToPath(cs).String(); got != "M0 0 C0 0 15 -5 20 0 C25 5 10 10 10 10" {
		t.Fatalf("path = %s", got)
	}
}
