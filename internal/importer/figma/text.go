package figma

import (
	"math"

	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// Text setting maps from Figma values to the model's.
var (
	textAligns = map[string]model.TextAlign{
		"LEFT": model.TextLeft, "CENTER": model.TextCenter, "RIGHT": model.TextRight, "JUSTIFIED": model.TextJustify,
	}
	textVAligns = map[string]model.TextVAlign{
		"TOP": model.TextTop, "CENTER": model.TextMiddle, "BOTTOM": model.TextBottom,
	}
	textCases = map[string]model.TextCase{
		"ORIGINAL": model.CaseOriginal, "UPPER": model.CaseUpper, "LOWER": model.CaseLower, "TITLE": model.CaseTitle,
	}
	textDecorations = map[string]model.TextDecoration{
		"NONE": model.DecorationNone, "UNDERLINE": model.DecorationUnderline, "STRIKETHROUGH": model.DecorationStrike,
	}
	textResizes = map[string]model.TextAutoResize{
		"NONE": model.TextFixed, "TRUNCATE": model.TextFixed,
		"HEIGHT": model.TextAutoHeight, "WIDTH_AND_HEIGHT": model.TextAutoWidth,
	}
)

// text copies the characters and typography of a TEXT node. Mixed
// styles are flattened to the node's base style.
func (c *converter) text(n *model.Node, f *wire.Node) {
	n.Text = &model.Text{Characters: f.Characters, Style: model.DefaultTextStyle(), AutoResize: model.TextFixed}
	if len(f.CharacterStyleOverrides) > 0 {
		c.count("%d text layers had mixed styles; each was given its base style")
	}
	s := f.Style
	if s == nil {
		return
	}
	ts := &n.Text.Style
	if s.FontFamily != "" {
		ts.FontFamily = s.FontFamily
	}
	if s.FontSize > 0 {
		ts.FontSize = s.FontSize
	}
	if s.FontWeight > 0 {
		ts.FontWeight = int(math.Round(s.FontWeight))
	}
	ts.Italic = s.Italic
	if s.LineHeightUnit != "INTRINSIC_%" {
		ts.LineHeight = s.LineHeightPx
	}
	ts.LetterSpacing = s.LetterSpacing
	if a, ok := textAligns[s.TextAlignHorizontal]; ok {
		ts.Align = a
	}
	if a, ok := textVAligns[s.TextAlignVertical]; ok {
		ts.VAlign = a
	}
	if s.TextCase != "" {
		tc, ok := textCases[s.TextCase]
		if !ok {
			c.count("%d text layers used letter cases that are not supported (small caps)")
		}
		ts.Case = tc
	}
	ts.Decoration = textDecorations[s.TextDecoration]
	if r, ok := textResizes[s.TextAutoResize]; ok {
		n.Text.AutoResize = r
	}
}
