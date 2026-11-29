package wire

// StyleMeta describes a shared style listed in a file's styles map.
type StyleMeta struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	StyleType   string `json:"styleType"` // FILL, TEXT, EFFECT, GRID
	Description string `json:"description"`
}
