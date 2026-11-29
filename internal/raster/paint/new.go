package paint

import (
	"fmt"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// New returns a shader for paint p over a w×h node box. toLocal maps
// device pixels to box coordinates. images supplies encoded image bytes
// by reference; decoded textures are kept in cache. It returns nil and no
// error for paints that draw nothing.
func New(p model.Paint, w, h float64, toLocal geom.Affine, images map[string][]byte, cache *ImageCache) (Shader, error) {
	if !p.Visible() {
		return nil, nil
	}
	switch p.Type {
	case model.PaintSolid, "":
		c := Premul(p.Color, p.EffectiveOpacity())
		if c[3] == 0 {
			return nil, nil
		}
		return Solid{C: c}, nil
	case model.PaintLinear:
		return NewLinear(p, w, h, toLocal), nil
	case model.PaintRadial:
		return NewRadial(p, w, h, toLocal), nil
	case model.PaintImage:
		data, ok := images[p.ImageRef]
		if !ok {
			return nil, fmt.Errorf("image %q not found in document", p.ImageRef)
		}
		if cache == nil {
			cache = DefaultCache
		}
		tex, err := cache.Get(p.ImageRef, data)
		if err != nil {
			return nil, fmt.Errorf("image %q: %w", p.ImageRef, err)
		}
		return NewImage(p, tex, w, h, toLocal), nil
	}
	return nil, fmt.Errorf("unknown paint type %q", p.Type)
}
