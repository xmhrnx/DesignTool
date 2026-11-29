package spec

import (
	"fmt"
	"strings"

	"designtool/internal/model"
)

// typeAliases maps spec type names to layer kinds.
var typeAliases = map[string]model.NodeType{
	"frame": model.TypeFrame, "group": model.TypeGroup, "section": model.TypeSection,
	"rect": model.TypeRectangle, "rectangle": model.TypeRectangle, "ellipse": model.TypeEllipse,
	"circle": model.TypeEllipse, "line": model.TypeLine, "polygon": model.TypePolygon,
	"star": model.TypeStar, "vector": model.TypeVector, "path": model.TypeVector,
	"text": model.TypeText, "component": model.TypeComponent, "instance": model.TypeInstance,
	"componentset": model.TypeComponentSet, "component_set": model.TypeComponentSet,
}

// NodeType resolves a spec type name ("rect", "FRAME", ...).
func NodeType(s string) (model.NodeType, error) {
	if t, ok := typeAliases[strings.ToLower(s)]; ok {
		return t, nil
	}
	if t := model.NodeType(strings.ToUpper(s)); t.Valid() {
		return t, nil
	}
	return "", fmt.Errorf("unknown layer type %q", s)
}

// size reads a width or height: a number, "hug" or "fill".
func size(v any) (float64, model.Sizing, error) {
	switch x := v.(type) {
	case nil:
		return 0, "", nil
	case float64:
		return x, model.SizingFixed, nil
	case int:
		return float64(x), model.SizingFixed, nil
	case string:
		switch strings.ToLower(x) {
		case "hug", "auto":
			return 0, model.SizingHug, nil
		case "fill", "100%":
			return 0, model.SizingFill, nil
		}
		var f float64
		if _, err := fmt.Sscan(x, &f); err == nil {
			return f, model.SizingFixed, nil
		}
	}
	return 0, "", fmt.Errorf("size %v: want a number, 'hug' or 'fill'", v)
}

// numbers reads a number or a list of numbers.
func numbers(v any) ([]float64, error) {
	switch x := v.(type) {
	case nil:
		return nil, nil
	case float64:
		return []float64{x}, nil
	case int:
		return []float64{float64(x)}, nil
	case []float64:
		return x, nil
	case []any:
		out := make([]float64, len(x))
		for i, e := range x {
			f, ok := e.(float64)
			if !ok {
				return nil, fmt.Errorf("want numbers, got %v", e)
			}
			out[i] = f
		}
		return out, nil
	}
	return nil, fmt.Errorf("want a number or a list of numbers, got %v", v)
}

func padding(v any) (model.Padding, error) {
	n, err := numbers(v)
	if err != nil {
		return model.Padding{}, fmt.Errorf("padding: %w", err)
	}
	switch len(n) {
	case 0:
		return model.Padding{}, nil
	case 1:
		return model.UniformPadding(n[0]), nil
	case 2:
		return model.Padding{Top: n[0], Bottom: n[0], Left: n[1], Right: n[1]}, nil
	case 4:
		return model.Padding{Top: n[0], Right: n[1], Bottom: n[2], Left: n[3]}, nil
	}
	return model.Padding{}, fmt.Errorf("padding: want 1, 2 or 4 numbers")
}

func weight(v any) (int, error) {
	switch x := v.(type) {
	case nil:
		return 0, nil
	case float64:
		return int(x), nil
	case int:
		return x, nil
	case string:
		w := map[string]int{"thin": 100, "light": 300, "regular": 400, "normal": 400, "medium": 500,
			"semibold": 600, "bold": 700, "extrabold": 800, "black": 900}[strings.ToLower(x)]
		if w == 0 {
			return 0, fmt.Errorf("font weight %q", x)
		}
		return w, nil
	}
	return 0, fmt.Errorf("font weight %v", v)
}

func align(s string) model.LayoutAlign {
	switch strings.ToLower(s) {
	case "center", "middle":
		return model.AlignCenter
	case "end", "right", "bottom":
		return model.AlignEnd
	case "between", "space-between", "spacebetween":
		return model.AlignSpaceBetween
	case "stretch":
		return model.AlignStretch
	}
	return model.AlignStart
}

func constraint(s string) model.Constraint {
	switch strings.ToLower(s) {
	case "right", "bottom", "end":
		return model.ConstraintEnd
	case "both", "stretch", "left_right", "top_bottom":
		return model.ConstraintBoth
	case "center":
		return model.ConstraintCenter
	case "scale":
		return model.ConstraintScale
	}
	return model.ConstraintStart
}
