package css

import (
	"strings"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/model"
)

// backgrounds writes a box's fills: background-color for one solid fill,
// layered background images otherwise.
func (c Context) backgrounds(s common.Style, d []Decl) []Decl {
	bgs := s.Backgrounds
	if len(bgs) == 0 {
		return d
	}
	if len(bgs) == 1 && bgs[0].Kind == common.BgSolid {
		return append(d, Decl{"background-color", c.color(bgs[0].Color, bgs[0].ColorVar)})
	}
	layers := make([]string, 0, len(bgs))
	for i, b := range bgs {
		last := i == len(bgs)-1
		if last && b.Kind == common.BgSolid {
			d = append(d, Decl{"background-color", c.color(b.Color, b.ColorVar)})
			continue
		}
		layers = append(layers, c.Layer(b))
	}
	return append(d, Decl{"background", strings.Join(layers, ", ")})
}

// Layer writes one background layer as a CSS image (with position and
// size for images).
func (c Context) Layer(b common.Background) string {
	switch b.Kind {
	case common.BgLinear:
		return Gradient(b)
	case common.BgRadial:
		return Gradient(b)
	case common.BgImage:
		return `url("` + b.ImageURI + `") ` + imageFit(b.ScaleMode)
	default:
		col := c.color(b.Color, b.ColorVar)
		return "linear-gradient(" + col + ", " + col + ")"
	}
}

// Gradient writes a linear or radial gradient function.
func Gradient(b common.Background) string {
	stops := make([]string, len(b.Stops))
	for i, st := range b.Stops {
		stops[i] = st.Color.CSS() + " " + format.Num(st.Position*100) + "%"
	}
	if b.Kind == common.BgRadial {
		return "radial-gradient(circle, " + strings.Join(stops, ", ") + ")"
	}
	return "linear-gradient(" + format.Num(b.Angle) + "deg, " + strings.Join(stops, ", ") + ")"
}

// imageFit is the position/size/repeat part of an image layer.
func imageFit(m model.ScaleMode) string {
	switch m {
	case model.ScaleFit:
		return "center / contain no-repeat"
	case model.ScaleTile:
		return "top left / auto repeat"
	case model.ScaleStretch:
		return "center / 100% 100% no-repeat"
	}
	return "center / cover no-repeat"
}
