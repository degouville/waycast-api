package main

import (
	"log"
	"net/http"
	"waycast-go/internal/config"
	"waycast-go/internal/handler"
	"waycast-go/internal/middleware"
	"waycast-go/internal/service"

	"github.com/gin-gonic/gin"
)

const Version = "1.0.0"

type Application struct {
	config       *config.Config
	chartService service.ChartService
	imageService service.ImageService
	handlers     *Handlers
}

type Handlers struct {
	root   *handler.RootHandler
	health *handler.HealthHandler
	chart  *handler.ChartHandler
	image  *handler.ImageHandler
}

func main() {
	app := &Application{}
	
	// Load configuration
	app.config = config.Load()
	
	// Initialize services
	app.chartService = service.NewChartService(app.config)
	app.imageService = service.NewImageService(app.config)
	
	// Initialize handlers
	app.handlers = &Handlers{
		root:   handler.NewRootHandler(),
		health: handler.NewHealthHandler(Version),
		chart:  handler.NewChartHandler(app.chartService),
		image:  handler.NewImageHandler(app.imageService),
	}
	
	// Setup router
	router := app.setupRouter()
	
	// Create server
	server := &http.Server{
		Addr:         ":" + app.config.Server.Port,
		Handler:      router,
		ReadTimeout:  app.config.Server.ReadTimeout,
		WriteTimeout: app.config.Server.WriteTimeout,
	}
	
	log.Printf("Starting server on port %s...", app.config.Server.Port)
	log.Printf("Server version: %s", Version)
	
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func (app *Application) setupRouter() *gin.Engine {
	// Set Gin mode based on environment
	gin.SetMode(gin.ReleaseMode)
	
	router := gin.New()
	
	// Global middleware
	router.Use(middleware.Logger())
	router.Use(middleware.Recovery())
	router.Use(middleware.CORS())
	router.Use(middleware.RateLimiting())
	
	// Routes
	app.setupRoutes(router)
	
	return router
}

func (app *Application) setupRoutes(router *gin.Engine) {
	// Health and root endpoints
	router.GET("/", app.handlers.root.Root)
	router.GET("/health", app.handlers.health.Health)
	
	// Image generation
	router.POST("/generate-image", app.handlers.image.GenerateImage)
	
	// Chart endpoints
	chartGroup := router.Group("/chart")
	{
		chartGroup.GET("/bar", app.handlers.chart.CreateBarChart)
		chartGroup.GET("/line", app.handlers.chart.CreateLineChart)
		chartGroup.GET("/pie", app.handlers.chart.CreatePieChart)
		chartGroup.GET("/scatter", app.handlers.chart.CreateScatterChart)
		chartGroup.GET("/area", app.handlers.chart.CreateAreaChart)
	}
}