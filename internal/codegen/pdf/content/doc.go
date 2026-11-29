// Package content builds PDF content streams: graphics state, paths,
// clipping, colors, XObjects, shadings and text. The builder tracks the
// current transformation matrix relative to the stream's own coordinate
// space so callers can place patterns, whose matrices are relative to
// that space.
package content
