package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Details string `json:"details,omitempty"`
}

type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version,omitempty"`
}

func Error(c *gin.Context, statusCode int, err error, code ...string) {
	errResp := ErrorResponse{
		Error: err.Error(),
	}
	
	if len(code) > 0 {
		errResp.Code = code[0]
	}
	
	c.JSON(statusCode, errResp)
}

func BadRequest(c *gin.Context, err error) {
	Error(c, http.StatusBadRequest, err, "VALIDATION_ERROR")
}

func InternalError(c *gin.Context, err error) {
	Error(c, http.StatusInternalServerError, err, "INTERNAL_ERROR")
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, data)
}

func Health(c *gin.Context, version string) {
	c.JSON(http.StatusOK, HealthResponse{
		Status:  "healthy",
		Version: version,
	})
}