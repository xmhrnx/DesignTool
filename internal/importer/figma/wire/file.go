package wire

// File is the response of GET /v1/files/:key.
type File struct {
	Name       string                   `json:"name"`
	Document   *Node                    `json:"document"`
	Components map[string]ComponentMeta `json:"components"`
	Styles     map[string]StyleMeta     `json:"styles"`
}
