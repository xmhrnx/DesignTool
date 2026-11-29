// Package testdoc builds the small sample document the code generator
// tests share: an auto layout card with a text, a gradient rectangle with
// a shadow, an ellipse, an instance of a button component, an absolutely
// positioned rotated image badge, and variables bound to the fill and gap.
package testdoc

import (
	"designtool/internal/model"
)

// IDs of the sample's layers and variables.
const (
	CardID     = "node:card"
	TitleID    = "node:title"
	HeroID     = "node:hero"
	AvatarID   = "node:avatar"
	ButtonID   = "node:button"
	LabelID    = "node:label"
	InstanceID = "node:inst"
	BadgeID    = "node:badge"
	StarID     = "node:star"
	BrandVarID = "var:brand"
	GapVarID   = "var:gap"
	AliasVarID = "var:accent"
	ImageRef   = "img1"
	LightMode  = "mode:light"
	DarkMode   = "mode:dark"
	ThemeID    = "coll:theme"
)

// pngHeader is enough of a PNG for content sniffing.
var pngHeader = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")

// New returns the sample document and the layers to export (the card).
func New() (*model.Document, []*model.Node) {
	doc := model.NewDocument("Sample")
	addVariables(doc)
	addStyles(doc)
	doc.Images = map[string][]byte{ImageRef: pngHeader}
	button := newButton()
	card := newCard(button)
	doc.Pages[0].Children = []*model.Node{card, button}
	doc.Reindex()
	return doc, []*model.Node{card}
}

func addVariables(doc *model.Document) {
	doc.Collections = []*model.VariableCollection{{
		ID: ThemeID, Name: "Theme", DefaultMode: LightMode,
		Modes: []model.VariableMode{{ID: LightMode, Name: "Light"}, {ID: DarkMode, Name: "Dark"}},
	}}
	doc.Variables = []*model.Variable{
		{ID: BrandVarID, CollectionID: ThemeID, Name: "color/brand", Type: model.VarColor, Values: map[string]model.Value{
			LightMode: model.ColorValue(model.MustColor("#3366ff")),
			DarkMode:  model.ColorValue(model.MustColor("#99bbff")),
		}},
		{ID: AliasVarID, CollectionID: ThemeID, Name: "color/accent", Type: model.VarColor, Values: map[string]model.Value{
			LightMode: model.AliasValue(BrandVarID),
		}},
		{ID: GapVarID, CollectionID: ThemeID, Name: "space/gap", Type: model.VarNumber, Values: map[string]model.Value{
			LightMode: model.NumberValue(12),
			DarkMode:  model.NumberValue(16),
		}},
	}
}

func addStyles(doc *model.Document) {
	ts := model.DefaultTextStyle()
	ts.FontSize, ts.FontWeight = 24, 700
	doc.Styles = []*model.Style{
		{ID: "style:surface", Name: "Surface/Card", Type: model.StyleFill, Paints: []model.Paint{model.SolidHex("#ffffff")}},
		{ID: "style:heading", Name: "Heading", Type: model.StyleText, Text: &ts},
		{ID: "style:shadow", Name: "Elevation/1", Type: model.StyleEffect, Effects: []model.Effect{
			model.DropShadow(model.MustColor("#00000033"), 0, 4, 12, 0),
		}},
	}
}
