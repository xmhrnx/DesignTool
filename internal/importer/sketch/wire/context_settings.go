package wire

// ContextSettings holds the opacity and blend mode of a layer or paint.
type ContextSettings struct {
	BlendMode int      `json:"blendMode"`
	Opacity   *float64 `json:"opacity"`
}
