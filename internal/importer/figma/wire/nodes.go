package wire

// NodesResponse is the response of GET /v1/files/:key/nodes.
type NodesResponse struct {
	Name  string                `json:"name"`
	Nodes map[string]*NodeEntry `json:"nodes"`
}
