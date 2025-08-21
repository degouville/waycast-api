package main

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

func validateLabelsAndValues(labelsStr, valuesStr string) ([]string, []string, error) {
	if labelsStr == "" || valuesStr == "" {
		return nil, nil, &ValidationError{"labels and values query parameters are required"}
	}

	labels := strings.Split(labelsStr, ",")
	valueStrs := strings.Split(valuesStr, ",")

	if len(labels) != len(valueStrs) {
		return nil, nil, &ValidationError{"labels and values must have the same length"}
	}

	return labels, valueStrs, nil
}

func parseFloat(valueStr string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(valueStr), 64)
}

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func rootHandler(c *gin.Context) {
	html := `<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <title>Waycast Go API</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            max-width: 800px;
            margin: 50px auto;
            padding: 20px;
            background-color: #f5f5f5;
        }
        .container {
            background: white;
            padding: 30px;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        h1 {
            color: #333;
            text-align: center;
            margin-bottom: 30px;
        }
        h2 {
            color: #666;
            border-bottom: 2px solid #eee;
            padding-bottom: 10px;
        }
        .endpoint {
            background: #f8f9fa;
            padding: 15px;
            margin: 10px 0;
            border-radius: 5px;
            border-left: 4px solid #007bff;
        }
        .method {
            font-weight: bold;
            color: #28a745;
        }
        .method.post {
            color: #ffc107;
        }
        .url {
            font-family: monospace;
            background: #e9ecef;
            padding: 2px 6px;
            border-radius: 3px;
        }
        .description {
            color: #666;
            font-style: italic;
            margin-top: 5px;
        }
        a {
            text-decoration: none;
            color: #007bff;
        }
        a:hover {
            text-decoration: underline;
        }
        .example {
            margin-top: 5px;
            font-size: 0.9em;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🚀 Waycast Go API</h1>
        <p style="text-align: center; color: #666;">Image Generation & Interactive Charts API</p>

        <h2>📊 Chart Endpoints</h2>
        
        <div class="endpoint">
            <span class="method">GET</span>
            <a href="/chart/bar?title=Sample%20Bar%20Chart&labels=Jan,Feb,Mar,Apr&values=100,150,120,200" class="url">/chart/bar</a>
            <div class="description">Generate interactive bar charts</div>
            <div class="example">Example: <a href="/chart/bar?title=Monthly%20Sales&labels=Jan,Feb,Mar,Apr&values=100,150,120,200">Monthly Sales Chart</a> | <a href="/chart/bar?title=Monthly%20Sales&labels=Jan,Feb,Mar,Apr&values=100,150,120,200&format=svg">SVG</a></div>
        </div>

        <div class="endpoint">
            <span class="method">GET</span>
            <a href="/chart/line?title=Temperature%20Trend&labels=Mon,Tue,Wed,Thu,Fri&values=22,25,23,28,26" class="url">/chart/line</a>
            <div class="description">Generate interactive line charts</div>
            <div class="example">Example: <a href="/chart/line?title=Temperature%20Trend&labels=Mon,Tue,Wed,Thu,Fri&values=22,25,23,28,26">Temperature Trend</a> | <a href="/chart/line?title=Temperature%20Trend&labels=Mon,Tue,Wed,Thu,Fri&values=22,25,23,28,26&format=svg">SVG</a></div>
        </div>

        <div class="endpoint">
            <span class="method">GET</span>
            <a href="/chart/pie?title=Browser%20Share&labels=Chrome,Firefox,Safari,Edge&values=65,20,10,5" class="url">/chart/pie</a>
            <div class="description">Generate interactive pie charts</div>
            <div class="example">Example: <a href="/chart/pie?title=Browser%20Share&labels=Chrome,Firefox,Safari,Edge&values=65,20,10,5">Browser Share</a> | <a href="/chart/pie?title=Browser%20Share&labels=Chrome,Firefox,Safari,Edge&values=65,20,10,5&format=svg">SVG</a></div>
        </div>

        <div class="endpoint">
            <span class="method">GET</span>
            <a href="/chart/scatter?title=Data%20Points&x_values=1,2,3,4,5&y_values=2,4,1,8,5" class="url">/chart/scatter</a>
            <div class="description">Generate interactive scatter plots</div>
            <div class="example">Example: <a href="/chart/scatter?title=Data%20Points&x_values=1,2,3,4,5&y_values=2,4,1,8,5">Data Points</a> | <a href="/chart/scatter?title=Data%20Points&x_values=1,2,3,4,5&y_values=2,4,1,8,5&format=svg">SVG</a></div>
        </div>

        <div class="endpoint">
            <span class="method">GET</span>
            <a href="/chart/area?title=Growth%20Chart&labels=Q1,Q2,Q3,Q4&values=10,20,30,40" class="url">/chart/area</a>
            <div class="description">Generate interactive area charts</div>
            <div class="example">Example: <a href="/chart/area?title=Growth%20Chart&labels=Q1,Q2,Q3,Q4&values=10,20,30,40">Growth Chart</a> | <a href="/chart/area?title=Growth%20Chart&labels=Q1,Q2,Q3,Q4&values=10,20,30,40&format=svg">SVG</a></div>
        </div>

        <h2>🖼️ Image Generation</h2>
        
        <div class="endpoint">
            <span class="method post">POST</span>
            <span class="url">/generate-image</span>
            <div class="description">Generate custom images with text and colors</div>
            <div class="example">Send JSON: {"width": 400, "height": 300, "text": "Hello", "color": "blue"}</div>
        </div>

        <h2>🔧 System</h2>
        
        <div class="endpoint">
            <span class="method">GET</span>
            <a href="/health" class="url">/health</a>
            <div class="description">Health check endpoint</div>
            <div class="example">Returns: {"status": "healthy"}</div>
        </div>

        <h2>📖 Parameters</h2>
        <ul>
            <li><strong>Chart Parameters:</strong> title (optional), labels/values (required), x_values/y_values (scatter only), format (optional: html or svg)</li>
            <li><strong>Image Parameters:</strong> width, height (required), text, color (optional)</li>
            <li><strong>Supported Colors:</strong> red, green, blue, black, white, or hex (#ff0000)</li>
            <li><strong>Output Formats:</strong> HTML (interactive charts) or SVG (static vector graphics)</li>
        </ul>

        <div style="text-align: center; margin-top: 30px; color: #666;">
            <p>Built with Go, Gin, and go-echarts 🎯</p>
        </div>
    </div>
</body>
</html>`

	c.Header("Content-Type", "text/html")
	c.String(http.StatusOK, html)
}

func createBarChart(c *gin.Context) {
	title := c.DefaultQuery("title", "Bar Chart")
	labelsStr := c.Query("labels")
	valuesStr := c.Query("values")

	labels, valueStrs, err := validateLabelsAndValues(labelsStr, valuesStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	var items []opts.BarData
	for _, valueStr := range valueStrs {
		value, err := parseFloat(valueStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "invalid value: " + valueStr,
			})
			return
		}
		items = append(items, opts.BarData{Value: value})
	}

	bar := charts.NewBar()
	bar.SetGlobalOptions(charts.WithTitleOpts(opts.Title{
		Title: title,
	}))

	bar.SetXAxis(labels).
		AddSeries("Category A", items)

	format := c.DefaultQuery("format", "html")
	if format == "svg" {
		c.Header("Content-Type", "image/svg+xml")
		generateBarSVG(c, title, labels, items)
	} else {
		c.Header("Content-Type", "text/html")
		bar.Render(c.Writer)
	}
}

func createLineChart(c *gin.Context) {
	title := c.DefaultQuery("title", "Line Chart")
	labelsStr := c.Query("labels")
	valuesStr := c.Query("values")

	labels, valueStrs, err := validateLabelsAndValues(labelsStr, valuesStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	var items []opts.LineData
	for _, valueStr := range valueStrs {
		value, err := parseFloat(valueStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "invalid value: " + valueStr,
			})
			return
		}
		items = append(items, opts.LineData{Value: value})
	}

	line := charts.NewLine()
	line.SetGlobalOptions(charts.WithTitleOpts(opts.Title{
		Title: title,
	}))

	line.SetXAxis(labels).
		AddSeries("Category A", items)

	format := c.DefaultQuery("format", "html")
	if format == "svg" {
		c.Header("Content-Type", "image/svg+xml")
		generateLineSVG(c, title, labels, items)
	} else {
		c.Header("Content-Type", "text/html")
		line.Render(c.Writer)
	}
}

func createPieChart(c *gin.Context) {
	title := c.DefaultQuery("title", "Pie Chart")
	labelsStr := c.Query("labels")
	valuesStr := c.Query("values")

	labels, valueStrs, err := validateLabelsAndValues(labelsStr, valuesStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	var items []opts.PieData
	for i, valueStr := range valueStrs {
		value, err := parseFloat(valueStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "invalid value: " + valueStr,
			})
			return
		}
		items = append(items, opts.PieData{
			Name:  strings.TrimSpace(labels[i]),
			Value: value,
		})
	}

	pie := charts.NewPie()
	pie.SetGlobalOptions(charts.WithTitleOpts(opts.Title{
		Title: title,
	}))

	pie.AddSeries("pie", items)

	format := c.DefaultQuery("format", "html")
	if format == "svg" {
		c.Header("Content-Type", "image/svg+xml")
		c.String(http.StatusOK, "SVG pie charts not implemented yet")
	} else {
		c.Header("Content-Type", "text/html")
		pie.Render(c.Writer)
	}
}

func createScatterChart(c *gin.Context) {
	title := c.DefaultQuery("title", "Scatter Chart")
	xValuesStr := c.Query("x_values")
	yValuesStr := c.Query("y_values")

	if xValuesStr == "" || yValuesStr == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "x_values and y_values query parameters are required",
		})
		return
	}

	xValueStrs := strings.Split(xValuesStr, ",")
	yValueStrs := strings.Split(yValuesStr, ",")

	if len(xValueStrs) != len(yValueStrs) {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "x_values and y_values must have the same length",
		})
		return
	}

	var items []opts.ScatterData
	for i, xValueStr := range xValueStrs {
		xValue, err := parseFloat(xValueStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "invalid x_value: " + xValueStr,
			})
			return
		}

		yValue, err := parseFloat(yValueStrs[i])
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "invalid y_value: " + yValueStrs[i],
			})
			return
		}

		items = append(items, opts.ScatterData{Value: []interface{}{xValue, yValue}})
	}

	scatter := charts.NewScatter()
	scatter.SetGlobalOptions(charts.WithTitleOpts(opts.Title{
		Title: title,
	}))

	scatter.AddSeries("scatter", items)

	format := c.DefaultQuery("format", "html")
	if format == "svg" {
		c.Header("Content-Type", "image/svg+xml")
		c.String(http.StatusOK, "SVG scatter charts not implemented yet")
	} else {
		c.Header("Content-Type", "text/html")
		scatter.Render(c.Writer)
	}
}

func createAreaChart(c *gin.Context) {
	title := c.DefaultQuery("title", "Area Chart")
	labelsStr := c.Query("labels")
	valuesStr := c.Query("values")

	labels, valueStrs, err := validateLabelsAndValues(labelsStr, valuesStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	var items []opts.LineData
	for _, valueStr := range valueStrs {
		value, err := parseFloat(valueStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "invalid value: " + valueStr,
			})
			return
		}
		items = append(items, opts.LineData{Value: value})
	}

	line := charts.NewLine()
	line.SetGlobalOptions(charts.WithTitleOpts(opts.Title{
		Title: title,
	}))

	line.SetXAxis(labels).
		AddSeries("Category A", items, charts.WithAreaStyleOpts(opts.AreaStyle{
			Opacity: 0.2,
		}))

	format := c.DefaultQuery("format", "html")
	if format == "svg" {
		c.Header("Content-Type", "image/svg+xml")
		c.String(http.StatusOK, "SVG area charts not implemented yet")
	} else {
		c.Header("Content-Type", "text/html")
		line.Render(c.Writer)
	}
}

func generateBarSVG(c *gin.Context, title string, labels []string, items []opts.BarData) {
	width := 400
	height := 300
	barWidth := 40
	spacing := 60
	margin := 50

	svg := `<?xml version="1.0" encoding="UTF-8"?>
<svg width="` + strconv.Itoa(width) + `" height="` + strconv.Itoa(height) + `" xmlns="http://www.w3.org/2000/svg">
  <rect width="100%" height="100%" fill="white"/>
  <text x="` + strconv.Itoa(width/2) + `" y="25" text-anchor="middle" font-family="Arial" font-size="16" font-weight="bold">` + title + `</text>
`

	maxVal := 0.0
	for _, item := range items {
		if val, ok := item.Value.(float64); ok && val > maxVal {
			maxVal = val
		}
	}

	for i, item := range items {
		if val, ok := item.Value.(float64); ok {
			barHeight := int((val / maxVal) * float64(height-100))
			x := margin + i*spacing
			y := height - margin - barHeight

			svg += `  <rect x="` + strconv.Itoa(x) + `" y="` + strconv.Itoa(y) + `" width="` + strconv.Itoa(barWidth) + `" height="` + strconv.Itoa(barHeight) + `" fill="#5470c6"/>
  <text x="` + strconv.Itoa(x+barWidth/2) + `" y="` + strconv.Itoa(height-margin+15) + `" text-anchor="middle" font-family="Arial" font-size="12">` + labels[i] + `</text>
`
		}
	}

	svg += `</svg>`
	c.String(http.StatusOK, svg)
}

func generateLineSVG(c *gin.Context, title string, labels []string, items []opts.LineData) {
	width := 400
	height := 300
	margin := 50

	svg := `<?xml version="1.0" encoding="UTF-8"?>
<svg width="` + strconv.Itoa(width) + `" height="` + strconv.Itoa(height) + `" xmlns="http://www.w3.org/2000/svg">
  <rect width="100%" height="100%" fill="white"/>
  <text x="` + strconv.Itoa(width/2) + `" y="25" text-anchor="middle" font-family="Arial" font-size="16" font-weight="bold">` + title + `</text>
`

	maxVal := 0.0
	for _, item := range items {
		if val, ok := item.Value.(float64); ok && val > maxVal {
			maxVal = val
		}
	}

	if len(items) > 1 {
		points := ""
		for i, item := range items {
			if val, ok := item.Value.(float64); ok {
				x := margin + i*(width-2*margin)/(len(items)-1)
				y := height - margin - int((val/maxVal)*float64(height-100))
				if i == 0 {
					points = strconv.Itoa(x) + "," + strconv.Itoa(y)
				} else {
					points += " " + strconv.Itoa(x) + "," + strconv.Itoa(y)
				}
			}
		}
		svg += `  <polyline points="` + points + `" fill="none" stroke="#5470c6" stroke-width="2"/>
`
	}

	svg += `</svg>`
	c.String(http.StatusOK, svg)
}