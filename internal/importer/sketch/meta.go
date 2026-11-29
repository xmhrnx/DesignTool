package sketch

import "designtool/internal/importer/sketch/wire"

// oldestVersion is the file format version of Sketch 43, the first
// release that wrote JSON.
const oldestVersion = 88

// meta checks meta.json, which only says which app wrote the file.
func (c *converter) meta() {
	var m wire.Meta
	if err := c.archive.readJSON("meta.json", &m); err != nil {
		c.warnf("meta.json could not be read (%v); the file was imported anyway", err)
		return
	}
	if m.Version > 0 && m.Version < oldestVersion {
		c.warnf("the file was written by Sketch %s (format %d), which is older than supported; some layers may be missing", m.AppVersion, m.Version)
	}
}
