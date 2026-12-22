package render

import (
	"bytes"
	"image"
	_ "image/jpeg" // image fills
	_ "image/png"  // image fills

	"gioui.org/op/paint"
)

// Gio embeds decoded pixels in recordings. Keep one upload per image
// for exactly as long as at least one recording refers to it.
type imageCache struct {
	ops   map[string]*cachedImage
	bytes int64
}

type cachedImage struct {
	hash  string
	op    paint.ImageOp
	bytes int64
	refs  int
}

func (pt *painter) imageOp(hash string) (paint.ImageOp, image.Point, bool) {
	c := pt.images
	img := c.ops[hash]
	if img == nil {
		data := pt.doc.Images[hash]
		if len(data) == 0 {
			return paint.ImageOp{}, image.Point{}, false
		}
		img = &cachedImage{hash: hash}
		if decoded, _, err := image.Decode(bytes.NewReader(data)); err == nil {
			img.op = paint.NewImageOp(decoded)
			img.op.Filter = paint.FilterLinear
			size := img.op.Size()
			img.bytes = int64(size.X) * int64(size.Y) * 4
			c.bytes += img.bytes
		}
		if c.ops == nil {
			c.ops = make(map[string]*cachedImage)
		}
		c.ops[hash] = img
	}
	img.refs++
	pt.refs = append(pt.refs, img)
	if img.bytes == 0 {
		return paint.ImageOp{}, image.Point{}, false
	}
	return img.op, img.op.Size(), true
}

func (c *imageCache) release(refs []*cachedImage) {
	for _, img := range refs {
		img.refs--
		if img.refs == 0 {
			delete(c.ops, img.hash)
			c.bytes -= img.bytes
		}
	}
}
