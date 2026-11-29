package render

import (
	"bytes"
	"image"
	_ "image/jpeg" // image fills
	_ "image/png"  // image fills

	"gioui.org/op/paint"
)

// imageCache decodes document images once and keeps their Gio upload.
type imageCache struct {
	ops map[string]paint.ImageOp
	bad map[string]bool
}

func newImageCache() *imageCache {
	return &imageCache{ops: map[string]paint.ImageOp{}, bad: map[string]bool{}}
}

// get returns the image op for hash, decoding data the first time.
func (c *imageCache) get(hash string, data []byte) (paint.ImageOp, image.Point, bool) {
	if op, ok := c.ops[hash]; ok {
		return op, op.Size(), true
	}
	if c.bad[hash] || len(data) == 0 {
		return paint.ImageOp{}, image.Point{}, false
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		c.bad[hash] = true
		return paint.ImageOp{}, image.Point{}, false
	}
	op := paint.NewImageOp(img)
	op.Filter = paint.FilterLinear
	c.ops[hash] = op
	return op, op.Size(), true
}
