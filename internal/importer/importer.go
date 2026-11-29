// Package importer is the entry point for bringing outside files into a
// design document: it recognizes a file's format so the caller can pick
// the matching importer (svg, figma, sketch) or decoder (fileio, image).
package importer

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
)

// Format names a file format the application can open or import.
type Format string

// Kinds of files Detect recognizes.
const (
	KindUnknown Format = ""
	KindSVG     Format = "svg"
	KindFigma   Format = "figma" // Figma REST API JSON (files or nodes endpoint)
	KindDtool   Format = "dtool" // native design file
	KindPNG     Format = "png"
	KindJPEG    Format = "jpeg"
	KindSketch  Format = "sketch" // Sketch document (a zip of JSON)
)

// sniffLen is how many leading bytes are searched for an <svg tag.
const sniffLen = 4096

// Detect returns the format of a file from its content, falling back to
// the extension of name when the content is not conclusive.
func Detect(name string, data []byte) Format {
	if f := sniff(data); f != KindUnknown {
		return f
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".svg":
		return KindSVG
	case ".dtool":
		return KindDtool
	case ".png":
		return KindPNG
	case ".jpg", ".jpeg":
		return KindJPEG
	case ".json":
		return KindFigma
	case ".sketch":
		return KindSketch
	}
	return KindUnknown
}

// sniff looks at magic numbers and the shape of the content.
func sniff(data []byte) Format {
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return KindPNG
	case bytes.HasPrefix(data, []byte{0xff, 0xd8, 0xff}):
		return KindJPEG
	case bytes.HasPrefix(data, []byte("PK\x03\x04")) && bytes.Contains(data[:min(len(data), 1<<16)], []byte("document.json")):
		return KindSketch
	case bytes.HasPrefix(data, []byte{0x1f, 0x8b}):
		return KindDtool // design files may be gzip-compressed
	}
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	if len(trimmed) == 0 {
		return KindUnknown
	}
	if trimmed[0] == '{' {
		return sniffJSON(trimmed)
	}
	head := trimmed
	if len(head) > sniffLen {
		head = head[:sniffLen]
	}
	if trimmed[0] == '<' && bytes.Contains(bytes.ToLower(head), []byte("<svg")) {
		return KindSVG
	}
	return KindUnknown
}

// sniffJSON tells a native design file from a Figma API response by
// their top-level keys.
func sniffJSON(data []byte) Format {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil {
		return KindUnknown
	}
	if _, ok := top["pages"]; ok {
		if _, ok := top["schema"]; ok {
			return KindDtool
		}
	}
	if _, ok := top["document"]; ok {
		return KindFigma
	}
	if _, ok := top["nodes"]; ok {
		return KindFigma
	}
	return KindUnknown
}
