// Package render draws a page's layers with Gio operations. Each
// top-level layer is recorded once into its own operation list and
// replayed until its revision changes, under the viewport transform, so
// panning and zooming re-tessellate nothing and editing one frame only
// re-records that frame.
package render

import (
	"image/color"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// pt converts a document point.
func pt(v geom.Vec) f32.Point { return f32.Pt(float32(v.X), float32(v.Y)) }

// affine converts a document transform.
func affine(m geom.Affine) f32.Affine2D {
	return f32.NewAffine2D(float32(m.A), float32(m.C), float32(m.E), float32(m.B), float32(m.D), float32(m.F))
}

// nrgba converts a model color, multiplying its alpha by a.
func nrgba(c model.Color, a float64) color.NRGBA {
	r, g, b, al := c.WithAlpha(a).Bytes()
	return color.NRGBA{R: r, G: g, B: b, A: al}
}

// pathSpec builds a Gio path from a document path.
func pathSpec(ops *op.Ops, p geom.Path) clip.PathSpec {
	var cp clip.Path
	cp.Begin(ops)
	open := false
	for _, s := range p {
		switch s.Kind {
		case geom.SegMove:
			if open {
				cp.Close()
			}
			cp.MoveTo(pt(s.Pts[0]))
			open = true
		case geom.SegLine:
			cp.LineTo(pt(s.Pts[0]))
		case geom.SegQuad:
			cp.QuadTo(pt(s.Pts[0]), pt(s.Pts[1]))
		case geom.SegCubic:
			cp.CubeTo(pt(s.Pts[0]), pt(s.Pts[1]), pt(s.Pts[2]))
		case geom.SegClose:
			cp.Close()
			open = false
		}
	}
	return cp.End()
}

// openPathSpec is pathSpec without closing the last subpath, for strokes.
func openPathSpec(ops *op.Ops, p geom.Path) clip.PathSpec {
	var cp clip.Path
	cp.Begin(ops)
	for _, s := range p {
		switch s.Kind {
		case geom.SegMove:
			cp.MoveTo(pt(s.Pts[0]))
		case geom.SegLine:
			cp.LineTo(pt(s.Pts[0]))
		case geom.SegQuad:
			cp.QuadTo(pt(s.Pts[0]), pt(s.Pts[1]))
		case geom.SegCubic:
			cp.CubeTo(pt(s.Pts[0]), pt(s.Pts[1]), pt(s.Pts[2]))
		case geom.SegClose:
			cp.Close()
		}
	}
	return cp.End()
}
