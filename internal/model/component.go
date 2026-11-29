package model

// PropType is the kind of a component property.
type PropType string

// Component property kinds.
const (
	PropText         PropType = "TEXT"
	PropBoolean      PropType = "BOOLEAN"
	PropInstanceSwap PropType = "INSTANCE_SWAP"
	PropVariant      PropType = "VARIANT"
)

// ComponentPropDef declares a property a component exposes to its
// instances: a text to replace, a layer to show or hide, a nested
// instance to swap.
type ComponentPropDef struct {
	Name    string   `json:"name"`
	Type    PropType `json:"type"`
	Default string   `json:"default,omitempty"`
	Options []string `json:"options,omitempty"` // variants
}
