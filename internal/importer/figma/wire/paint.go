package wire

import "designtool/internal/model"

// Paint is one fill or stroke.
type Paint struct {
	Type                    string       `json:"type"`
	Visible                 *bool        `json:"visible"`
	Opacity                 *float64     `json:"opacity"`
	Color                   *model.Color `json:"color"`
	BlendMode               string       `json:"blendMode"`
	GradientHandlePositions []Vector     `json:"gradientHandlePositions"`
	GradientStops           []ColorStop  `json:"gradientStops"`
	ScaleMode               string       `json:"scaleMode"`
	ImageRef                string       `json:"imageRef"`
}
