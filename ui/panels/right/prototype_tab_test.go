package right

import "testing"

func TestInteractionKey(t *testing.T) {
	labels, ids := []string{"Home"}, []string{"frame:1"}
	first := interactionKey(0, labels, ids)
	if interactionKey(10, labels, ids) == first {
		t.Error("the eleventh row would edit the first interaction")
	}
	if interactionKey(0, []string{"Renamed"}, ids) == first {
		t.Error("a renamed frame would retain the old destination label")
	}
	if interactionKey(0, labels, []string{"frame:2"}) == first {
		t.Error("a new frame would retain the old destination ID")
	}
}
