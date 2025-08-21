package service

import (
	"bytes"
	"fmt"
	"image/png"
	"waycast-go/internal/config"
	"waycast-go/internal/domain"
	"waycast-go/pkg/validation"

	"github.com/fogleman/gg"
)

type ImageService interface {
	GenerateImage(req domain.ImageRequest) ([]byte, error)
}

type imageService struct {
	config *config.Config
}

func NewImageService(cfg *config.Config) ImageService {
	return &imageService{config: cfg}
}

func (s *imageService) GenerateImage(req domain.ImageRequest) ([]byte, error) {
	if err := validation.ValidateImageDimensions(
		req.Width, req.Height,
		s.config.Image.MaxWidth, s.config.Image.MaxHeight,
	); err != nil {
		return nil, err
	}

	config := req.ToConfig()
	dc := gg.NewContext(config.Width, config.Height)

	// Set background
	dc.SetColor(config.Background)
	dc.Clear()

	// Draw text if provided
	if config.Text != "" {
		dc.SetColor(config.TextColor)
		
		// Load font with error handling
		err := dc.LoadFontFace(s.config.Image.DefaultFont, config.FontSize)
		if err != nil {
			// Fallback to default font if custom font fails
		}
		
		dc.DrawStringAnchored(
			config.Text,
			float64(config.Width)/2,
			float64(config.Height)/2,
			0.5, 0.5,
		)
	}

	// Encode to PNG
	var buf bytes.Buffer
	if err := png.Encode(&buf, dc.Image()); err != nil {
		return nil, fmt.Errorf("failed to encode image: %w", err)
	}

	return buf.Bytes(), nil
}