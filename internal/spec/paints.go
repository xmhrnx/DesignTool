package spec

import (
	"fmt"
	"strings"

	"designtool/internal/model"
)

// shadowPresets are named elevations.
var shadowPresets = map[string]model.Effect{
	"sm": model.DropShadow(model.MustColor("#0000001a"), 0, 1, 3, 0),
	"md": model.DropShadow(model.MustColor("#0000001f"), 0, 4, 12, 0),
	"lg": model.DropShadow(model.MustColor("#00000026"), 0, 12, 32, -4),
	"xl": model.DropShadow(model.MustColor("#00000033"), 0, 24, 48, -8),
}

// fills reads a color string, a gradient object or a list of those.
func fills(v any) ([]model.Paint, error) {
	switch x := v.(type) {
	case nil:
		return nil, nil
	case string:
		if x == "" || x == "none" {
			return []model.Paint{}, nil
		}
		c, err := model.ParseColor(x)
		if err != nil {
			return nil, err
		}
		return []model.Paint{model.Solid(c)}, nil
	case map[string]any:
		p, err := gradient(x)
		if err != nil {
			return nil, err
		}
		return []model.Paint{p}, nil
	case []any:
		var out []model.Paint
		for _, e := range x {
			ps, err := fills(e)
			if err != nil {
				return nil, err
			}
			out = append(out, ps...)
		}
		return out, nil
	}
	return nil, fmt.Errorf("fill %v: want a color or a gradient", v)
}

func gradient(m map[string]any) (model.Paint, error) {
	kind, _ := m["type"].(string)
	angle, _ := m["angle"].(float64)
	if _, ok := m["angle"]; !ok {
		angle = 180
	}
	stops, _ := m["stops"].([]any)
	var colors []model.Color
	for _, s := range stops {
		str, ok := s.(string)
		if !ok {
			return model.Paint{}, fmt.Errorf("gradient stops: want color strings")
		}
		c, err := model.ParseColor(str)
		if err != nil {
			return model.Paint{}, err
		}
		colors = append(colors, c)
	}
	if len(colors) < 2 {
		return model.Paint{}, fmt.Errorf("gradient: want at least two stops")
	}
	p := model.LinearGradient(angle, colors...)
	if strings.HasPrefix(strings.ToLower(kind), "radial") {
		p.Type = model.PaintRadial
	}
	return p, nil
}

// shadows reads a preset name, an object or a list.
func shadows(v any) ([]model.Effect, error) {
	switch x := v.(type) {
	case nil:
		return nil, nil
	case string:
		e, ok := shadowPresets[strings.ToLower(x)]
		if !ok {
			return nil, fmt.Errorf("shadow %q: use sm, md, lg, xl or an object", x)
		}
		return []model.Effect{e}, nil
	case map[string]any:
		num := func(k string) float64 { f, _ := x[k].(float64); return f }
		col := model.MustColor("#00000040")
		if s, ok := x["color"].(string); ok {
			c, err := model.ParseColor(s)
			if err != nil {
				return nil, err
			}
			col = c
		}
		e := model.DropShadow(col, num("x"), num("y"), num("blur"), num("spread"))
		if inner, _ := x["inner"].(bool); inner {
			e.Type = model.EffectInnerShadow
		}
		return []model.Effect{e}, nil
	case []any:
		var out []model.Effect
		for _, e := range x {
			s, err := shadows(e)
			if err != nil {
				return nil, err
			}
			out = append(out, s...)
		}
		return out, nil
	}
	return nil, fmt.Errorf("shadow %v", v)
}
