package render

import (
	"math"
	"sort"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// painter draws one layer's paints; ops is the recording list.
type painter struct {
	ops      *op.Ops
	doc      *model.Document
	images   *imageCache
	hairline float64 // outline mode: stroke width in document units

	// What the recording is for, so it leaves out what can't be seen.
	// region is the page area drawn (empty: everything); scale is screen
	// pixels per document unit (0: full detail); m is the current
	// layer's page transform.
	region geom.Rect
	scale  float64
	m      geom.Affine
	dev    geom.Affine // page units to the recording's device pixels
	batch  batch       // solid shapes waiting to be filled as one path
	paths  *pathCache  // parsed vector paths, shared across recordings
	skipPx float64     // layers smaller than this on screen are left out
	boxPx  float64     // layers smaller than this are drawn as boxes
}

// fill paints p over the current clip, which covers the box w × h.
func (pt *painter) fill(p model.Paint, w, h float64) {
	a := p.EffectiveOpacity()
	switch p.Type {
	case model.PaintSolid:
		paint.ColorOp{Color: nrgba(p.Color, a)}.Add(pt.ops)
		paint.PaintOp{}.Add(pt.ops)
	case model.PaintLinear:
		pt.inLayer(func() { pt.linear(p, w, h, a) })
	case model.PaintRadial:
		pt.inLayer(func() { pt.radial(p, w, h, a) })
	case model.PaintImage:
		pt.inLayer(func() { pt.image(p, w, h, a) })
	}
}

// sortedStops returns a gradient's stops by position.
func sortedStops(p model.Paint) []model.ColorStop {
	s := append([]model.ColorStop(nil), p.Stops...)
	sort.SliceStable(s, func(i, j int) bool { return s[i].Position < s[j].Position })
	return s
}

// linear paints a multi-stop linear gradient: one two-color gradient per
// pair of stops, each clipped to the half plane past its first stop.
func (pt *painter) linear(p model.Paint, w, h, a float64) {
	stops := sortedStops(p)
	if len(stops) == 0 {
		return
	}
	if len(stops) == 1 {
		paint.ColorOp{Color: nrgba(stops[0].Color, a)}.Add(pt.ops)
		paint.PaintOp{}.Add(pt.ops)
		return
	}
	rad := p.Angle * math.Pi / 180
	dir := geom.Vec{X: math.Sin(rad), Y: -math.Cos(rad)}
	length := math.Abs(w*dir.X) + math.Abs(h*dir.Y)
	c := geom.Vec{X: w / 2, Y: h / 2}
	at := func(t float64) geom.Vec { return c.Add(dir.Mul((t - 0.5) * length)) }
	for i := 0; i+1 < len(stops); i++ {
		s0, s1 := stops[i], stops[i+1]
		var st clip.Stack
		if i > 0 {
			st = clip.Outline{Path: pathSpec(pt.ops, halfPlane(at(s0.Position), dir, w+h))}.Op().Push(pt.ops)
		}
		paint.LinearGradientOp{
			Stop1: ptOf(at(s0.Position)), Color1: nrgba(s0.Color, a),
			Stop2: ptOf(at(math.Max(s1.Position, s0.Position+1e-4))), Color2: nrgba(s1.Color, a),
		}.Add(pt.ops)
		paint.PaintOp{}.Add(pt.ops)
		if i > 0 {
			st.Pop()
		}
	}
}

// halfPlane is a large quad covering everything past point o along dir.
func halfPlane(o, dir geom.Vec, size float64) geom.Path {
	big := size * 4
	perp := geom.Vec{X: -dir.Y, Y: dir.X}
	a := o.Add(perp.Mul(big))
	b := o.Sub(perp.Mul(big))
	return geom.Path{
		{Kind: geom.SegMove, Pts: [3]geom.Vec{a}},
		{Kind: geom.SegLine, Pts: [3]geom.Vec{b}},
		{Kind: geom.SegLine, Pts: [3]geom.Vec{b.Add(dir.Mul(big))}},
		{Kind: geom.SegLine, Pts: [3]geom.Vec{a.Add(dir.Mul(big))}},
		{Kind: geom.SegClose},
	}
}

// radial approximates a radial gradient with nested ellipses.
func (pt *painter) radial(p model.Paint, w, h, a float64) {
	stops := sortedStops(p)
	if len(stops) == 0 {
		return
	}
	const rings = 32
	colorAt := func(t float64) model.Color {
		if t <= stops[0].Position {
			return stops[0].Color
		}
		for i := 0; i+1 < len(stops); i++ {
			s0, s1 := stops[i], stops[i+1]
			if t <= s1.Position {
				f := (t - s0.Position) / math.Max(s1.Position-s0.Position, 1e-6)
				return lerpColor(s0.Color, s1.Color, f)
			}
		}
		return stops[len(stops)-1].Color
	}
	paint.ColorOp{Color: nrgba(colorAt(1), a)}.Add(pt.ops)
	paint.PaintOp{}.Add(pt.ops)
	for i := rings; i >= 1; i-- {
		t := float64(i) / rings
		r := geom.Rect{X: w/2 - w/2*t, Y: h/2 - h/2*t, W: w * t, H: h * t}
		st := clip.Outline{Path: pathSpec(pt.ops, geom.EllipsePath(r))}.Op().Push(pt.ops)
		paint.ColorOp{Color: nrgba(colorAt(t-0.5/rings), a)}.Add(pt.ops)
		paint.PaintOp{}.Add(pt.ops)
		st.Pop()
	}
}

func lerpColor(a, b model.Color, t float64) model.Color {
	return model.Color{R: a.R + (b.R-a.R)*t, G: a.G + (b.G-a.G)*t, B: a.B + (b.B-a.B)*t, A: a.A + (b.A-a.A)*t}
}

// image paints an image fill scaled to the box.
func (pt *painter) image(p model.Paint, w, h, a float64) {
	img, size, ok := pt.images.get(p.ImageRef, pt.doc.Images[p.ImageRef])
	if !ok || size.X == 0 || size.Y == 0 {
		paint.ColorOp{Color: nrgba(model.MustColor("#d0d0d0"), a)}.Add(pt.ops)
		paint.PaintOp{}.Add(pt.ops)
		return
	}
	iw, ih := float64(size.X), float64(size.Y)
	sx, sy := w/iw, h/ih
	switch p.ScaleMode {
	case model.ScaleFit:
		s := math.Min(sx, sy)
		sx, sy = s, s
	case model.ScaleStretch:
	case model.ScaleTile:
		sx, sy = 1, 1
	default: // fill, crop
		s := math.Max(sx, sy)
		sx, sy = s, s
	}
	dx, dy := (w-iw*sx)/2, (h-ih*sy)/2
	if p.ScaleMode == model.ScaleTile {
		dx, dy = 0, 0
	}
	opacity := paint.PushOpacity(pt.ops, float32(a))
	defer opacity.Pop()
	for ty := dy; ty < h; ty += ih * sy {
		for tx := dx; tx < w; tx += iw * sx {
			t := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(float32(sx), float32(sy))).Offset(f32.Pt(float32(tx), float32(ty)))).Push(pt.ops)
			img.Add(pt.ops)
			paint.PaintOp{}.Add(pt.ops)
			t.Pop()
			if p.ScaleMode != model.ScaleTile {
				return
			}
		}
		if p.ScaleMode != model.ScaleTile {
			return
		}
	}
}

func ptOf(v geom.Vec) f32.Point { return f32.Pt(float32(v.X), float32(v.Y)) }
