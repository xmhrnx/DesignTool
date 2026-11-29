package wire

// Path is one fill or stroke geometry path in the node's coordinates.
type Path struct {
	Path        string `json:"path"`
	WindingRule string `json:"windingRule"` // NONZERO or EVENODD
}
