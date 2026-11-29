package svg

import (
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"image"
	_ "image/gif"  // decode sizes of embedded GIFs
	_ "image/jpeg" // decode sizes of embedded JPEGs
	_ "image/png"  // decode sizes of embedded PNGs
	"net/url"
	"strings"

	"designtool/internal/geom"
	"designtool/internal/importer/svg/transform"
	"designtool/internal/importer/svg/units"
	"designtool/internal/importer/svg/xmltree"
	"designtool/internal/model"
)

// image converts <image> with a data: URI into a RECTANGLE filled with
// the image. External references are skipped with a warning.
func (c *converter) image(el *xmltree.Element, ctm geom.Affine, st props) *model.Node {
	href := strings.TrimSpace(el.Attr("href"))
	if !strings.HasPrefix(href, "data:") {
		c.warnf("external image %q was skipped; only data: URIs are imported", href)
		return nil
	}
	mime, data, err := decodeDataURI(href)
	if err != nil {
		c.warnf("embedded image: %v", err)
		return nil
	}
	if strings.Contains(mime, "svg") {
		c.warnf("embedded SVG images are not supported and were skipped")
		return nil
	}
	w := units.LengthOr(el.Attr("width"), c.viewW, 0)
	h := units.LengthOr(el.Attr("height"), c.viewH, 0)
	if w <= 0 || h <= 0 {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			c.warnf("embedded image without a size: %v", err)
			return nil
		}
		w, h = float64(cfg.Width), float64(cfg.Height)
	}
	sum := sha1.Sum(data)
	hash := hex.EncodeToString(sum[:])
	c.images[hash] = data
	x := units.LengthOr(el.Attr("x"), c.viewW, 0)
	y := units.LengthOr(el.Attr("y"), c.viewH, 0)
	n := &model.Node{Type: model.TypeRectangle, Name: "Image"}
	parts, ok := transform.Decompose(ctm)
	if !ok {
		c.warnf("image under a skewing or mirroring transform was placed by its bounds")
		b := ctm.BoundsOf(geom.Rect{X: x, Y: y, W: w, H: h})
		x, y, w, h = b.X, b.Y, b.W, b.H
		parts = transform.Parts{SX: 1, SY: 1}
	}
	placeBox(n, x, y, w, h, parts)
	n.Fills = []model.Paint{{Type: model.PaintImage, ImageRef: hash, ScaleMode: scaleMode(el.Attr("preserveAspectRatio"))}}
	return n
}

// scaleMode maps preserveAspectRatio to an image scale mode.
func scaleMode(par string) model.ScaleMode {
	switch {
	case strings.HasPrefix(strings.TrimSpace(par), "none"):
		return model.ScaleStretch
	case strings.Contains(par, "slice"):
		return model.ScaleFill
	default:
		return model.ScaleFit
	}
}

// decodeDataURI splits "data:[mime][;base64],payload".
func decodeDataURI(uri string) (mime string, data []byte, err error) {
	head, payload, found := strings.Cut(strings.TrimPrefix(uri, "data:"), ",")
	if !found {
		return "", nil, errors.New("malformed data URI")
	}
	mime, _, _ = strings.Cut(head, ";")
	if !strings.HasSuffix(head, ";base64") {
		s, err := url.PathUnescape(payload)
		return mime, []byte(s), err
	}
	clean := strings.Map(func(r rune) rune {
		if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
			return -1
		}
		return r
	}, payload)
	if data, err = base64.StdEncoding.DecodeString(clean); err != nil {
		if data, err = base64.RawStdEncoding.DecodeString(strings.TrimRight(clean, "=")); err != nil {
			return mime, nil, err
		}
	}
	return mime, data, nil
}
