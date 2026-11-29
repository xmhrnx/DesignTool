package scan

import (
	"math"

	"designtool/internal/geom"

	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

// StrokeStyle describes how to stroke a path. Lengths are in path units
// and are scaled with the transform when stroking.
type StrokeStyle struct {
	Width      float64
	Cap        Cap
	Join       Join
	MiterLimit float64
	Dashes     []float64
	DashOffset float64
}

// AddStroke adds the outline of path p stroked with st, after
// transforming it by m into device pixels. Non-uniform transforms stroke
// with the geometric mean scale.
func (r *Rasterizer) AddStroke(p geom.Path, m geom.Affine, st StrokeStyle) {
	scale := math.Sqrt(math.Abs(m.A*m.D - m.B*m.C))
	width := st.Width * scale
	if width <= 0 || len(p) == 0 {
		return
	}
	if r.dasher == nil {
		r.sink = &sink{r: r}
		r.dasher = rasterx.NewDasher(1, 1, r.sink)
	}
	limit := st.MiterLimit
	if limit <= 0 {
		limit = 4
	}
	var dashes []float64
	for _, d := range st.Dashes {
		dashes = append(dashes, d*scale)
	}
	capFn, gap, join := strokeFuncs(st)
	d := r.dasher
	d.SetStroke(fixed.Int26_6(width*64), fixed.Int26_6(limit*64), capFn, nil, gap, join, dashes, st.DashOffset*scale)
	r.Close()
	feed(d, p.Transform(m))
	r.Close()
}

// strokeFuncs maps a style to rasterx cap, gap and join settings.
func strokeFuncs(st StrokeStyle) (rasterx.CapFunc, rasterx.GapFunc, rasterx.JoinMode) {
	capFn := rasterx.ButtCap
	switch st.Cap {
	case RoundCap:
		capFn = rasterx.RoundCap
	case SquareCap:
		capFn = rasterx.SquareCap
	}
	switch st.Join {
	case RoundJoin:
		return capFn, rasterx.RoundGap, rasterx.Round
	case BevelJoin:
		return capFn, rasterx.FlatGap, rasterx.Bevel
	}
	return capFn, rasterx.FlatGap, rasterx.Miter
}

// feed sends a device-space path to a rasterx adder subpath by subpath.
func feed(a rasterx.Adder, p geom.Path) {
	in := false
	var start geom.Vec
	begin := func(v geom.Vec) {
		if in {
			a.Stop(false)
		}
		a.Start(toFixed(v))
		start, in = v, true
	}
	ensure := func() {
		if !in {
			begin(start)
		}
	}
	for _, s := range p {
		switch s.Kind {
		case geom.SegMove:
			begin(s.Pts[0])
		case geom.SegLine:
			ensure()
			a.Line(toFixed(s.Pts[0]))
		case geom.SegQuad:
			ensure()
			a.QuadBezier(toFixed(s.Pts[0]), toFixed(s.Pts[1]))
		case geom.SegCubic:
			ensure()
			a.CubeBezier(toFixed(s.Pts[0]), toFixed(s.Pts[1]), toFixed(s.Pts[2]))
		case geom.SegClose:
			if in {
				a.Stop(true)
				in = false
			}
		}
	}
	if in {
		a.Stop(false)
	}
}
