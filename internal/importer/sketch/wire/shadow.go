package wire

// Shadow is a drop or inner shadow.
type Shadow struct {
	IsEnabled       bool             `json:"isEnabled"`
	BlurRadius      float64          `json:"blurRadius"`
	OffsetX         float64          `json:"offsetX"`
	OffsetY         float64          `json:"offsetY"`
	Spread          float64          `json:"spread"`
	Color           *Color           `json:"color"`
	ContextSettings *ContextSettings `json:"contextSettings"`
}
