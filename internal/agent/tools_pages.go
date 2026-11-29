package agent

import "designtool/internal/editor"

type pageArgs struct {
	Page string `json:"page" description:"page ID or name"`
}

type addPageArgs struct {
	Name string `json:"name,omitempty"`
}

type renamePageArgs struct {
	Page string `json:"page"`
	Name string `json:"name"`
}

type pageColorArgs struct {
	Page  string `json:"page,omitempty"`
	Color string `json:"color" description:"canvas background, e.g. #f5f5f5"`
}

func (t *tools) pageTools() {
	add(t, "add_page", "Adds a page and makes it current.", func(e *editor.Editor, in addPageArgs) (any, error) {
		p := e.AddPage(in.Name)
		return map[string]string{"id": p.ID, "name": p.Name}, nil
	})
	add(t, "set_page", "Switches the current page.", func(e *editor.Editor, in pageArgs) (any, error) {
		p, err := pageOf(e, in.Page)
		if err != nil {
			return nil, err
		}
		e.SetPage(p.ID)
		return "current page: " + p.Name, nil
	})
	add(t, "rename_page", "Renames a page.", func(e *editor.Editor, in renamePageArgs) (any, error) {
		p, err := pageOf(e, in.Page)
		if err != nil {
			return nil, err
		}
		e.RenamePage(p.ID, in.Name)
		return "renamed", nil
	})
	add(t, "delete_page", "Deletes a page and its layers.", func(e *editor.Editor, in pageArgs) (any, error) {
		p, err := pageOf(e, in.Page)
		if err != nil {
			return nil, err
		}
		return "deleted", e.DeletePage(p.ID)
	})
	add(t, "duplicate_page", "Copies a page with all its layers.", func(e *editor.Editor, in pageArgs) (any, error) {
		p, err := pageOf(e, in.Page)
		if err != nil {
			return nil, err
		}
		np := e.DuplicatePage(p.ID)
		return map[string]string{"id": np.ID, "name": np.Name}, nil
	})
	add(t, "set_page_background", "Sets a page's canvas color.", func(e *editor.Editor, in pageColorArgs) (any, error) {
		p, err := pageOf(e, in.Page)
		if err != nil {
			return nil, err
		}
		c, err := parseColor(in.Color)
		if err != nil {
			return nil, err
		}
		e.SetPageBackground(p.ID, c)
		return "ok", nil
	})
}
