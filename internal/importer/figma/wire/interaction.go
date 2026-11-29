package wire

// Interaction is one prototype reaction: a trigger and its actions.
type Interaction struct {
	Trigger *Trigger `json:"trigger"`
	Actions []Action `json:"actions"`
}
