package fonts

import (
	"fmt"
	"strings"
	"unicode/utf16"
)

// bfcharLimit is the most entries one beginbfchar section may hold.
const bfcharLimit = 100

// cmapHeader and cmapFooter frame a ToUnicode CMap.
const (
	cmapHeader = `/CIDInit /ProcSet findresource begin
12 dict begin
begincmap
/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def
/CMapName /Adobe-Identity-UCS def
/CMapType 2 def
1 begincodespacerange
<0000> <FFFF>
endcodespacerange
`
	cmapFooter = `endcmap
CMapName currentdict /CMap defineresource pop
end
end
`
)

// toUnicode builds the ToUnicode CMap mapping each used glyph code to
// its character in UTF-16BE.
func (f *Face) toUnicode(gs []uint16) []byte {
	var b strings.Builder
	b.WriteString(cmapHeader)
	var entries []string
	for _, g := range gs {
		r := f.glyphs[g]
		if r == 0 {
			continue
		}
		var hex strings.Builder
		for _, u := range utf16.Encode([]rune{r}) {
			fmt.Fprintf(&hex, "%04X", u)
		}
		entries = append(entries, fmt.Sprintf("<%04X> <%s>", g, hex.String()))
	}
	for i := 0; i < len(entries); i += bfcharLimit {
		chunk := entries[i:min(len(entries), i+bfcharLimit)]
		fmt.Fprintf(&b, "%d beginbfchar\n%s\nendbfchar\n", len(chunk), strings.Join(chunk, "\n"))
	}
	b.WriteString(cmapFooter)
	return []byte(b.String())
}
