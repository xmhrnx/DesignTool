package pdf

import "designtool/internal/model"

// blendNames maps model blend modes to PDF blend mode names.
var blendNames = map[model.BlendMode]string{
	model.BlendMultiply: "Multiply",
	model.BlendScreen:   "Screen",
	model.BlendOverlay:  "Overlay",
	model.BlendDarken:   "Darken",
	model.BlendLighten:  "Lighten",
}

// blendName returns the PDF blend mode for m, "" for normal.
func blendName(m model.BlendMode) string { return blendNames[m] }
