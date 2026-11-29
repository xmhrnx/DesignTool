package wire

// ComponentMeta describes a component listed in a file's components map.
type ComponentMeta struct {
	Key            string `json:"key"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	ComponentSetID string `json:"componentSetId"`
}
