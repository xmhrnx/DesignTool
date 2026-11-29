package writer

import (
	"bytes"
	"fmt"
)

// writeXref writes a single-section cross-reference table for objects
// 1..len(offsets) plus the free head entry 0. Each entry is exactly 20
// bytes as the format requires.
func writeXref(b *bytes.Buffer, offsets []int) {
	fmt.Fprintf(b, "xref\n0 %d\n", len(offsets)+1)
	b.WriteString("0000000000 65535 f\r\n")
	for _, off := range offsets {
		fmt.Fprintf(b, "%010d 00000 n\r\n", off)
	}
}
