package html

import "html"

// page wraps body in an HTML document whose head ends with headExtra.
func page(title, headExtra, body string) string {
	return "<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n" +
		"<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n" +
		"<title>" + html.EscapeString(title) + "</title>\n" + headExtra + "\n</head>\n<body>\n" +
		body + "</body>\n</html>\n"
}

// linkTag links the stylesheet.
func linkTag(name string) string {
	if name == "" {
		name = DefaultStylesheet
	}
	return `<link rel="stylesheet" href="` + html.EscapeString(name) + `">`
}
