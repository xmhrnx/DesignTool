package figma

import (
	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// blendModes maps Figma layer blend modes to the model's; PASS_THROUGH
// and NORMAL are the default and stay empty.
var blendModes = map[string]model.BlendMode{
	"PASS_THROUGH": "", "NORMAL": "", "MULTIPLY": model.BlendMultiply,
	"SCREEN": model.BlendScreen, "OVERLAY": model.BlendOverlay,
	"DARKEN": model.BlendDarken, "LIGHTEN": model.BlendLighten,
}

// appearance copies opacity, blending, paints, strokes, corners,
// effects and clipping.
func (c *converter) appearance(n *model.Node, f *wire.Node) {
	if f.Opacity != nil {
		n.SetOpacity(*f.Opacity)
	}
	if f.BlendMode != "" {
		bm, ok := blendModes[f.BlendMode]
		if !ok {
			c.count("%d layers used blend modes that are not supported; they blend normally")
		}
		n.BlendMode = bm
	}
	n.Fills = c.paints(n, f.Fills)
	n.Strokes = c.paints(n, f.Strokes)
	c.stroke(n, f)
	n.CornerRadius = f.CornerRadius
	if r := f.RectangleCornerRadii; len(r) == 4 && !(r[0] == r[1] && r[1] == r[2] && r[2] == r[3]) {
		n.CornerRadii = &[4]float64{r[0], r[1], r[2], r[3]}
	} else if len(r) == 4 {
		n.CornerRadius = r[0]
	}
	n.Effects = c.effects(f.Effects)
	if n.Type.IsFrameLike() {
		n.ClipContent = f.ClipsContent
	}
}
