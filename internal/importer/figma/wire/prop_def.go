package wire

import "encoding/json"

// PropDef is one entry of componentPropertyDefinitions.
type PropDef struct {
	Type           string          `json:"type"` // BOOLEAN, TEXT, INSTANCE_SWAP, VARIANT
	DefaultValue   json.RawMessage `json:"defaultValue"`
	VariantOptions []string        `json:"variantOptions"`
}
