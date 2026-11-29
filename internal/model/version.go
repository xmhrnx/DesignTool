package model

import "time"

// Version is a named snapshot of the document kept in the file: its
// pages, variables and styles (not comments, images or other versions),
// as gzipped JSON.
type Version struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Author  Author    `json:"author"`
	Created time.Time `json:"created"`
	Data    []byte    `json:"data"`
}

// Version finds a saved version by ID.
func (d *Document) Version(id string) *Version {
	for _, v := range d.Versions {
		if v.ID == id {
			return v
		}
	}
	return nil
}
