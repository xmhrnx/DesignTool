package canvas

import (
	"image"

	"designtool/internal/geom"
)

// rectPx rounds a screen rectangle to whole pixels.
func rectPx(r geom.Rect) image.Rectangle {
	return image.Rect(int(r.X+0.5), int(r.Y+0.5), int(r.X+r.W+0.5), int(r.Y+r.H+0.5))
}
