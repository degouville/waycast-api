package service

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"waycast-go/internal/config"
	"waycast-go/internal/domain"
	"waycast-go/pkg/validation"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

type ChartService interface {
	CreateChart(req domain.ChartRequest) ([]byte, string, error)
}

type chartService struct {
	config *config.Config
}

func NewChartService(cfg *config.Config) ChartService {
	return &chartService{config: cfg}
}

func (s *chartService) CreateChart(req domain.ChartRequest) ([]byte, string, error) {
	switch req.Type {
	case domain.ChartTypeBar:
		return s.createBarChart(req)
	case domain.ChartTypeLine:
		return s.createLineChart(req)
	case domain.ChartTypePie:
		return s.createPieChart(req)
	case domain.ChartTypeScatter:
		return s.createScatterChart(req)
	case domain.ChartTypeArea:
		return s.createAreaChart(req)
	default:
		return nil, "", fmt.Errorf("unsupported chart type: %s", req.Type)
	}
}

func (s *chartService) createBarChart(req domain.ChartRequest) ([]byte, string, error) {
	data, err := s.parseLabelsAndValues(req)
	if err != nil {
		return nil, "", err
	}

	if req.Format == "svg" {
		svg := s.generateBarSVG(data)
		return []byte(svg), "image/svg+xml", nil
	}

	bar := charts.NewBar()
	bar.SetGlobalOptions(charts.WithTitleOpts(opts.Title{Title: data.Title}))
	bar.SetXAxis(data.Labels).AddSeries("Category A", data.ToBarData())

	return s.renderChart(bar)
}

func (s *chartService) createLineChart(req domain.ChartRequest) ([]byte, string, error) {
	data, err := s.parseLabelsAndValues(req)
	if err != nil {
		return nil, "", err
	}

	if req.Format == "svg" {
		svg := s.generateLineSVG(data)
		return []byte(svg), "image/svg+xml", nil
	}

	line := charts.NewLine()
	line.SetGlobalOptions(charts.WithTitleOpts(opts.Title{Title: data.Title}))
	line.SetXAxis(data.Labels).AddSeries("Category A", data.ToLineData())

	return s.renderChart(line)
}

func (s *chartService) createPieChart(req domain.ChartRequest) ([]byte, string, error) {
	data, err := s.parseLabelsAndValues(req)
	if err != nil {
		return nil, "", err
	}

	if req.Format == "svg" {
		return nil, "", fmt.Errorf("SVG pie charts not implemented yet")
	}

	pie := charts.NewPie()
	pie.SetGlobalOptions(charts.WithTitleOpts(opts.Title{Title: data.Title}))
	pie.AddSeries("pie", data.ToPieData())

	return s.renderChart(pie)
}

func (s *chartService) createScatterChart(req domain.ChartRequest) ([]byte, string, error) {
	data, err := s.parseXYValues(req)
	if err != nil {
		return nil, "", err
	}

	if req.Format == "svg" {
		return nil, "", fmt.Errorf("SVG scatter charts not implemented yet")
	}

	scatter := charts.NewScatter()
	scatter.SetGlobalOptions(charts.WithTitleOpts(opts.Title{Title: data.Title}))
	scatter.AddSeries("scatter", data.ToScatterData())

	return s.renderChart(scatter)
}

func (s *chartService) createAreaChart(req domain.ChartRequest) ([]byte, string, error) {
	data, err := s.parseLabelsAndValues(req)
	if err != nil {
		return nil, "", err
	}

	if req.Format == "svg" {
		return nil, "", fmt.Errorf("SVG area charts not implemented yet")
	}

	line := charts.NewLine()
	line.SetGlobalOptions(charts.WithTitleOpts(opts.Title{Title: data.Title}))
	line.SetXAxis(data.Labels).AddSeries("Category A", data.ToLineData(), 
		charts.WithAreaStyleOpts(opts.AreaStyle{Opacity: 0.2}))

	return s.renderChart(line)
}

func (s *chartService) parseLabelsAndValues(req domain.ChartRequest) (domain.ChartData, error) {
	labels, valueStrs, err := validation.ValidateLabelsAndValues(req.Labels, req.Values)
	if err != nil {
		return domain.ChartData{}, err
	}

	values := make([]float64, len(valueStrs))
	for i, valueStr := range valueStrs {
		value, err := validation.ParseFloat(valueStr)
		if err != nil {
			return domain.ChartData{}, fmt.Errorf("invalid value at position %d: %w", i, err)
		}
		values[i] = value
	}

	return domain.ChartData{
		Title:  req.Title,
		Labels: labels,
		Values: values,
	}, nil
}

func (s *chartService) parseXYValues(req domain.ChartRequest) (domain.ChartData, error) {
	xStrs, yStrs, err := validation.ValidateXYValues(req.XValues, req.YValues)
	if err != nil {
		return domain.ChartData{}, err
	}

	xData := make([]float64, len(xStrs))
	yData := make([]float64, len(yStrs))

	for i, xStr := range xStrs {
		x, err := validation.ParseFloat(xStr)
		if err != nil {
			return domain.ChartData{}, fmt.Errorf("invalid x_value at position %d: %w", i, err)
		}
		xData[i] = x
	}

	for i, yStr := range yStrs {
		y, err := validation.ParseFloat(yStr)
		if err != nil {
			return domain.ChartData{}, fmt.Errorf("invalid y_value at position %d: %w", i, err)
		}
		yData[i] = y
	}

	return domain.ChartData{
		Title: req.Title,
		XData: xData,
		YData: yData,
	}, nil
}

func (s *chartService) renderChart(chart interface{ Render(w io.Writer) error }) ([]byte, string, error) {
	var buf bytes.Buffer
	if err := chart.Render(&buf); err != nil {
		return nil, "", fmt.Errorf("failed to render chart: %w", err)
	}
	return buf.Bytes(), "text/html", nil
}

func (s *chartService) generateBarSVG(data domain.ChartData) string {
	width := s.config.Chart.DefaultWidth
	height := s.config.Chart.DefaultHeight
	barWidth := 40
	spacing := 60
	margin := 50

	svg := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<svg width="%d" height="%d" xmlns="http://www.w3.org/2000/svg">
  <rect width="100%%" height="100%%" fill="white"/>
  <text x="%d" y="25" text-anchor="middle" font-family="Arial" font-size="16" font-weight="bold">%s</text>
`, width, height, width/2, data.Title)

	maxVal := 0.0
	for _, value := range data.Values {
		if value > maxVal {
			maxVal = value
		}
	}

	for i, value := range data.Values {
		barHeight := int((value / maxVal) * float64(height-100))
		x := margin + i*spacing
		y := height - margin - barHeight

		svg += fmt.Sprintf(`  <rect x="%d" y="%d" width="%d" height="%d" fill="#5470c6"/>
  <text x="%d" y="%d" text-anchor="middle" font-family="Arial" font-size="12">%s</text>
`, x, y, barWidth, barHeight, x+barWidth/2, height-margin+15, data.Labels[i])
	}

	svg += `</svg>`
	return svg
}

func (s *chartService) generateLineSVG(data domain.ChartData) string {
	width := s.config.Chart.DefaultWidth
	height := s.config.Chart.DefaultHeight
	margin := 50

	svg := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<svg width="%d" height="%d" xmlns="http://www.w3.org/2000/svg">
  <rect width="100%%" height="100%%" fill="white"/>
  <text x="%d" y="25" text-anchor="middle" font-family="Arial" font-size="16" font-weight="bold">%s</text>
`, width, height, width/2, data.Title)

	maxVal := 0.0
	for _, value := range data.Values {
		if value > maxVal {
			maxVal = value
		}
	}

	if len(data.Values) > 1 {
		points := ""
		for i, value := range data.Values {
			x := margin + i*(width-2*margin)/(len(data.Values)-1)
			y := height - margin - int((value/maxVal)*float64(height-100))
			if i == 0 {
				points = strconv.Itoa(x) + "," + strconv.Itoa(y)
			} else {
				points += " " + strconv.Itoa(x) + "," + strconv.Itoa(y)
			}
		}
		svg += fmt.Sprintf(`  <polyline points="%s" fill="none" stroke="#5470c6" stroke-width="2"/>
`, points)
	}

	svg += `</svg>`
	return svg
}