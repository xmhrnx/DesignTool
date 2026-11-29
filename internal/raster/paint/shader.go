package paint

// Shader produces the color of device pixels.
type Shader interface {
	// Shade writes the colors of pixels (x, y) .. (x+len(dst)-1, y),
	// sampled at pixel centers, into dst.
	Shade(x, y int, dst []Color)
}
