package model

// NodeType is the kind of a layer.
type NodeType string

// Layer kinds.
const (
	TypeFrame        NodeType = "FRAME"
	TypeGroup        NodeType = "GROUP"
	TypeSection      NodeType = "SECTION"
	TypeRectangle    NodeType = "RECTANGLE"
	TypeEllipse      NodeType = "ELLIPSE"
	TypeLine         NodeType = "LINE"
	TypePolygon      NodeType = "POLYGON"
	TypeStar         NodeType = "STAR"
	TypeVector       NodeType = "VECTOR"
	TypeText         NodeType = "TEXT"
	TypeComponent    NodeType = "COMPONENT"
	TypeComponentSet NodeType = "COMPONENT_SET"
	TypeInstance     NodeType = "INSTANCE"
)

// AllNodeTypes lists every layer kind, for schemas and pickers.
var AllNodeTypes = []NodeType{
	TypeFrame, TypeGroup, TypeSection, TypeRectangle, TypeEllipse, TypeLine,
	TypePolygon, TypeStar, TypeVector, TypeText, TypeComponent, TypeComponentSet, TypeInstance,
}

// IsContainer reports whether layers of this kind hold children.
func (t NodeType) IsContainer() bool {
	switch t {
	case TypeFrame, TypeGroup, TypeSection, TypeComponent, TypeComponentSet, TypeInstance:
		return true
	}
	return false
}

// IsFrameLike reports whether the kind has frame features: fills of
// its own, clipping, auto layout and constraints for its children.
func (t NodeType) IsFrameLike() bool {
	switch t {
	case TypeFrame, TypeComponent, TypeComponentSet, TypeInstance, TypeSection:
		return true
	}
	return false
}

// Valid reports whether t is a known kind.
func (t NodeType) Valid() bool {
	for _, k := range AllNodeTypes {
		if k == t {
			return true
		}
	}
	return false
}
