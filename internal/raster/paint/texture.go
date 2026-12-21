package paint

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg" // register the JPEG decoder for image fills
	_ "image/png"  // register the PNG decoder for image fills
)

// Texture is a decoded image stored premultiplied for sampling.
type Texture struct {
	// Img holds premultiplied 8-bit pixels with bounds at the origin.
	Img *image.RGBA
}

// DecodeTexture decodes PNG or JPEG bytes into a Texture.
func DecodeTexture(data []byte) (*Texture, error) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	b := src.Bounds()
	if b.Empty() {
		return nil, fmt.Errorf("decode image: empty image")
	}
	// Opaque PNGs already decode to the premultiplied, origin-based
	// format the sampler needs. Reuse their pixels instead of copying.
	if rgba, ok := src.(*image.RGBA); ok && b.Min == (image.Point{}) {
		return &Texture{Img: rgba}, nil
	}
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return &Texture{Img: dst}, nil
}

// Size returns the texture size in pixels.
func (t *Texture) Size() (w, h int) {
	return t.Img.Rect.Dx(), t.Img.Rect.Dy()
}

// texel returns the premultiplied color at integer pixel (x, y), which
// must be in range.
func (t *Texture) texel(x, y int) Color {
	i := y*t.Img.Stride + x*4
	p := t.Img.Pix[i : i+4 : i+4]
	const k = 1.0 / 255
	return Color{float32(p[0]) * k, float32(p[1]) * k, float32(p[2]) * k, float32(p[3]) * k}
}
