package common

// Font sizes from which a text reads as a heading.
const (
	h1Size = 32
	h2Size = 24
	h3Size = 20
)

// HeadingLevel returns 1-3 for text large enough to be a heading by font
// size, 0 for body text.
func HeadingLevel(size float64) int {
	switch {
	case size >= h1Size:
		return 1
	case size >= h2Size:
		return 2
	case size >= h3Size:
		return 3
	}
	return 0
}

// TextTag returns "h1"-"h3" or "p" for a text of the given font size.
func TextTag(size float64) string {
	switch HeadingLevel(size) {
	case 1:
		return "h1"
	case 2:
		return "h2"
	case 3:
		return "h3"
	}
	return "p"
}
