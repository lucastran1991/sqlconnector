package api

import (
	"time"

	"github.com/gin-gonic/gin"
)

func SetupRouter(handler *Handler) *gin.Engine {
	// Set Gin to release mode for production
	// gin.SetMode(gin.ReleaseMode)

	router := gin.Default()

	// Middleware
	router.Use(CORSMiddleware())
	router.Use(LoggerMiddleware())

	// Health check
	router.GET("/health", handler.HealthCheck)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Model information
		v1.GET("/models", handler.ListModels)
		v1.GET("/model/:model", handler.GetModelInfo)

		// CRUD operations
		v1.POST("/find", handler.Find)
		v1.POST("/create", handler.Create)
		v1.POST("/update", handler.Update)
		v1.POST("/delete", handler.Delete)
	}

	return router
}

// CORS Middleware
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// Logger Middleware
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		c.Next()

		endTime := time.Now()
		latency := endTime.Sub(startTime)

		statusCode := c.Writer.Status()
		method := c.Request.Method
		path := c.Request.URL.Path

		// Log format: [STATUS] METHOD PATH - LATENCY
		gin.DefaultWriter.Write([]byte("[" + time.Now().Format("2006-01-02 15:04:05") + "] "))
		gin.DefaultWriter.Write([]byte("[" + method + "] "))
		gin.DefaultWriter.Write([]byte(path + " "))
		gin.DefaultWriter.Write([]byte("- Status: " + string(rune(statusCode)) + " "))
		gin.DefaultWriter.Write([]byte("- Latency: " + latency.String() + "\n"))
	}
}

