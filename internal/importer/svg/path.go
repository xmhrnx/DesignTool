package svg

import (
	"designtool/internal/geom"
	"designtool/internal/importer/svg/units"
	"designtool/internal/importer/svg/xmltree"
	"designtool/internal/model"
)

// path converts <path>. Malformed data keeps the segments read before
// the error.
func (c *converter) path(el *xmltree.Element, ctm geom.Affine, st props) *model.Node {
	p, err := geom.ParsePath(el.Attr("d"))
	if err != nil {
		c.warnf("path %q: %v", el.Attr("id"), err)
	}
	if len(p) == 0 {
		return nil
	}
	return c.vectorNode("Path", p, ctm, st, true)
}

// polygon converts <polygon> into a closed, filled VECTOR.
func (c *converter) polygon(el *xmltree.Element, ctm geom.Affine, st props) *model.Node {
	p := pointsPath(el.Attr("points"), true)
	if p == nil {
		return nil
	}
	return c.vectorNode("Polygon", p, ctm, st, true)
}

// polyline converts <polyline> into an open, stroke-only VECTOR.
func (c *converter) polyline(el *xmltree.Element, ctm geom.Affine, st props) *model.Node {
	p := pointsPath(el.Attr("points"), false)
	if p == nil {
		return nil
	}
	return c.vectorNode("Polyline", p, ctm, st, false)
}

// pointsPath builds a path through a points list, nil with fewer than
// two points.
func pointsPath(points string, closed bool) geom.Path {
	nums := units.Numbers(points)
	if len(nums) < 4 {
		return nil
	}
	var p geom.Path
	for i := 0; i+1 < len(nums); i += 2 {
		kind := geom.SegLine
		if i == 0 {
			kind = geom.SegMove
		}
		p = append(p, geom.Segment{Kind: kind, Pts: [3]geom.Vec{{X: nums[i], Y: nums[i+1]}}})
	}
	if closed {
		p = append(p, geom.Segment{Kind: geom.SegClose})
	}
	return p
}
