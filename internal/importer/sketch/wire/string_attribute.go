package wire

// StringAttribute styles the characters [Location, Location+Length).
type StringAttribute struct {
	Location   int            `json:"location"`
	Length     int            `json:"length"`
	Attributes TextAttributes `json:"attributes"`
}
