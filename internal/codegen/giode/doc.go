// Package giode generates Go source that builds the layers with the
// Giode UI library (github.com/xmhrnx/giode/v2): auto layout frames become
// giode.Row and giode.Stack, other frames giode.Box with absolutely
// positioned children, texts giode.Text and vector shapes giode.Canvas
// paths. Each exported layer and each main component becomes a function
// returning giode.Element; components take their text and boolean
// properties as parameters. Variables are resolved to literal values.
package giode
