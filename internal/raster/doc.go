// Package raster is a headless software renderer for design nodes. It
// draws fills (solid, gradients, images), strokes, effects (shadows,
// blurs), clipping, layer opacity and text without a GPU, for PNG export
// and for agents that need to look at a design.
//
// Rendering is split across subpackages: scan (path coverage), mask
// (coverage masks), paint (shaders), canvas (compositing), blur and text
// (fonts and layout). This package walks the node tree.
package raster
