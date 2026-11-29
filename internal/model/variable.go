package model

import (
	"encoding/json"
	"fmt"
)

// VarType is the type of a variable's values.
type VarType string

// Variable types.
const (
	VarColor   VarType = "COLOR"
	VarNumber  VarType = "FLOAT"
	VarString  VarType = "STRING"
	VarBoolean VarType = "BOOLEAN"
)

// VariableCollection groups variables that share modes (Light/Dark,
// Mobile/Desktop).
type VariableCollection struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Modes       []VariableMode `json:"modes"`
	DefaultMode string         `json:"defaultMode"`
}

// VariableMode is one column of values in a collection.
type VariableMode struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Variable is a named value per mode, bindable to layer properties.
type Variable struct {
	ID           string           `json:"id"`
	CollectionID string           `json:"collectionId"`
	Name         string           `json:"name"` // "/" groups: "color/bg/primary"
	Type         VarType          `json:"type"`
	Values       map[string]Value `json:"values"` // mode ID -> value
	Description  string           `json:"description,omitempty"`
}

// Value is a variable value: exactly one field is meaningful, chosen by
// the variable type. Alias points at another variable instead.
type Value struct {
	Color  Color   `json:"-"`
	Number float64 `json:"-"`
	String string  `json:"-"`
	Bool   bool    `json:"-"`
	Alias  string  `json:"-"`
	kind   VarType
}

// ColorValue, NumberValue, StringValue and BoolValue build values.
func ColorValue(c Color) Value    { return Value{Color: c, kind: VarColor} }
func NumberValue(f float64) Value { return Value{Number: f, kind: VarNumber} }
func StringValue(s string) Value  { return Value{String: s, kind: VarString} }
func BoolValue(b bool) Value      { return Value{Bool: b, kind: VarBoolean} }

// AliasValue points at another variable.
func AliasValue(id string) Value { return Value{Alias: id} }

// Kind returns the value's type, empty for aliases.
func (v Value) Kind() VarType { return v.kind }

// MarshalJSON writes the value as a plain JSON value; colors as hex
// strings, aliases as {"alias": id}.
func (v Value) MarshalJSON() ([]byte, error) {
	switch {
	case v.Alias != "":
		return json.Marshal(map[string]string{"alias": v.Alias})
	case v.kind == VarColor:
		return json.Marshal(map[string]string{"color": v.Color.Hex()})
	case v.kind == VarNumber:
		return json.Marshal(v.Number)
	case v.kind == VarBoolean:
		return json.Marshal(v.Bool)
	default:
		return json.Marshal(v.String)
	}
}

// UnmarshalJSON reads what MarshalJSON writes.
func (v *Value) UnmarshalJSON(b []byte) error {
	var raw any
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	switch x := raw.(type) {
	case float64:
		*v = NumberValue(x)
	case bool:
		*v = BoolValue(x)
	case string:
		*v = StringValue(x)
	case map[string]any:
		if a, ok := x["alias"].(string); ok {
			*v = AliasValue(a)
			return nil
		}
		s, _ := x["color"].(string)
		c, err := ParseColor(s)
		if err != nil {
			return err
		}
		*v = ColorValue(c)
	default:
		return fmt.Errorf("variable value: unsupported %s", b)
	}
	return nil
}

// ParseValue reads a value of type t from a string, as an inspector field
// or an agent would give it.
func ParseValue(t VarType, s string) (Value, error) {
	switch t {
	case VarColor:
		c, err := ParseColor(s)
		return ColorValue(c), err
	case VarNumber:
		var f float64
		_, err := fmt.Sscan(s, &f)
		return NumberValue(f), err
	case VarBoolean:
		return BoolValue(s == "true" || s == "1"), nil
	default:
		return StringValue(s), nil
	}
}

// String formats the value for display.
func (v Value) StringForm() string {
	switch {
	case v.Alias != "":
		return "→ " + v.Alias
	case v.kind == VarColor:
		return v.Color.Hex()
	case v.kind == VarNumber:
		return fmt.Sprint(v.Number)
	case v.kind == VarBoolean:
		return fmt.Sprint(v.Bool)
	}
	return v.String
}

// Bindable properties, the keys of Node.Bindings.
const (
	BindFill         = "fill"
	BindStroke       = "stroke"
	BindRadius       = "cornerRadius"
	BindGap          = "gap"
	BindPadding      = "padding"
	BindOpacity      = "opacity"
	BindWidth        = "width"
	BindHeight       = "height"
	BindText         = "characters"
	BindVisible      = "visible"
	BindFontSize     = "fontSize"
	BindStrokeWeight = "strokeWeight"
)

// BindableProps lists the properties variables can be bound to.
var BindableProps = []string{
	BindFill, BindStroke, BindRadius, BindGap, BindPadding, BindOpacity,
	BindWidth, BindHeight, BindText, BindVisible, BindFontSize, BindStrokeWeight,
}
