package svg

import (
	"strings"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// fills returns the fill paints of a shape. box is the shape's bounds in
// its user space and ctm maps that space to the frame, for gradients.
func (c *converter) fills(st props, box geom.Rect, ctm geom.Affine) []model.Paint {
	return c.paints(st.get("fill", "black"), st.opacity("fill-opacity"), st, box, ctm)
}

// paints resolves a fill or stroke value: none, a color, currentColor or
// url(#gradient) with an optional fallback.
func (c *converter) paints(value string, opacity float64, st props, box geom.Rect, ctm geom.Affine) []model.Paint {
	value = strings.TrimSpace(value)
	if value == "" || value == "none" {
		return nil
	}
	if strings.HasPrefix(value, "url(") {
		id, fallback := parseURL(value)
		if p, ok := c.gradientPaint(id, box, ctm); ok {
			setPaintOpacity(&p, opacity)
			return []model.Paint{p}
		}
		if fallback != "" {
			return c.paints(fallback, opacity, st, box, ctm)
		}
		c.warnf("paint server %q is missing or unsupported; the paint was dropped", "#"+id)
		return nil
	}
	if strings.EqualFold(value, "currentColor") {
		value = st.get("color", "black")
	}
	col, err := model.ParseColor(value)
	if err != nil {
		c.warnf("color %q: %v; using black", value, err)
		col = model.Black
	}
	if col.A == 0 {
		return nil
	}
	p := model.Solid(col)
	setPaintOpacity(&p, opacity)
	return []model.Paint{p}
}

// setPaintOpacity applies an opacity to a paint, hiding it at zero
// (a zero Paint.Opacity means fully opaque).
func setPaintOpacity(p *model.Paint, opacity float64) {
	switch {
	case opacity <= 0:
		p.Hidden = true
	case opacity < 1 && p.Type == model.PaintSolid:
		p.Color.A *= opacity
	case opacity < 1:
		p.Opacity = opacity
	}
}

// parseURL splits "url(#id) fallback" into the id and the fallback.
func parseURL(v string) (id, fallback string) {
	end := strings.IndexByte(v, ')')
	if end < 0 {
		return "", ""
	}
	inner := strings.Trim(strings.TrimSpace(v[len("url("):end]), `"'`)
	return strings.TrimPrefix(inner, "#"), strings.TrimSpace(v[end+1:])
}
