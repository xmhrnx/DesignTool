package font

// Info is what a PostScript font name says about the font.
type Info struct {
	Family string
	Weight int // 100-900
	Italic bool
}
