// Package codegen exports layers as code: HTML/CSS, React TSX, Giode Go
// source, SVG and design tokens. Export picks the generator for a format
// and returns the files it writes.
package codegen

import (
	"fmt"

	"designtool/internal/codegen/common/naming"
	"designtool/internal/codegen/giode"
	"designtool/internal/codegen/html"
	"designtool/internal/codegen/react"
	"designtool/internal/codegen/svg"
	"designtool/internal/codegen/tokens"
	"designtool/internal/model"
)

// Export generates nodes of doc in format. Tokens export the whole
// document's variables and styles and ignore nodes.
func Export(doc *model.Document, nodes []*model.Node, format Format, opts Options) (Output, error) {
	switch format {
	case FormatHTML, FormatCSS:
		return exportHTML(doc, nodes, format, opts.HTML)
	case FormatReact:
		return exportReact(doc, nodes, opts.React)
	case FormatGiode:
		return exportGiode(doc, nodes, opts.Giode)
	case FormatSVG:
		return exportSVG(doc, nodes, opts.SVG)
	case FormatTokens:
		return exportTokens(doc, opts.Tokens)
	}
	return Output{}, fmt.Errorf("codegen: unknown format %q", format)
}

func exportHTML(doc *model.Document, nodes []*model.Node, format Format, opts html.Options) (Output, error) {
	res, err := html.Generate(doc, nodes, opts)
	if err != nil {
		return Output{}, err
	}
	sheet := opts.Stylesheet
	if sheet == "" {
		sheet = html.DefaultStylesheet
	}
	if format == FormatCSS {
		return Output{Files: []File{{sheet, res.CSS}}, Primary: res.CSS}, nil
	}
	return Output{Files: []File{{"index.html", res.HTML}, {sheet, res.CSS}}, Primary: res.Combined}, nil
}

func exportReact(doc *model.Document, nodes []*model.Node, opts react.Options) (Output, error) {
	res, err := react.Generate(doc, nodes, opts)
	if err != nil {
		return Output{}, err
	}
	out := Output{Files: []File{{res.TSXName, res.TSX}}, Primary: res.TSX}
	if res.CSSName != "" {
		out.Files = append(out.Files, File{res.CSSName, res.CSS})
	}
	return out, nil
}

func exportGiode(doc *model.Document, nodes []*model.Node, opts giode.Options) (Output, error) {
	src, err := giode.Generate(doc, nodes, opts)
	if err != nil {
		return Output{}, err
	}
	pkg := opts.Package
	if pkg == "" {
		pkg = giode.DefaultPackage
	}
	return Output{Files: []File{{pkg + ".go", src}}, Primary: src}, nil
}

func exportSVG(doc *model.Document, nodes []*model.Node, opts svg.Options) (Output, error) {
	src, err := svg.Generate(doc, nodes, opts)
	if err != nil {
		return Output{}, err
	}
	return Output{Files: []File{{naming.KebabCase(nodes[0].Name) + ".svg", src}}, Primary: src}, nil
}

func exportTokens(doc *model.Document, opts tokens.Options) (Output, error) {
	src, err := tokens.Generate(doc, opts)
	if err != nil {
		return Output{}, err
	}
	return Output{Files: []File{{"tokens.json", src}}, Primary: src}, nil
}
