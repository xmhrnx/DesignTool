// Package shading turns gradient paints into PDF shading dictionaries:
// axial (linear) and radial shadings whose colors come from exponential
// interpolation functions stitched together across the gradient stops,
// plus matching grayscale shadings for gradients whose stops vary in
// opacity, used as luminosity soft masks.
package shading
