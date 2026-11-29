package sketch

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"path"

	"designtool/internal/importer/sketch/wire"
)

// errNoImageData is returned for references with neither a path nor
// embedded data.
var errNoImageData = errors.New("no image data")

// image stores the referenced image in doc.Images under the SHA-1 hex
// of its bytes and returns that hash; ok is false (with a warning)
// when the image cannot be read.
func (c *converter) image(ref *wire.FileRef) (string, bool) {
	if ref == nil {
		c.count("%d image fills had no image; gray placeholders were used")
		return "", false
	}
	if h, ok := c.images[ref.Ref]; ok && ref.Ref != "" {
		return h, true
	}
	data, err := c.imageData(ref)
	if err != nil {
		c.warnf("image %s: %v; a gray placeholder was used", ref.Ref, err)
		return "", false
	}
	sum := sha1.Sum(data)
	h := hex.EncodeToString(sum[:])
	if c.doc.Images == nil {
		c.doc.Images = map[string][]byte{}
	}
	c.doc.Images[h] = data
	if ref.Ref != "" {
		c.images[ref.Ref] = h
	}
	return h, true
}

// imageData reads a referenced image from the archive (trying a .png
// extension when the path has none) or decodes embedded data.
func (c *converter) imageData(ref *wire.FileRef) ([]byte, error) {
	err := errNoImageData
	if ref.Ref != "" {
		var data []byte
		if data, err = c.archive.read(ref.Ref); err == nil {
			return data, nil
		}
		if path.Ext(ref.Ref) == "" {
			if data, perr := c.archive.read(ref.Ref + ".png"); perr == nil {
				return data, nil
			}
		}
	}
	if ref.Data != nil && ref.Data.Data != "" {
		data, derr := base64.StdEncoding.DecodeString(ref.Data.Data)
		if derr != nil {
			return nil, fmt.Errorf("embedded data: %w", derr)
		}
		return data, nil
	}
	return nil, err
}
