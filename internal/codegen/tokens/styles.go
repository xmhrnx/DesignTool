package tokens

import (
	"fmt"

	"designtool/internal/codegen/common/format"
	"designtool/internal/model"
)

// stylesGroup is the top-level group holding shared styles.
const stylesGroup = "styles"

// addStyles adds a token per fill, text and effect style.
func addStyles(root *group, doc *model.Document) error {
	for _, s := range doc.Styles {
		tok, ok := styleToken(s)
		if !ok {
			continue
		}
		tok.Description = s.Description
		if err := root.add(splitPath(stylesGroup, s.Name), tok); err != nil {
			return fmt.Errorf("tokens: style %q: %w", s.Name, err)
		}
	}
	return nil
}

// styleToken converts a style; ok is false for styles with no token
// form (grids, image fills, blurs only).
func styleToken(s *model.Style) (token, bool) {
	switch s.Type {
	case model.StyleFill:
		return paintToken(s.Paints)
	case model.StyleText:
		if s.Text == nil {
			return token{}, false
		}
		return typographyToken(*s.Text), true
	case model.StyleEffect:
		return shadowToken(s.Effects)
	}
	return token{}, false
}

// paintToken uses the top visible paint.
func paintToken(paints []model.Paint) (token, bool) {
	for i := len(paints) - 1; i >= 0; i-- {
		p := paints[i]
		if !p.Visible() {
			continue
		}
		switch p.Type {
		case model.PaintSolid:
			return token{Type: "color", Value: p.Color.WithAlpha(p.EffectiveOpacity()).Hex()}, true
		case model.PaintLinear, model.PaintRadial:
			stops := make([]map[string]any, len(p.Stops))
			for j, st := range p.Stops {
				stops[j] = map[string]any{"color": st.Color.Hex(), "position": st.Position}
			}
			return token{Type: "gradient", Value: stops}, true
		}
	}
	return token{}, false
}

// typographyToken writes a composite typography token; line height is
// a multiple of the font size.
func typographyToken(t model.TextStyle) token {
	size := t.EffectiveSize()
	v := map[string]any{
		"fontFamily":    t.FontFamily,
		"fontSize":      dimension(size),
		"fontWeight":    t.EffectiveWeight(),
		"lineHeight":    roundTo(t.EffectiveLineHeight()/size, 1000),
		"letterSpacing": dimension(t.LetterSpacing),
	}
	if t.FontFamily == "" {
		delete(v, "fontFamily")
	}
	return token{Type: "typography", Value: v}
}

// shadowToken writes the visible shadows, one value or a list.
func shadowToken(effects []model.Effect) (token, bool) {
	var list []map[string]any
	for _, e := range effects {
		if e.Hidden || (e.Type != model.EffectDropShadow && e.Type != model.EffectInnerShadow) {
			continue
		}
		sh := map[string]any{
			"color": e.Color.Hex(), "offsetX": dimension(e.OffsetX), "offsetY": dimension(e.OffsetY),
			"blur": dimension(e.Radius), "spread": dimension(e.Spread),
		}
		if e.Type == model.EffectInnerShadow {
			sh["inset"] = true
		}
		list = append(list, sh)
	}
	switch len(list) {
	case 0:
		return token{}, false
	case 1:
		return token{Type: "shadow", Value: list[0]}, true
	}
	return token{Type: "shadow", Value: list}, true
}

// roundTo rounds f to 1/scale.
func roundTo(f, scale float64) float64 {
	return float64(format.Int(f*scale)) / scale
}

// dimension writes a px dimension, always with its unit as the format
// requires.
func dimension(f float64) string { return format.Num(f) + "px" }
