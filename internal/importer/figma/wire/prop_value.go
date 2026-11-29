package wire

import "encoding/json"

// PropValue is one entry of an instance's componentProperties.
type PropValue struct {
	Type  string          `json:"type"`
	Value json.RawMessage `json:"value"`
}
