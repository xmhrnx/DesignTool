// Package assets embeds the app icon and the UI icon set.
package assets

import "embed"

// Icons holds the UI icons, icons/<name>.svg.
//
//go:embed icons/*.svg
var Icons embed.FS

// AppIcon is the 1024 px app icon on its white tile.
//
//go:embed icon.png
var AppIcon []byte

// AppIconSVG is the app icon's source.
//
//go:embed icon.svg
var AppIconSVG []byte
