package sketch

import "designtool/internal/model"

// master is an imported symbol master.
type master struct {
	node              *model.Node
	includeBackground bool // the background color shows in instances
}
