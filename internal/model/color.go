// Package model is the design document: pages, nodes, paints, variables
// and components. It has no UI imports and is shared by the editor, the
// renderer, the importers, the code generators and the AI tools.
package model

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Color is a straight-alpha sRGB color with channels in [0, 1].
// It marshals to JSON as "#RRGGBB" or "#RRGGBBAA".
type Color struct {
	R, G, B, A float64
}

// Common colors.
var (
	White       = Color{1, 1, 1, 1}
	Black       = Color{0, 0, 0, 1}
	Transparent = Color{}
)

// RGB builds an opaque color from 0-255 channels.
func RGB(r, g, b uint8) Color {
	return Color{float64(r) / 255, float64(g) / 255, float64(b) / 255, 1}
}

// ParseColor reads "#rgb", "#rgba", "#rrggbb", "#rrggbbaa", "rgb(r,g,b)",
// "rgba(r,g,b,a)" or "transparent".
func ParseColor(s string) (Color, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "transparent" || s == "none" {
		return Transparent, nil
	}
	if strings.HasPrefix(s, "rgb") {
		return parseRGBFunc(s)
	}
	if named, ok := namedColors[s]; ok {
		s = named
	}
	s = strings.TrimPrefix(s, "#")
	switch len(s) {
	case 3, 4:
		var b strings.Builder
		for _, c := range s {
			b.WriteRune(c)
			b.WriteRune(c)
		}
		s = b.String()
	case 6, 8:
	default:
		return Color{}, fmt.Errorf("color %q: want #rrggbb or #rrggbbaa", s)
	}
	if len(s) == 6 {
		s += "ff"
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return Color{}, fmt.Errorf("color %q: %w", s, err)
	}
	return Color{
		R: float64(v>>24&0xff) / 255, G: float64(v>>16&0xff) / 255,
		B: float64(v>>8&0xff) / 255, A: float64(v&0xff) / 255,
	}, nil
}

// MustColor parses s and returns black on error; for literals in code.
func MustColor(s string) Color {
	c, err := ParseColor(s)
	if err != nil {
		return Black
	}
	return c
}

func parseRGBFunc(s string) (Color, error) {
	open, close := strings.IndexByte(s, '('), strings.IndexByte(s, ')')
	if open < 0 || close < open {
		return Color{}, fmt.Errorf("color %q: bad rgb()", s)
	}
	parts := strings.FieldsFunc(s[open+1:close], func(r rune) bool { return r == ',' || r == ' ' || r == '/' })
	if len(parts) < 3 {
		return Color{}, fmt.Errorf("color %q: bad rgb()", s)
	}
	var ch [4]float64
	ch[3] = 1
	for i := 0; i < len(parts) && i < 4; i++ {
		p := parts[i]
		pct := strings.HasSuffix(p, "%")
		v, err := strconv.ParseFloat(strings.TrimSuffix(p, "%"), 64)
		if err != nil {
			return Color{}, fmt.Errorf("color %q: %w", s, err)
		}
		switch {
		case pct:
			v /= 100
		case i < 3:
			v /= 255
		}
		ch[i] = clamp01(v)
	}
	return Color{ch[0], ch[1], ch[2], ch[3]}, nil
}

// Hex returns "#rrggbb" for opaque colors and "#rrggbbaa" otherwise.
func (c Color) Hex() string {
	r, g, b, a := c.Bytes()
	if a == 255 {
		return fmt.Sprintf("#%02x%02x%02x", r, g, b)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", r, g, b, a)
}

// Bytes returns the channels scaled to 0-255.
func (c Color) Bytes() (r, g, b, a uint8) {
	f := func(v float64) uint8 { return uint8(math.Round(clamp01(v) * 255)) }
	return f(c.R), f(c.G), f(c.B), f(c.A)
}

// WithAlpha returns c with its alpha multiplied by a.
func (c Color) WithAlpha(a float64) Color {
	c.A *= a
	return c
}

// CSS returns the color as a CSS value: hex when opaque, rgba() otherwise.
func (c Color) CSS() string {
	r, g, b, a := c.Bytes()
	if a == 255 {
		return c.Hex()
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", r, g, b, strconv.FormatFloat(math.Round(c.A*1000)/1000, 'f', -1, 64))
}

// MarshalJSON writes the color as a hex string.
func (c Color) MarshalJSON() ([]byte, error) { return json.Marshal(c.Hex()) }

// UnmarshalJSON reads a hex string, a CSS rgb() string, or an object
// {"r","g","b","a"} with channels in [0, 1] (the Figma form).
func (c *Color) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		v, err := ParseColor(s)
		if err != nil {
			return err
		}
		*c = v
		return nil
	}
	var o struct{ R, G, B, A *float64 }
	if err := json.Unmarshal(b, &o); err != nil {
		return fmt.Errorf("color: want a string or {r,g,b,a}: %w", err)
	}
	get := func(p *float64, def float64) float64 {
		if p == nil {
			return def
		}
		return *p
	}
	*c = Color{get(o.R, 0), get(o.G, 0), get(o.B, 0), get(o.A, 1)}
	return nil
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

var namedColors = map[string]string{
	"white": "#ffffff", "black": "#000000", "red": "#ff0000", "green": "#008000",
	"blue": "#0000ff", "gray": "#808080", "grey": "#808080", "yellow": "#ffff00",
	"orange": "#ffa500", "purple": "#800080", "pink": "#ffc0cb", "silver": "#c0c0c0",
	"navy": "#000080", "teal": "#008080", "lime": "#00ff00", "aqua": "#00ffff",
	"cyan": "#00ffff", "magenta": "#ff00ff", "fuchsia": "#ff00ff", "maroon": "#800000",
	"olive": "#808000", "indigo": "#4b0082", "violet": "#ee82ee", "brown": "#a52a2a",
	"gold": "#ffd700", "coral": "#ff7f50", "salmon": "#fa8072", "tomato": "#ff6347",
	"crimson": "#dc143c", "slategray": "#708090", "lightgray": "#d3d3d3", "darkgray": "#a9a9a9",
	"whitesmoke": "#f5f5f5", "skyblue": "#87ceeb", "royalblue": "#4169e1",
}

// Opaque returns c with full alpha.
func (c Color) Opaque() Color {
	c.A = 1
	return c
}
