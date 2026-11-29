package sketch

import (
	"designtool/internal/importer/sketch/font"
	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// Text attribute values mapped to the model's.
var (
	textAligns = map[int]model.TextAlign{
		wire.AlignLeft: model.TextLeft, wire.AlignRight: model.TextRight, wire.AlignCenter: model.TextCenter,
		wire.AlignJustified: model.TextJustify, wire.AlignNatural: model.TextLeft,
	}
	textVAligns = map[int]model.TextVAlign{
		wire.VAlignTop: model.TextTop, wire.VAlignMiddle: model.TextMiddle, wire.VAlignBottom: model.TextBottom,
	}
	textCases = map[int]model.TextCase{
		wire.TransformNone: "", wire.TransformUpper: model.CaseUpper, wire.TransformLower: model.CaseLower,
	}
)

// typography converts text attributes: family and weight from the
// PostScript font name, size, kerning as letter spacing, alignment,
// line height, decoration and letter case.
func (c *converter) typography(a *wire.TextAttributes) model.TextStyle {
	ts := model.DefaultTextStyle()
	if f := a.Font; f != nil {
		if f.Attributes.Name != "" {
			info := font.Parse(f.Attributes.Name)
			ts.FontFamily, ts.FontWeight, ts.Italic = info.Family, info.Weight, info.Italic
		}
		if f.Attributes.Size > 0 {
			ts.FontSize = f.Attributes.Size
		}
	}
	if a.Kerning != nil {
		ts.LetterSpacing = *a.Kerning
	}
	if ps := a.ParagraphStyle; ps != nil {
		if ps.Alignment != nil {
			if al, ok := textAligns[*ps.Alignment]; ok {
				ts.Align = al
			}
		}
		ts.LineHeight = max(ps.MinimumLineHeight, ps.MaximumLineHeight)
	}
	if va, ok := textVAligns[a.VerticalAlignment]; ok {
		ts.VAlign = va
	}
	switch {
	case a.Underline != 0:
		ts.Decoration = model.DecorationUnderline
	case a.Strikethrough != 0:
		ts.Decoration = model.DecorationStrike
	}
	tc, ok := textCases[a.TextTransform]
	if !ok {
		c.count("%d text styles used letter cases that are not supported")
	}
	ts.Case = tc
	return ts
}
