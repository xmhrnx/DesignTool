package figma

import (
	"strings"

	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// strokeAligns and strokeJoins map Figma stroke settings to the model's.
var (
	strokeAligns = map[string]model.StrokeAlign{
		"INSIDE": model.StrokeInside, "OUTSIDE": model.StrokeOutside, "CENTER": model.StrokeCenter,
	}
	strokeJoins = map[string]model.StrokeJoin{
		"MITER": model.JoinMiter, "BEVEL": model.JoinBevel, "ROUND": model.JoinRound,
	}
)

// stroke copies the stroke geometry shared by all stroke paints.
func (c *converter) stroke(n *model.Node, f *wire.Node) {
	if len(n.Strokes) == 0 {
		return
	}
	weight := 1.0
	if f.StrokeWeight != nil {
		weight = *f.StrokeWeight
	}
	n.Stroke = model.Stroke{
		Weight: weight,
		Align:  strokeAligns[f.StrokeAlign],
		Join:   strokeJoins[f.StrokeJoin],
		Cap:    strokeCap(f.StrokeCap),
	}
	if n.Stroke.Align == "" {
		n.Stroke.Align = model.StrokeInside
	}
	if len(f.StrokeDashes) > 0 {
		n.Stroke.Dashes = append([]float64(nil), f.StrokeDashes...)
	}
}

// strokeCap maps Figma caps; every arrow-like end becomes an arrow.
func strokeCap(v string) model.StrokeCap {
	switch {
	case v == "ROUND":
		return model.CapRound
	case v == "SQUARE":
		return model.CapSquare
	case strings.Contains(v, "ARROW"):
		return model.CapArrow
	case v == "":
		return ""
	default:
		return model.CapNone
	}
}
