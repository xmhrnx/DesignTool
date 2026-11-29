package svg

import "designtool/internal/codegen/common/naming"

// nameID turns a layer name into an XML id.
func nameID(name string) string { return naming.KebabCase(name) }
