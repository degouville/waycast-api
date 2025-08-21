package handler

import (
	"net/http"
	"waycast-go/internal/domain"
	"waycast-go/internal/service"
	"waycast-go/pkg/response"

	"github.com/gin-gonic/gin"
)

type ChartHandler struct {
	chartService service.ChartService
}

func NewChartHandler(chartService service.ChartService) *ChartHandler {
	return &ChartHandler{
		chartService: chartService,
	}
}

func (h *ChartHandler) CreateBarChart(c *gin.Context) {
	h.handleChartRequest(c, domain.ChartTypeBar)
}

func (h *ChartHandler) CreateLineChart(c *gin.Context) {
	h.handleChartRequest(c, domain.ChartTypeLine)
}

func (h *ChartHandler) CreatePieChart(c *gin.Context) {
	h.handleChartRequest(c, domain.ChartTypePie)
}

func (h *ChartHandler) CreateScatterChart(c *gin.Context) {
	h.handleChartRequest(c, domain.ChartTypeScatter)
}

func (h *ChartHandler) CreateAreaChart(c *gin.Context) {
	h.handleChartRequest(c, domain.ChartTypeArea)
}

func (h *ChartHandler) handleChartRequest(c *gin.Context, chartType domain.ChartType) {
	var req domain.ChartRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	req.Type = chartType
	if req.Title == "" {
		req.Title = string(chartType) + " Chart"
	}
	if req.Format == "" {
		req.Format = "html"
	}

	data, contentType, err := h.chartService.CreateChart(req)
	if err != nil {
		response.BadRequest(c, err)
		return
	}

	c.Header("Content-Type", contentType)
	c.Data(http.StatusOK, contentType, data)
}