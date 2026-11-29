package scan

import (
	"image"
	"math"
	"sort"

	"designtool/internal/raster/mask"
)

// samples is the number of sample scanlines per pixel row; horizontal
// coverage is computed exactly.
const samples = 16

// Bounds returns the pixel rectangle touched by the accumulated outlines.
func (r *Rasterizer) Bounds() image.Rectangle {
	if len(r.edges) == 0 {
		return image.Rectangle{}
	}
	return image.Rect(
		int(math.Floor(r.minX)), int(math.Floor(r.minY)),
		int(math.Ceil(r.maxX))+1, int(math.Ceil(r.maxY))+1,
	)
}

// Fill rasterizes the accumulated outlines with the given rule into a
// mask limited to clip.
func (r *Rasterizer) Fill(rule FillRule, clip image.Rectangle) *mask.Mask {
	r.Close()
	rect := r.Bounds().Intersect(clip)
	if rect.Empty() {
		return &mask.Mask{}
	}
	out := mask.New(rect)
	sort.Slice(r.edges, func(i, j int) bool { return r.edges[i].y0 < r.edges[j].y0 })
	w := rect.Dx()
	r.direct = grow(r.direct, w+1)
	r.diff = grow(r.diff, w+1)
	r.active = r.active[:0]
	next := 0
	const weight = 1.0 / samples
	x0 := float64(rect.Min.X)
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		clear(r.direct)
		clear(r.diff)
		any := false
		for k := 0; k < samples; k++ {
			sy := float64(y) + (float64(k)+0.5)/samples
			for next < len(r.edges) && r.edges[next].y0 <= sy {
				r.active = append(r.active, next)
				next++
			}
			r.crossings = r.crossings[:0]
			keep := r.active[:0]
			for _, i := range r.active {
				e := &r.edges[i]
				if e.y1 <= sy {
					continue
				}
				keep = append(keep, i)
				r.crossings = append(r.crossings, crossing{x: e.x0 + (sy-e.y0)*e.dxdy, dir: e.dir})
			}
			r.active = keep
			if len(r.crossings) < 2 {
				continue
			}
			any = true
			sortCrossings(r.crossings)
			wind := 0
			for i := 0; i < len(r.crossings)-1; i++ {
				wind += r.crossings[i].dir
				if rule.inside(wind) {
					r.span(r.crossings[i].x-x0, r.crossings[i+1].x-x0, w, weight)
				}
			}
		}
		if !any {
			continue
		}
		row := out.Row(y)
		var run float32
		for i := 0; i < w; i++ {
			run += r.diff[i]
			row[i] = min(1, max(0, r.direct[i]+run))
		}
	}
	return out
}

// span adds coverage weight for the horizontal interval [a, b) in row
// coordinates, clamped to [0, w].
func (r *Rasterizer) span(a, b float64, w int, weight float32) {
	fw := float64(w)
	a, b = math.Max(0, math.Min(a, fw)), math.Max(0, math.Min(b, fw))
	if b <= a {
		return
	}
	ia, ib := int(a), int(b)
	if ia == ib {
		r.direct[ia] += float32(b-a) * weight
		return
	}
	r.direct[ia] += float32(float64(ia+1)-a) * weight
	if ib < w {
		r.direct[ib] += float32(b-float64(ib)) * weight
	}
	r.diff[ia+1] += weight
	r.diff[ib] -= weight
}

// grow returns buf resized to n elements, reallocating only when needed.
func grow(buf []float32, n int) []float32 {
	if cap(buf) < n {
		return make([]float32, n)
	}
	return buf[:n]
}
