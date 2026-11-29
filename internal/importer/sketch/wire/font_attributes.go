package wire

// FontAttributes names a font by its PostScript name and size.
type FontAttributes struct {
	Name string  `json:"name"`
	Size float64 `json:"size"`
}
