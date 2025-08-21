package main

import (
	"fmt"
	"image/color"
	"image/png"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/fogleman/gg"
)

type ImageRequest struct {
	Width  int    `json:"width" binding:"required"`
	Height int    `json:"height" binding:"required"`
	Text   string `json:"text"`
	Color  string `json:"color"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func main() {
	r := gin.Default()

	r.GET("/", rootHandler)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
		})
	})

	r.POST("/generate-image", generateImage)
	
	r.GET("/chart/bar", createBarChart)
	r.GET("/chart/line", createLineChart)
	r.GET("/chart/pie", createPieChart)
	r.GET("/chart/scatter", createScatterChart)
	r.GET("/chart/area", createAreaChart)

	fmt.Println("Starting server on port 8080...")
	r.Run(":8080")
}

func generateImage(c *gin.Context) {
	var req ImageRequest
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid request parameters: " + err.Error(),
		})
		return
	}

	if req.Width <= 0 || req.Width > 2000 {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Width must be between 1 and 2000 pixels",
		})
		return
	}

	if req.Height <= 0 || req.Height > 2000 {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Height must be between 1 and 2000 pixels",
		})
		return
	}

	dc := gg.NewContext(req.Width, req.Height)

	bgColor := color.RGBA{255, 255, 255, 255}
	if req.Color != "" {
		if parsedColor, err := parseColor(req.Color); err == nil {
			bgColor = parsedColor
		}
	}

	dc.SetColor(bgColor)
	dc.Clear()

	if req.Text != "" {
		dc.SetColor(color.RGBA{0, 0, 0, 255})
		
		fontSize := float64(req.Height) / 10
		if fontSize > 72 {
			fontSize = 72
		}
		if fontSize < 12 {
			fontSize = 12
		}
		
		dc.LoadFontFace("/System/Library/Fonts/Arial.ttf", fontSize)
		dc.DrawStringAnchored(req.Text, float64(req.Width)/2, float64(req.Height)/2, 0.5, 0.5)
	}

	c.Header("Content-Type", "image/png")
	c.Header("Content-Disposition", "inline; filename=generated.png")

	if err := png.Encode(c.Writer, dc.Image()); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: "Failed to generate image: " + err.Error(),
		})
		return
	}
}

func parseColor(colorStr string) (color.RGBA, error) {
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