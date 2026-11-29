package wire

// NodeEntry is one requested node with the components and styles it uses.
type NodeEntry struct {
	Document   *Node                    `json:"document"`
	Components map[string]ComponentMeta `json:"components"`
	Styles     map[string]StyleMeta     `json:"styles"`
}
