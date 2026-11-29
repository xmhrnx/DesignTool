package wire

import "encoding/json"

// OverrideValue is one override of a symbol instance. OverrideName is
// "<layer id>[/<layer id>...]_<property>", such as "1A2B_stringValue";
// Value is a string, or a file reference for images.
type OverrideValue struct {
	OverrideName string          `json:"overrideName"`
	Value        json.RawMessage `json:"value"`
}
