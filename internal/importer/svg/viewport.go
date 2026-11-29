package svg

import (
	"strings"

	"designtool/internal/geom"
	"designtool/internal/importer/svg/units"
	"designtool/internal/importer/svg/xmltree"
)

// viewBox returns the four viewBox numbers, nil when absent or invalid.
func viewBox(el *xmltree.Element) []float64 {
	vb := units.Numbers(el.Attr("viewBox"))
	if len(vb) != 4 || vb[2] <= 0 || vb[3] <= 0 {
		return nil
	}
	return vb
}

// viewport returns the size of an <svg> element and the transform from
// its viewBox to that size. refW and refH resolve percentages and stand
// in for missing sizes.
func (c *converter) viewport(el *xmltree.Element, refW, refH float64) (w, h float64, m geom.Affine) {
	vb := viewBox(el)
	w, okW := units.Length(el.Attr("width"), refW)
	h, okH := units.Length(el.Attr("height"), refH)
	if strings.HasSuffix(strings.TrimSpace(el.Attr("width")), "%") && vb != nil {
		okW = false
	}
	if strings.HasSuffix(strings.TrimSpace(el.Attr("height")), "%") && vb != nil {
		okH = false
	}
	switch {
	case vb == nil:
		if !okW {
			w = refW
		}
		if !okH {
			h = refH
		}
		return w, h, geom.Identity
	case !okW && !okH:
		w, h = vb[2], vb[3]
	case !okW:
		w = h * vb[2] / vb[3]
	case !okH:
		h = w * vb[3] / vb[2]
	}
	return w, h, fitViewBox(vb, w, h, el.Attr("preserveAspectRatio"))
}

// fitViewBox maps the viewBox onto a w×h viewport following
// preserveAspectRatio (default "xMidYMid meet").
func fitViewBox(vb []float64, w, h float64, par string) geom.Affine {
	sx, sy := w/vb[2], h/vb[3]
	fields := strings.Fields(par)
	align, mode := "xmidymid", "meet"
	if len(fields) > 0 {
		align = strings.ToLower(fields[0])
	}
	if len(fields) > 1 {
		mode = strings.ToLower(fields[1])
	}
	if align == "none" {
		return geom.Scale(sx, sy).Mul(geom.Translate(-vb[0], -vb[1]))
	}
	s := min(sx, sy)
	if mode == "slice" {
		s = max(sx, sy)
	}
	tx, ty := alignOffset(align, "x", w-vb[2]*s), alignOffset(align, "y", h-vb[3]*s)
	return geom.Translate(tx, ty).Mul(geom.Scale(s, s)).Mul(geom.Translate(-vb[0], -vb[1]))
}

// alignOffset picks the min/mid/max offset of one axis from an
// alignment like "xMidYMax".
func alignOffset(align, axis string, free float64) float64 {
	switch {
	case strings.Contains(align, axis+"min"):
		return 0
	case strings.Contains(align, axis+"max"):
		return free
	default:
		return free / 2
	}
}
