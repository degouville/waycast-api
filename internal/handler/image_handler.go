package handler

import (
	"net/http"
	"waycast-go/internal/domain"
	"waycast-go/internal/service"
	"waycast-go/pkg/response"

	"github.com/gin-gonic/gin"
)

type ImageHandler struct {
	imageService service.ImageService
}

func NewImageHandler(imageService service.ImageService) *ImageHandler {
	return &ImageHandler{
		imageService: imageService,
	}
}

func (h *ImageHandler) GenerateImage(c *gin.Context) {
	var req domain.ImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	imageData, err := h.imageService.GenerateImage(req)
	if err != nil {
		response.BadRequest(c, err)
		return
	}

	c.Header("Content-Type", "image/png")
	c.Header("Content-Disposition", "inline; filename=generated.png")
	c.Data(http.StatusOK, "image/png", imageData)
}