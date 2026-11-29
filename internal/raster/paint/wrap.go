package paint

// wrapMode says what an image shader returns outside the image.
type wrapMode uint8

const (
	// wrapClamp repeats the edge pixels.
	wrapClamp wrapMode = iota
	// wrapNone is transparent outside the image.
	wrapNone
	// wrapRepeat tiles the image.
	wrapRepeat
)
