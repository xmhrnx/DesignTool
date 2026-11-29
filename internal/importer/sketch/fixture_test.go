package sketch

import (
	"archive/zip"
	"bytes"
	"testing"
)

// fixturePNG stands in for an image; the importer does not decode it.
var fixturePNG = []byte("\x89PNG\r\n\x1a\nnot really pixels")

const fixtureDocument = `{
 "_class": "document", "do_objectID": "DOC",
 "pages": [{"_class": "MSJSONFileReference", "_ref_class": "MSImmutablePage", "_ref": "pages/PAGE1"}],
 "layerStyles": {"_class": "sharedStyleContainer", "objects": [
  {"_class": "sharedStyle", "do_objectID": "S1", "name": "Brand fill", "value": {"_class": "style",
   "fills": [{"_class": "fill", "isEnabled": true, "fillType": 0, "color": {"_class": "color", "red": 0, "green": 0.5, "blue": 1, "alpha": 1}}]}}]},
 "layerTextStyles": {"_class": "sharedTextStyleContainer", "objects": [
  {"_class": "sharedStyle", "do_objectID": "TS1", "name": "Heading", "value": {"_class": "style",
   "textStyle": {"_class": "textStyle", "encodedAttributes": {
    "MSAttributedStringFontAttribute": {"_class": "fontDescriptor", "attributes": {"name": "Inter-SemiBold", "size": 20}},
    "MSAttributedStringColorAttribute": {"_class": "color", "red": 0.1, "green": 0.2, "blue": 0.3, "alpha": 1}}}}}]},
 "foreignSymbols": []
}`

const fixtureMeta = `{"app": "com.bohemiancoding.sketch3", "appVersion": "99.1", "version": 146}`

const fixturePage = `{
 "_class": "page", "do_objectID": "PAGE1", "name": "Home",
 "frame": {"_class": "rect", "x": 0, "y": 0, "width": 0, "height": 0},
 "layers": [
  {"_class": "artboard", "do_objectID": "A1", "name": "Screen", "isVisible": true,
   "frame": {"_class": "rect", "x": 0, "y": 0, "width": 375, "height": 812},
   "hasBackgroundColor": true, "backgroundColor": {"_class": "color", "red": 1, "green": 1, "blue": 1, "alpha": 1},
   "layers": [
    {"_class": "rectangle", "do_objectID": "R1", "name": "Card", "sharedStyleID": "S1", "resizingConstraint": 43,
     "frame": {"_class": "rect", "x": 20, "y": 40, "width": 200, "height": 100}, "fixedRadius": 8, "isClosed": true,
     "points": [
      {"_class": "curvePoint", "cornerRadius": 8, "point": "{0, 0}", "curveFrom": "{0, 0}", "curveTo": "{0, 0}", "curveMode": 1},
      {"_class": "curvePoint", "cornerRadius": 8, "point": "{1, 0}", "curveFrom": "{1, 0}", "curveTo": "{1, 0}", "curveMode": 1},
      {"_class": "curvePoint", "cornerRadius": 8, "point": "{1, 1}", "curveFrom": "{1, 1}", "curveTo": "{1, 1}", "curveMode": 1},
      {"_class": "curvePoint", "cornerRadius": 8, "point": "{0, 1}", "curveFrom": "{0, 1}", "curveTo": "{0, 1}", "curveMode": 1}],
     "style": {"_class": "style",
      "fills": [{"_class": "fill", "isEnabled": true, "fillType": 1,
       "gradient": {"_class": "gradient", "gradientType": 0, "from": "{0.5, 0}", "to": "{0.5, 1}", "stops": [
        {"_class": "gradientStop", "position": 0, "color": {"_class": "color", "red": 1, "green": 0, "blue": 0, "alpha": 1}},
        {"_class": "gradientStop", "position": 1, "color": {"_class": "color", "red": 0, "green": 0, "blue": 1, "alpha": 1}}]}}],
      "borders": [{"_class": "border", "isEnabled": true, "fillType": 0, "position": 1, "thickness": 2,
       "color": {"_class": "color", "red": 0, "green": 0, "blue": 0, "alpha": 1}}],
      "borderOptions": {"_class": "borderOptions", "isEnabled": true, "dashPattern": [4, 2], "lineCapStyle": 1, "lineJoinStyle": 2},
      "shadows": [{"_class": "shadow", "isEnabled": true, "blurRadius": 4, "offsetX": 0, "offsetY": 2, "spread": 1,
       "color": {"_class": "color", "red": 0, "green": 0, "blue": 0, "alpha": 0.25},
       "contextSettings": {"_class": "graphicsContextSettings", "blendMode": 0, "opacity": 1}}],
      "blur": {"_class": "blur", "isEnabled": false, "radius": 10, "type": 0}}},
    {"_class": "oval", "do_objectID": "O1", "name": "Dot", "rotation": 30, "isFlippedHorizontal": true,
     "frame": {"_class": "rect", "x": 250, "y": 40, "width": 50, "height": 30},
     "style": {"_class": "style", "contextSettings": {"_class": "graphicsContextSettings", "blendMode": 2, "opacity": 0.5},
      "fills": [{"_class": "fill", "isEnabled": true, "fillType": 0, "color": {"_class": "color", "red": 0, "green": 1, "blue": 0, "alpha": 1}}],
      "blur": {"_class": "blur", "isEnabled": true, "radius": 3, "type": 3}}},
    {"_class": "text", "do_objectID": "T1", "name": "Title", "textBehaviour": 1, "sharedStyleID": "TS1",
     "frame": {"_class": "rect", "x": 20, "y": 160, "width": 200, "height": 24},
     "attributedString": {"_class": "attributedString", "string": "Hello", "attributes": [
      {"_class": "stringAttribute", "location": 0, "length": 5, "attributes": {
       "MSAttributedStringFontAttribute": {"_class": "fontDescriptor", "attributes": {"name": "Inter-SemiBold", "size": 20}},
       "MSAttributedStringColorAttribute": {"_class": "color", "red": 0.1, "green": 0.2, "blue": 0.3, "alpha": 1},
       "kerning": 0.5, "underlineStyle": 1,
       "paragraphStyle": {"_class": "paragraphStyle", "alignment": 2, "minimumLineHeight": 24, "maximumLineHeight": 24}}}]},
     "style": {"_class": "style", "fills": []}},
    {"_class": "shapePath", "do_objectID": "P1", "name": "Wave", "isClosed": false,
     "frame": {"_class": "rect", "x": 20, "y": 200, "width": 100, "height": 50},
     "points": [
      {"_class": "curvePoint", "point": "{0, 1}", "curveFrom": "{0.25, 0}", "curveTo": "{0, 1}", "curveMode": 4, "hasCurveFrom": true, "hasCurveTo": false},
      {"_class": "curvePoint", "point": "{1, 1}", "curveFrom": "{1, 1}", "curveTo": "{0.75, 0}", "curveMode": 4, "hasCurveFrom": false, "hasCurveTo": true}],
     "style": {"_class": "style", "borders": [{"_class": "border", "isEnabled": true, "fillType": 0, "position": 0, "thickness": 3,
      "color": {"_class": "color", "red": 0, "green": 0, "blue": 0, "alpha": 1}}]}},
    {"_class": "group", "do_objectID": "G1", "name": "Icons",
     "frame": {"_class": "rect", "x": 20, "y": 300, "width": 100, "height": 100},
     "layers": [
      {"_class": "shapeGroup", "do_objectID": "SG1", "name": "Ring",
       "frame": {"_class": "rect", "x": 10, "y": 10, "width": 40, "height": 40},
       "style": {"_class": "style", "windingRule": 1,
        "fills": [{"_class": "fill", "isEnabled": true, "fillType": 0, "color": {"_class": "color", "red": 1, "green": 0, "blue": 1, "alpha": 1}}]},
       "layers": [
        {"_class": "oval", "do_objectID": "SG1a", "name": "Outer", "booleanOperation": -1,
         "frame": {"_class": "rect", "x": 0, "y": 0, "width": 40, "height": 40}},
        {"_class": "rectangle", "do_objectID": "SG1b", "name": "Hole", "booleanOperation": 1,
         "frame": {"_class": "rect", "x": 10, "y": 10, "width": 20, "height": 20}}]}]},
    {"_class": "group", "do_objectID": "G2", "name": "Stack",
     "frame": {"_class": "rect", "x": 200, "y": 300, "width": 100, "height": 100},
     "groupLayout": {"_class": "MSImmutableFlexGroupLayout", "flexDirection": 1, "justifyContent": 3, "alignItems": 1, "allGuttersGap": 8},
     "horizontalPadding": 4, "verticalPadding": 6, "layers": []},
    {"_class": "symbolInstance", "do_objectID": "I1", "name": "Buy button", "symbolID": "SYM1",
     "frame": {"_class": "rect", "x": 20, "y": 420, "width": 120, "height": 40},
     "overrideValues": [
      {"_class": "overrideValue", "overrideName": "MT1_stringValue", "value": "Buy"},
      {"_class": "overrideValue", "overrideName": "MT1_textStyle", "value": "TS1"}]},
    {"_class": "bitmap", "do_objectID": "B1", "name": "Photo",
     "frame": {"_class": "rect", "x": 200, "y": 420, "width": 64, "height": 64},
     "image": {"_class": "MSJSONFileReference", "_ref_class": "MSImageData", "_ref": "images/photo.png"}}
   ]},
  {"_class": "symbolMaster", "do_objectID": "M1", "name": "Button", "symbolID": "SYM1",
   "frame": {"_class": "rect", "x": 500, "y": 0, "width": 120, "height": 40},
   "hasBackgroundColor": true, "includeBackgroundColorInInstance": true,
   "backgroundColor": {"_class": "color", "red": 0, "green": 0, "blue": 0, "alpha": 1},
   "layers": [
    {"_class": "text", "do_objectID": "MT1", "name": "Label", "textBehaviour": 0,
     "frame": {"_class": "rect", "x": 10, "y": 10, "width": 100, "height": 20},
     "attributedString": {"_class": "attributedString", "string": "Click", "attributes": [
      {"_class": "stringAttribute", "location": 0, "length": 5, "attributes": {
       "MSAttributedStringFontAttribute": {"_class": "fontDescriptor", "attributes": {"name": "Helvetica-Bold", "size": 14}}}}]}}]}
 ]
}`

// buildSketch zips files into a .sketch archive in memory.
func buildSketch(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// fixtureFiles is the content of the test .sketch file.
func fixtureFiles() map[string][]byte {
	return map[string][]byte{
		"document.json":    []byte(fixtureDocument),
		"meta.json":        []byte(fixtureMeta),
		"pages/PAGE1.json": []byte(fixturePage),
		"images/photo.png": fixturePNG,
	}
}
