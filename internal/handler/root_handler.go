package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type RootHandler struct{}

func NewRootHandler() *RootHandler {
	return &RootHandler{}
}

func (h *RootHandler) Root(c *gin.Context) {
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