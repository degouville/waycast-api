package handler

import (
	"waycast-go/pkg/response"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	version string
}

func NewHealthHandler(version string) *HealthHandler {
	return &HealthHandler{
		version: version,
	}
}

func (h *HealthHandler) Health(c *gin.Context) {
	response.Health(c, h.version)
}