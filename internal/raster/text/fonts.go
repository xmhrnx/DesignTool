package text

import (
	"fmt"
	"sync"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomediumitalic"
	"golang.org/x/image/font/gofont/goregular"
)

// variant identifies one of the embedded Go font faces.
type variant int

const (
	regular variant = iota
	medium
	bold
	italic
	mediumItalic
	boldItalic
	variantCount
)

// fontData holds the TrueType bytes of each variant.
var fontData = [variantCount][]byte{
	regular:      goregular.TTF,
	medium:       gomedium.TTF,
	bold:         gobold.TTF,
	italic:       goitalic.TTF,
	mediumItalic: gomediumitalic.TTF,
	boldItalic:   gobolditalic.TTF,
}

// loaded caches parsed fonts; each is parsed once on first use.
var loaded [variantCount]struct {
	once sync.Once
	font *Font
	err  error
}

// FontFor returns the embedded Go font closest to a CSS weight (100-900,
// 0 meaning 400) and slant: 600 and above is bold, 500 medium, the rest
// regular.
func FontFor(weight int, isItalic bool) (*Font, error) {
	v := regular
	switch {
	case weight >= 600:
		v = bold
	case weight >= 500:
		v = medium
	}
	if isItalic {
		v += italic
	}
	l := &loaded[v]
	l.once.Do(func() {
		l.font, l.err = parseFont(fontData[v])
		if l.err != nil {
			l.err = fmt.Errorf("font variant %d: %w", v, l.err)
		}
	})
	return l.font, l.err
}
