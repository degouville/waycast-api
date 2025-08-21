package domain

import (
	"fmt"
	"image/color"
	"strconv"
)

type ImageRequest struct {
	Width  int    `json:"width" binding:"required"`
	Height int    `json:"height" binding:"required"`
	Text   string `json:"text"`
	Color  string `json:"color"`
}

type ImageConfig struct {
	Width      int
	Height     int
	Text       string
	Background color.RGBA
	TextColor  color.RGBA
	FontSize   float64
}

func (r ImageRequest) ToConfig() ImageConfig {
	config := ImageConfig{
		Width:     r.Width,
		Height:    r.Height,
		Text:      r.Text,
		TextColor: color.RGBA{0, 0, 0, 255}, // Default black text
	}

	// Calculate font size based on height
	config.FontSize = float64(r.Height) / 10
	if config.FontSize > 72 {
		config.FontSize = 72
	}
	if config.FontSize < 12 {
		config.FontSize = 12
	}

	// Parse background color
	if r.Color != "" {
		if parsedColor, err := ParseColor(r.Color); err == nil {
			config.Background = parsedColor
		} else {
			config.Background = color.RGBA{255, 255, 255, 255} // Default white
		}
	} else {
		config.Background = color.RGBA{255, 255, 255, 255} // Default white
	}

	return config
}

func ParseColor(colorStr string) (color.RGBA, error) {
	// Handle hex colors
	if len(colorStr) == 7 && colorStr[0] == '#' {
		r, err := strconv.ParseInt(colorStr[1:3], 16, 8)
		if err != nil {
			return color.RGBA{}, err
		}
		g, err := strconv.ParseInt(colorStr[3:5], 16, 8)
		if err != nil {
			return color.RGBA{}, err
		}
		b, err := strconv.ParseInt(colorStr[5:7], 16, 8)
		if err != nil {
			return color.RGBA{}, err
		}
		return color.RGBA{uint8(r), uint8(g), uint8(b), 255}, nil
	}

	// Handle named colors
	switch colorStr {
	case "red":
		return color.RGBA{255, 0, 0, 255}, nil
	case "green":
		return color.RGBA{0, 255, 0, 255}, nil
	case "blue":
		return color.RGBA{0, 0, 255, 255}, nil
	case "black":
		return color.RGBA{0, 0, 0, 255}, nil
	case "white":
		return color.RGBA{255, 255, 255, 255}, nil
	default:
		return color.RGBA{255, 255, 255, 255}, fmt.Errorf("unsupported color: %s", colorStr)
	}
}