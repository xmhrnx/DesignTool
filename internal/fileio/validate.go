package fileio

import (
	"fmt"
	"slices"

	"designtool/internal/model"
)

// JSON accepts null entries in arrays of pointers. Reindex and the editor
// require every record to be present, including descendants of a layer.
func validateRecords(d *model.Document) error {
	switch {
	case slices.Contains(d.Pages, nil):
		return fmt.Errorf("null page in design file")
	case slices.Contains(d.Collections, nil):
		return fmt.Errorf("null variable collection in design file")
	case slices.Contains(d.Variables, nil):
		return fmt.Errorf("null variable in design file")
	case slices.Contains(d.Styles, nil):
		return fmt.Errorf("null style in design file")
	case slices.Contains(d.Comments, nil):
		return fmt.Errorf("null comment in design file")
	case slices.Contains(d.Versions, nil):
		return fmt.Errorf("null version in design file")
	}
	for _, p := range d.Pages {
		if err := validateLayers(p.ID, p.Children); err != nil {
			return err
		}
	}
	return nil
}

func validateLayers(parent string, nodes []*model.Node) error {
	for i, n := range nodes {
		if n == nil {
			return fmt.Errorf("null layer at index %d under %q", i, parent)
		}
		if err := validateLayers(n.ID, n.Children); err != nil {
			return err
		}
	}
	return nil
}
