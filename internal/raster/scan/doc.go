// Package scan turns vector paths into anti-aliased coverage masks. Fills
// use an exact-horizontal-coverage scanline rasterizer that supports both
// non-zero and even-odd rules; strokes are expanded to fill outlines with
// github.com/srwiley/rasterx and then filled by the same rasterizer.
package scan
