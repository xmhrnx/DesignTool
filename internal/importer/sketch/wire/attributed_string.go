package wire

// AttributedString is the content of a text layer: the characters and
// their styled runs.
type AttributedString struct {
	String     string            `json:"string"`
	Attributes []StringAttribute `json:"attributes"`
}
