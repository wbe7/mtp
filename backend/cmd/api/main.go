package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	logger, _ := zap.NewProduction()
	_ = logger.Sync()

	r := gin.Default()

	r.GET("/api/health", func(c *gin.Context) {
		logger.Info("Health check requested")
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	if err := r.Run(":8080"); err != nil {
		logger.Fatal("Failed to run server", zap.Error(err))
	}
}
