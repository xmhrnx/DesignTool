package content

// Line cap styles (J).
const (
	CapButt   = 0
	CapRound  = 1
	CapSquare = 2
)

// Line join styles (j).
const (
	JoinMiter = 0
	JoinRound = 1
	JoinBevel = 2
)

// LineWidth sets the stroke width (w).
func (b *Builder) LineWidth(w float64) {
	b.nums(w)
	b.buf.WriteString("w\n")
}

// LineCap sets the cap style (J).
func (b *Builder) LineCap(c int) {
	b.nums(float64(c))
	b.buf.WriteString("J\n")
}

// LineJoin sets the join style (j).
func (b *Builder) LineJoin(j int) {
	b.nums(float64(j))
	b.buf.WriteString("j\n")
}

// MiterLimit sets the miter limit (M).
func (b *Builder) MiterLimit(m float64) {
	b.nums(m)
	b.buf.WriteString("M\n")
}

// Dash sets the dash pattern and phase (d); an empty pattern is solid.
func (b *Builder) Dash(pattern []float64, phase float64) {
	b.buf.WriteByte('[')
	for i, v := range pattern {
		if i > 0 {
			b.buf.WriteByte(' ')
		}
		b.buf.WriteString(formatNum(v))
	}
	b.buf.WriteString("] ")
	b.nums(phase)
	b.buf.WriteString("d\n")
}

// ExtGState applies a named graphics state parameter dictionary (gs).
func (b *Builder) ExtGState(name string) {
	b.name(name)
	b.buf.WriteString("gs\n")
}

// XObject paints a named image or form XObject (Do).
func (b *Builder) XObject(name string) {
	b.name(name)
	b.buf.WriteString("Do\n")
}

// Shade paints a named shading over the current clip (sh).
func (b *Builder) Shade(name string) {
	b.name(name)
	b.buf.WriteString("sh\n")
}
