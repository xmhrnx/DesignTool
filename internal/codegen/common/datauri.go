package common

import (
	"encoding/base64"
	"fmt"
	"net/http"

	"designtool/internal/model"
)

// ImageDataURI returns a data: URI for image ref of doc.
func ImageDataURI(doc *model.Document, ref string) (string, error) {
	data, ok := doc.Images[ref]
	if !ok || len(data) == 0 {
		return "", fmt.Errorf("image %q is not in the document", ref)
	}
	mime := http.DetectContentType(data)
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}
