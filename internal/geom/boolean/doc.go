// Package boolean implements boolean operations (union, subtract,
// intersect and exclude) on filled vector paths.
//
// Curves are flattened into polygons, every vertex is snapped to a fine
// integer grid, and all edges are split against each other until no two
// edges cross or overlap except at shared end points. Coincident edges are
// merged and each remaining edge is classified by the winding numbers of
// every input shape on both of its sides, which makes holes,
// self-intersections, shared edges and identical shapes ordinary cases
// rather than special ones. Kept edges are chained into closed contours
// with the filled area on their left (math orientation), so outer
// contours have a positive shoelace area and holes a negative one.
package boolean
