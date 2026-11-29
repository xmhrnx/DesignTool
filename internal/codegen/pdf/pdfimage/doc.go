// Package pdfimage encodes PNG and JPEG bytes as PDF image XObjects:
// JPEG data passes through with DCTDecode, everything else is decoded to
// 8-bit RGB compressed with Flate plus a grayscale soft mask for alpha.
package pdfimage
