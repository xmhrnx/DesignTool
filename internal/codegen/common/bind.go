package common

import (
	"fmt"

	"designtool/internal/model"
)

// bound resolves the variable bound to prop on n. ok is false when
// nothing is bound.
func (r *Resolver) bound(n *model.Node, prop string, want model.VarType) (val model.Value, id string, ok bool, err error) {
	id = n.Bindings[prop]
	if id == "" {
		return model.Value{}, "", false, nil
	}
	val, v, err := r.doc.ResolveVariable(id, n)
	if err != nil {
		return model.Value{}, "", false, fmt.Errorf("binding %s: %w", prop, err)
	}
	if k := val.Kind(); k != "" && k != want {
		return model.Value{}, "", false, fmt.Errorf("binding %s: variable %q is %s, want %s", prop, v.Name, k, want)
	}
	return val, v.ID, true, nil
}

// boundNumber returns the number bound to prop, or fallback.
func (r *Resolver) boundNumber(n *model.Node, prop string, fallback float64) (float64, string, error) {
	val, id, ok, err := r.bound(n, prop, model.VarNumber)
	if err != nil || !ok {
		return fallback, "", err
	}
	return val.Number, id, nil
}

// boundColor returns the color bound to prop, or fallback.
func (r *Resolver) boundColor(n *model.Node, prop string, fallback model.Color) (model.Color, string, error) {
	val, id, ok, err := r.bound(n, prop, model.VarColor)
	if err != nil || !ok {
		return fallback, "", err
	}
	return val.Color, id, nil
}

// boundString returns the string bound to prop, or fallback.
func (r *Resolver) boundString(n *model.Node, prop, fallback string) (string, error) {
	val, _, ok, err := r.bound(n, prop, model.VarString)
	if err != nil || !ok {
		return fallback, err
	}
	return val.String, nil
}

// paintColor resolves a solid paint's color through its own ColorVar.
func (r *Resolver) paintColor(n *model.Node, p model.Paint) (model.Color, string, error) {
	if p.ColorVar == "" {
		return p.Color, "", nil
	}
	val, v, err := r.doc.ResolveVariable(p.ColorVar, n)
	if err != nil {
		return p.Color, "", fmt.Errorf("paint color: %w", err)
	}
	if k := val.Kind(); k != "" && k != model.VarColor {
		return p.Color, "", fmt.Errorf("paint color: variable %q is %s, want COLOR", v.Name, k)
	}
	return val.Color, v.ID, nil
}
