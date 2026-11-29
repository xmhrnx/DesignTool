package wire

// Transform is the top two rows of a 2D affine matrix:
// [[m00, m01, m02], [m10, m11, m12]] maps (x, y) to
// (m00*x + m01*y + m02, m10*x + m11*y + m12).
type Transform [2][3]float64
