package content

import (
	"bytes"
	"fmt"

	"designtool/internal/codegen/pdf/writer"
	"designtool/internal/geom"
)

// Builder accumulates the operators of one content stream.
type Builder struct {
	buf   bytes.Buffer
	ctm   geom.Affine
	stack []geom.Affine
}

// New returns an empty builder whose CTM is the identity.
func New() *Builder { return &Builder{ctm: geom.Identity} }

// Bytes returns the operators written so far.
func (b *Builder) Bytes() []byte { return b.buf.Bytes() }

// CTM returns the current transformation relative to the stream's base
// coordinate space.
func (b *Builder) CTM() geom.Affine { return b.ctm }

// Depth returns how many Save calls are not yet restored.
func (b *Builder) Depth() int { return len(b.stack) }

// Save pushes the graphics state (q).
func (b *Builder) Save() {
	b.stack = append(b.stack, b.ctm)
	b.buf.WriteString("q\n")
}

// Restore pops the graphics state (Q). It returns an error when there is
// no matching Save.
func (b *Builder) Restore() error {
	if len(b.stack) == 0 {
		return fmt.Errorf("pdf content: Restore without Save")
	}
	b.ctm = b.stack[len(b.stack)-1]
	b.stack = b.stack[:len(b.stack)-1]
	b.buf.WriteString("Q\n")
	return nil
}

// Concat applies m before the current transformation (cm). Identity
// transforms are skipped.
func (b *Builder) Concat(m geom.Affine) {
	if m == geom.Identity {
		return
	}
	b.ctm = b.ctm.Mul(m)
	b.nums(m.A, m.B, m.C, m.D, m.E, m.F)
	b.buf.WriteString("cm\n")
}

// Raw appends operators verbatim; the caller keeps them balanced.
func (b *Builder) Raw(ops string) { b.buf.WriteString(ops) }

// nums writes numbers each followed by a space.
func (b *Builder) nums(vs ...float64) {
	for _, v := range vs {
		b.buf.WriteString(writer.FormatReal(v))
		b.buf.WriteByte(' ')
	}
}

// name writes a resource name followed by a space.
func (b *Builder) name(n string) {
	writer.Name(n).WritePDF(&b.buf)
	b.buf.WriteByte(' ')
}
