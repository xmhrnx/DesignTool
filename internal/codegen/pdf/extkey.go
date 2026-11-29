package pdf

// extKey identifies a cached graphics state parameter dictionary.
type extKey struct {
	fillAlpha   float64
	strokeAlpha float64
	blend       string
}
