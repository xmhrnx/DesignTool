package tokens

// token is one design token.
type token struct {
	Type        string         `json:"$type"`
	Value       any            `json:"$value"`
	Description string         `json:"$description,omitempty"`
	Extensions  map[string]any `json:"$extensions,omitempty"`
}
