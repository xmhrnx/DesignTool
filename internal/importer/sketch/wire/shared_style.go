package wire

// SharedStyle is a named layer or text style that layers reference by
// ObjectID through sharedStyleID.
type SharedStyle struct {
	ObjectID string `json:"do_objectID"`
	Name     string `json:"name"`
	Value    Style  `json:"value"`
}
