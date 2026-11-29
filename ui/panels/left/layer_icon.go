package left

import "designtool/internal/model"

// layerIcon picks the icon shown before a layer's name.
func layerIcon(n *model.Node) string {
	switch n.Type {
	case model.TypeFrame:
		if n.HasAutoLayout() {
			if n.Layout.Mode == model.LayoutHorizontal {
				return "layout-row"
			}
			return "layout-col"
		}
		return "frame"
	case model.TypeGroup:
		return "group"
	case model.TypeSection:
		return "section"
	case model.TypeRectangle:
		for _, f := range n.Fills {
			if f.Type == model.PaintImage {
				return "image"
			}
		}
		return "rect"
	case model.TypeEllipse:
		return "ellipse"
	case model.TypeLine:
		return "line"
	case model.TypePolygon:
		return "polygon"
	case model.TypeStar:
		return "star"
	case model.TypeVector:
		return "pen"
	case model.TypeText:
		return "text"
	case model.TypeComponent, model.TypeComponentSet:
		return "component"
	case model.TypeInstance:
		return "instance"
	}
	return "rect"
}
