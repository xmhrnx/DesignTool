package figma

import (
	"math"

	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// Prototype maps from Figma values to the model's.
var (
	triggers = map[string]model.Trigger{
		"ON_CLICK": model.TriggerClick, "ON_HOVER": model.TriggerHover, "ON_PRESS": model.TriggerPress,
		"ON_DRAG": model.TriggerDrag, "AFTER_TIMEOUT": model.TriggerAfterDelay,
	}
	navigations = map[string]model.ActionKind{
		"": model.ActionNavigate, "NAVIGATE": model.ActionNavigate, "SWAP": model.ActionNavigate,
		"CHANGE_TO": model.ActionNavigate, "OVERLAY": model.ActionOverlay, "SCROLL_TO": model.ActionScrollTo,
	}
	transitions = map[string]model.TransitionKind{
		"DISSOLVE": model.TransitionDissolve, "SMART_ANIMATE": model.TransitionSmart,
		"MOVE_IN": model.TransitionSlideIn, "MOVE_OUT": model.TransitionSlideIn,
		"SLIDE_IN": model.TransitionSlideIn, "SLIDE_OUT": model.TransitionSlideIn,
		"PUSH": model.TransitionPush,
	}
)

// prototype copies interactions, falling back to the legacy
// transitionNodeID, and component property references.
func (c *converter) prototype(n *model.Node, f *wire.Node) {
	c.propRefs(n, f)
	for _, in := range f.Interactions {
		c.interaction(n, in)
	}
	if len(f.Interactions) == 0 && f.TransitionNodeID != "" {
		n.Interactions = append(n.Interactions, model.Interaction{
			Trigger: model.TriggerClick, Action: model.ActionNavigate,
			DestinationID: placeholder + f.TransitionNodeID,
			Transition:    model.TransitionInstant, DurationMs: int(math.Round(f.TransitionDuration)),
		})
	}
}

// interaction converts one reaction into one interaction per action.
func (c *converter) interaction(n *model.Node, in wire.Interaction) {
	trig := model.TriggerClick
	delay := 0
	if in.Trigger != nil {
		t, ok := triggers[in.Trigger.Type]
		if !ok {
			c.count("%d interactions used triggers that are not supported and were skipped")
			return
		}
		trig = t
		delay = int(math.Round(in.Trigger.Timeout * 1000))
	}
	for _, a := range in.Actions {
		mi := model.Interaction{Trigger: trig, DelayMs: delay}
		switch a.Type {
		case "NODE":
			kind, ok := navigations[a.Navigation]
			if !ok || a.DestinationID == "" {
				c.count("%d prototype actions were not supported and were skipped")
				continue
			}
			mi.Action, mi.DestinationID = kind, placeholder+a.DestinationID
		case "BACK":
			mi.Action = model.ActionBack
		case "CLOSE":
			mi.Action = model.ActionClose
		case "URL":
			mi.Action, mi.URL = model.ActionURL, a.URL
		default:
			c.count("%d prototype actions were not supported and were skipped")
			continue
		}
		mi.Transition = model.TransitionInstant
		if t := a.Transition; t != nil {
			if k, ok := transitions[t.Type]; ok {
				mi.Transition = k
			}
			mi.DurationMs = int(math.Round(t.Duration * 1000))
		}
		n.Interactions = append(n.Interactions, mi)
	}
}
