// Package theme holds the app's light and dark palettes and the shared
// style values the panels use.
package theme

import "github.com/xmhrnx/giode/v2"

// Accent is the selection and focus color, the same in both modes.
const Accent = "#5546ff"

// Guide is the color of snapping guides and measurements.
const Guide = "#ff3d71"

// Component is the color of component outlines and labels.
const Component = "#9747ff"

// light and dark are the palettes; Custom names are used as
// "theme.<name>" in styles.
var (
	light = giode.Palette{
		Primary: Accent, Secondary: "#6b6b76", Background: "#ffffff", Surface: "#ffffff",
		Text: "#1c1c22", Border: "#e7e7ec", OnPrimary: "#ffffff", Muted: "#6e6e78", Accent: Accent,
		Success: "#16a34a", Warning: "#d97706", Danger: "#e5484d", Info: "#0284c7",
		Custom: map[string]giode.Color{
			"panel": "#ffffff", "chrome": "#ffffff", "hover": "#f2f2f5", "active": "#ecebff",
			"field": "#f4f4f6", "fieldHover": "#ececf0", "divider": "#ededf1", "subtle": "#9a9aa5",
			"canvas": "#f5f5f7", "code": "#f7f7f9", "tooltip": "#1c1c22", "onTooltip": "#ffffff",
		},
	}
	dark = giode.Palette{
		Primary: "#7b6cff", Secondary: "#a1a1ab", Background: "#1b1b1f", Surface: "#232328",
		Text: "#ececf1", Border: "#34343b", OnPrimary: "#ffffff", Muted: "#a0a0aa", Accent: "#7b6cff",
		Success: "#22c55e", Warning: "#f59e0b", Danger: "#ef5d62", Info: "#38bdf8",
		Custom: map[string]giode.Color{
			"panel": "#232328", "chrome": "#1f1f24", "hover": "#2d2d33", "active": "#34305e",
			"field": "#2c2c32", "fieldHover": "#33333a", "divider": "#303036", "subtle": "#76767f",
			"canvas": "#1a1a1d", "code": "#1d1d21", "tooltip": "#ececf1", "onTooltip": "#1b1b1f",
		},
	}
)

// Install sets the palettes for both modes.
func Install() {
	giode.SetPalette(giode.ModeLight, light)
	giode.SetPalette(giode.ModeDark, dark)
}

// Dark reports whether the dark mode is on.
func Dark() bool { return giode.CurrentMode() == giode.ModeDark }

// ApplyMode switches between the dark and light palettes.
func ApplyMode(dark bool) {
	if dark {
		giode.SetMode(giode.ModeDark)
	} else {
		giode.SetMode(giode.ModeLight)
	}
}
