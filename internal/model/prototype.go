package model

// Trigger starts an interaction.
type Trigger string

// Triggers.
const (
	TriggerClick      Trigger = "ON_CLICK"
	TriggerHover      Trigger = "ON_HOVER"
	TriggerPress      Trigger = "ON_PRESS"
	TriggerDrag       Trigger = "ON_DRAG"
	TriggerAfterDelay Trigger = "AFTER_TIMEOUT"
)

// ActionKind is what an interaction does.
type ActionKind string

// Actions.
const (
	ActionNavigate ActionKind = "NAVIGATE"
	ActionOverlay  ActionKind = "OVERLAY"
	ActionBack     ActionKind = "BACK"
	ActionClose    ActionKind = "CLOSE"
	ActionURL      ActionKind = "URL"
	ActionScrollTo ActionKind = "SCROLL_TO"
)

// TransitionKind animates a navigation.
type TransitionKind string

// Transitions.
const (
	TransitionInstant  TransitionKind = "INSTANT"
	TransitionDissolve TransitionKind = "DISSOLVE"
	TransitionSlideIn  TransitionKind = "SLIDE_IN"
	TransitionPush     TransitionKind = "PUSH"
	TransitionSmart    TransitionKind = "SMART_ANIMATE"
)

// Interaction links a trigger on a layer to an action.
type Interaction struct {
	Trigger       Trigger        `json:"trigger"`
	DelayMs       int            `json:"delayMs,omitempty"`
	Action        ActionKind     `json:"action"`
	DestinationID string         `json:"destinationId,omitempty"`
	URL           string         `json:"url,omitempty"`
	Transition    TransitionKind `json:"transition,omitempty"`
	DurationMs    int            `json:"durationMs,omitempty"`
}

// ExportFormat is a file format for layer exports.
type ExportFormat string

// Export formats.
const (
	ExportPNG ExportFormat = "PNG"
	ExportSVG ExportFormat = "SVG"
	ExportJPG ExportFormat = "JPG"
)

// ExportSetting is a saved export preset on a layer.
type ExportSetting struct {
	Format ExportFormat `json:"format"`
	Scale  float64      `json:"scale,omitempty"`
	Suffix string       `json:"suffix,omitempty"`
}
