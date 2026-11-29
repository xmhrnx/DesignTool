// Package pdf exports layers as a vector PDF 1.7 file, one page per
// layer, interpreting the model like the headless rasterizer
// (internal/raster): nested transforms, frame clipping, solid, gradient
// and image paints, aligned and dashed strokes, layer opacity and blend
// modes as transparency groups, approximated drop shadows, and text as
// real, selectable text in the embedded Go fonts laid out exactly as the
// rasterizer lays it out.
//
// Not rendered: inner shadows, layer and background blurs. Drop shadows
// are approximated by stacking progressively grown copies of the
// casting shape instead of a Gaussian blur.
package pdf
