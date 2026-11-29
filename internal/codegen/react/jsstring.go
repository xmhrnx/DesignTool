package react

import (
	"bytes"
	"encoding/json"
)

// jsString quotes s as a JavaScript string literal. JSON strings are
// valid JavaScript; HTML characters are left unescaped for readability.
func jsString(s string) (string, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return "", err
	}
	return string(bytes.TrimRight(b.Bytes(), "\n")), nil
}
