package shading

import (
	"errors"

	"designtool/internal/codegen/pdf/writer"
	"designtool/internal/model"
)

// Color returns the DeviceRGB shading dictionary for a gradient paint
// placed by g. Opacity is not part of it; see Alpha.
func Color(p model.Paint, g Geometry) (writer.Dict, error) {
	s := normalize(p.Stops)
	if s == nil {
		return nil, errors.New("pdf shading: gradient has no stops")
	}
	return dict(g, "DeviceRGB", function(s, rgb)), nil
}

// Alpha returns a DeviceGray shading whose gray level is each stop's
// opacity times the paint opacity, for use in a luminosity soft mask.
func Alpha(p model.Paint, g Geometry) (writer.Dict, error) {
	s := normalize(p.Stops)
	if s == nil {
		return nil, errors.New("pdf shading: gradient has no stops")
	}
	return dict(g, "DeviceGray", function(s, alphaOf(p.EffectiveOpacity()))), nil
}

// dict builds an axial or radial shading extended past both ends.
func dict(g Geometry, cs string, fn writer.Object) writer.Dict {
	typ := 2
	if g.Radial {
		typ = 3
	}
	return writer.Dict{
		"ShadingType": writer.Int(typ),
		"ColorSpace":  writer.Name(cs),
		"Coords":      writer.Reals(g.Coords...),
		"Function":    fn,
		"Extend":      writer.Array{writer.Bool(true), writer.Bool(true)},
	}
}
