# Waycast Go - Image Generation & Charts API

A REST API built with Go and Gin framework that generates images and interactive charts.

## Features

- Generate images with custom dimensions
- Add text overlay to images
- Customize background colors
- Create interactive charts (bar, line, pie, scatter, area)
- RESTful API endpoints
- Input validation and error handling

## Prerequisites

- Go 1.21 or higher
- Git

## Installation

1. Clone or create the project:
```bash
mkdir waycast-go
cd waycast-go
```

2. Install dependencies:
```bash
go mod tidy
```

3. Run the application:
```bash
go run main.go
```

The server will start on port 8080.

## API Endpoints

### Health Check
```
GET /health
```

Returns the health status of the API.

### Generate Image
```
POST /generate-image
Content-Type: application/json

{
    "width": 800,
    "height": 600,
    "text": "Hello World",
    "color": "#ff0000"
}
```

**Parameters:**
- `width` (required): Image width in pixels (1-2000)
- `height` (required): Image height in pixels (1-2000) 
- `text` (optional): Text to overlay on the image
- `color` (optional): Background color (hex format like #ff0000 or color names: red, green, blue, black, white)

**Response:**
Returns a PNG image file.

### Chart Endpoints

All chart endpoints return HTML with interactive charts powered by go-echarts.

#### Bar Chart
```
GET /chart/bar?title=Sales&labels=Jan,Feb,Mar&values=100,200,150
```

#### Line Chart
```
GET /chart/line?title=Temperature&labels=Jan,Feb,Mar&values=20,25,22
```

#### Pie Chart
```
GET /chart/pie?title=Market Share&labels=Chrome,Firefox,Safari&values=65,20,15
```

#### Scatter Chart
```
GET /chart/scatter?title=Data Points&x_values=1,2,3,4&y_values=2,4,6,8
```

#### Area Chart
```
GET /chart/area?title=Growth&labels=Q1,Q2,Q3,Q4&values=10,20,30,40
```

**Chart Parameters:**
- `title` (optional): Chart title
- `labels` (required for bar/line/pie/area): Comma-separated labels
- `values` (required for bar/line/pie/area): Comma-separated numeric values
- `x_values` (required for scatter): Comma-separated X coordinates
- `y_values` (required for scatter): Comma-separated Y coordinates

## Usage Examples

### Using curl

Health check:
```bash
curl http://localhost:8080/health
```

Generate a simple colored image:
```bash
curl -X POST http://localhost:8080/generate-image \
  -H "Content-Type: application/json" \
  -d '{"width": 400, "height": 300, "color": "blue"}' \
  --output image.png
```

Generate an image with text:
```bash
curl -X POST http://localhost:8080/generate-image \
  -H "Content-Type: application/json" \
  -d '{"width": 600, "height": 400, "text": "Hello API", "color": "#00ff00"}' \
  --output hello.png
```

### Chart Examples

Create a bar chart:
```bash
curl "http://localhost:8080/chart/bar?title=Monthly%20Sales&labels=Jan,Feb,Mar,Apr&values=100,150,120,200"
```

Create a pie chart:
```bash
curl "http://localhost:8080/chart/pie?title=Browser%20Share&labels=Chrome,Firefox,Safari,Edge&values=65,20,10,5"
```

Create a line chart:
```bash
curl "http://localhost:8080/chart/line?title=Temperature&labels=Mon,Tue,Wed,Thu,Fri&values=22,25,23,28,26"
```

Create a scatter plot:
```bash
curl "http://localhost:8080/chart/scatter?title=Data%20Points&x_values=1,2,3,4,5&y_values=2,4,1,8,5"
```

## Error Handling

The API returns appropriate HTTP status codes:
- 200: Success
- 400: Bad Request (invalid parameters)
- 500: Internal Server Error

Error responses are in JSON format:
```json
{
    "error": "Error description"
}
```

## Dependencies

- [Gin](https://github.com/gin-gonic/gin) - HTTP web framework
- [gg](https://github.com/fogleman/gg) - 2D graphics library for Go
- [go-echarts](https://github.com/go-echarts/go-echarts) - Interactive charts library for Go