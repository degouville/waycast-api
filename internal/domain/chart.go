package domain

import "github.com/go-echarts/go-echarts/v2/opts"

type ChartType string

const (
	ChartTypeBar     ChartType = "bar"
	ChartTypeLine    ChartType = "line"
	ChartTypePie     ChartType = "pie"
	ChartTypeScatter ChartType = "scatter"
	ChartTypeArea    ChartType = "area"
)

type ChartRequest struct {
	Title   string    `form:"title"`
	Labels  string    `form:"labels"`
	Values  string    `form:"values"`
	XValues string    `form:"x_values"`
	YValues string    `form:"y_values"`
	Format  string    `form:"format"`
	Type    ChartType
}

type ChartData struct {
	Title  string
	Labels []string
	Values []float64
	XData  []float64
	YData  []float64
}

type ChartRenderer interface {
	RenderHTML() ([]byte, error)
	RenderSVG() ([]byte, error)
}

type BarChart struct {
	Data ChartData
}

type LineChart struct {
	Data ChartData
}

type PieChart struct {
	Data ChartData
}

type ScatterChart struct {
	Data ChartData
}

type AreaChart struct {
	Data ChartData
}

func (c ChartData) ToBarData() []opts.BarData {
	items := make([]opts.BarData, len(c.Values))
	for i, value := range c.Values {
		items[i] = opts.BarData{Value: value}
	}
	return items
}

func (c ChartData) ToLineData() []opts.LineData {
	items := make([]opts.LineData, len(c.Values))
	for i, value := range c.Values {
		items[i] = opts.LineData{Value: value}
	}
	return items
}

func (c ChartData) ToPieData() []opts.PieData {
	items := make([]opts.PieData, len(c.Values))
	for i, value := range c.Values {
		items[i] = opts.PieData{
			Name:  c.Labels[i],
			Value: value,
		}
	}
	return items
}

func (c ChartData) ToScatterData() []opts.ScatterData {
	items := make([]opts.ScatterData, len(c.XData))
	for i := range c.XData {
		items[i] = opts.ScatterData{
			Value: []interface{}{c.XData[i], c.YData[i]},
		}
	}
	return items
}