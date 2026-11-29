package pdfimage

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // register the PNG decoder

	"designtool/internal/codegen/pdf/writer"
)

// jpegMagic starts every JPEG file.
var jpegMagic = []byte{0xFF, 0xD8, 0xFF}

// Encode converts encoded image bytes to an image XObject.
func Encode(data []byte) (*Image, error) {
	if bytes.HasPrefix(data, jpegMagic) {
		return encodeJPEG(data)
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("pdf image: decode: %w", err)
	}
	return encodeRaster(src)
}

// encodeJPEG wraps JPEG bytes unchanged in a DCTDecode stream.
func encodeJPEG(data []byte) (*Image, error) {
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("pdf image: jpeg header: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, errors.New("pdf image: empty jpeg")
	}
	d := imageDict(cfg.Width, cfg.Height)
	d["Filter"] = writer.Name("DCTDecode")
	switch components(cfg) {
	case 1:
		d["ColorSpace"] = writer.Name("DeviceGray")
	case 4:
		d["ColorSpace"] = writer.Name("DeviceCMYK")
		// Adobe CMYK JPEGs store inverted values.
		d["Decode"] = writer.Reals(1, 0, 1, 0, 1, 0, 1, 0)
	}
	return &Image{Width: cfg.Width, Height: cfg.Height, Stream: writer.NewStream(d, data)}, nil
}

// encodeRaster stores decoded pixels as Flate-compressed RGB and, when
// any pixel is not opaque, a soft mask of the alpha channel.
func encodeRaster(src image.Image) (*Image, error) {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, errors.New("pdf image: empty image")
	}
	nrgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(nrgba, nrgba.Bounds(), src, b.Min, draw.Src)
	rgb := make([]byte, 0, w*h*3)
	alpha := make([]byte, 0, w*h)
	opaque := true
	for y := 0; y < h; y++ {
		row := nrgba.Pix[y*nrgba.Stride : y*nrgba.Stride+w*4]
		for x := 0; x < w; x++ {
			p := row[x*4 : x*4+4]
			rgb = append(rgb, p[0], p[1], p[2])
			alpha = append(alpha, p[3])
			if p[3] != 0xFF {
				opaque = false
			}
		}
	}
	img := &Image{Width: w, Height: h}
	d := imageDict(w, h)
	s, err := writer.NewFlateStream(d, rgb)
	if err != nil {
		return nil, err
	}
	img.Stream = s
	if !opaque {
		md := imageDict(w, h)
		md["ColorSpace"] = writer.Name("DeviceGray")
		m, err := writer.NewFlateStream(md, alpha)
		if err != nil {
			return nil, err
		}
		img.Mask = m
	}
	return img, nil
}

// imageDict is the common image XObject dictionary for 8-bit RGB.
func imageDict(w, h int) writer.Dict {
	return writer.Dict{
		"Type":             writer.Name("XObject"),
		"Subtype":          writer.Name("Image"),
		"Width":            writer.Int(w),
		"Height":           writer.Int(h),
		"ColorSpace":       writer.Name("DeviceRGB"),
		"BitsPerComponent": writer.Int(8),
		// The rasterizer samples images bilinearly.
		"Interpolate": writer.Bool(true),
	}
}

// components returns the number of color channels of a JPEG.
func components(cfg image.Config) int {
	switch cfg.ColorModel {
	case color.GrayModel:
		return 1
	case color.CMYKModel:
		return 4
	}
	return 3
}
