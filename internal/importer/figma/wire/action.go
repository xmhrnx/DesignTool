package wire

// Action is what an interaction does.
type Action struct {
	Type          string      `json:"type"` // NODE, BACK, CLOSE, URL
	DestinationID string      `json:"destinationId"`
	Navigation    string      `json:"navigation"` // NAVIGATE, OVERLAY, SWAP, SCROLL_TO, CHANGE_TO
	Transition    *Transition `json:"transition"`
	URL           string      `json:"url"`
}
