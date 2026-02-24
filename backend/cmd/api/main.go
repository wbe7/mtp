package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"backend/internal/api"
	"backend/internal/markdown"
	"backend/internal/pdf"
)

func setupRouter(logger *zap.Logger) *gin.Engine {
	r := gin.Default()

	r.GET("/api/health", func(c *gin.Context) {
		logger.Info("Health check requested")
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	// Initialize dependencies
	parser := markdown.NewGoldmarkParser()
	generator := pdf.NewChromedpGenerator(15 * time.Second)

	// Register routes
	api.RegisterRoutes(r, parser, generator)

	return r
}

func main() {
	logger, _ := zap.NewProduction()
	defer func() { _ = logger.Sync() }()

	r := setupRouter(logger)

	if err := r.Run(":8080"); err != nil {
		logger.Fatal("Failed to run server", zap.Error(err))
	}
}
