// Package nodeedit applies partial layer specs for the agent update tool.
package nodeedit

import (
	"encoding/json"

	"designtool/internal/model"
	"designtool/internal/spec"
)

// Args describes an update and remembers which fields were supplied.
type Args struct {
	ID    string    `json:"id"`
	Spec  spec.Node `json:"spec" description:"fields to change, in spec form; type may be omitted; children are ignored"`
	given map[string]json.RawMessage
}

// Keep the keys as supplied. Marshaling the spec again would drop explicit
// zero values such as x:0 and hidden:false because of omitempty.
func (in *Args) UnmarshalJSON(data []byte) error {
	type args Args
	if err := json.Unmarshal(data, (*args)(in)); err != nil {
		return err
	}
	var raw struct {
		Spec map[string]json.RawMessage `json:"spec"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	delete(raw.Spec, "type")
	delete(raw.Spec, "id")
	delete(raw.Spec, "children")
	in.given = raw.Spec
	return nil
}

// Fields returns the node fields in the JSON form expected by patch_node.
func Fields(v *model.Node) (map[string]any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}
