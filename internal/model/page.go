package model

// Page is one canvas of the document.
type Page struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Background Color   `json:"background"`
	Children   []*Node `json:"children"`
	// FlowStarts are the frames prototypes start from.
	FlowStarts []FlowStart `json:"flowStarts,omitempty"`
	rev        uint64
}

// FlowStart names a prototype entry point.
type FlowStart struct {
	NodeID string `json:"nodeId"`
	Name   string `json:"name"`
}

// Rev changes whenever anything on the page changes.
func (p *Page) Rev() uint64 { return p.rev }

// Touch marks the page as changed.
func (p *Page) Touch(rev uint64) { p.rev = rev }

// DefaultCanvas is the background new pages get.
var DefaultCanvas = MustColor("#f5f5f5")
