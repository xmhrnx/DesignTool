package boolean

// piece is a directed polygon edge of one shape, in grid units.
type piece struct {
	a, b  pt
	shape int32
}

// box returns the piece's bounds.
func (p piece) box() (minX, minY, maxX, maxY float64) {
	return min(p.a.x, p.b.x), min(p.a.y, p.b.y), max(p.a.x, p.b.x), max(p.a.y, p.b.y)
}
