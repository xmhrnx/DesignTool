package html

import "designtool/internal/codegen/common"

// textTag picks an element for a text layer by its font size.
func textTag(el *common.Element, noHeadings bool) string {
	if noHeadings {
		return "p"
	}
	return common.TextTag(el.Style.Text.Size)
}
