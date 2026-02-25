package api

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"backend/internal/config"
	"backend/internal/markdown"
	"backend/internal/pdf"
)

// NewRouterForTest creates a gin engine for integration testing.
func NewRouterForTest(cfg *config.Config, logger *zap.Logger, parser markdown.Parser, generator pdf.Generator) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.Use(Logger(logger), Recovery(logger, true))

	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	r.Use(cors.New(corsConfig))

	RegisterRoutes(r, parser, generator)

	return r
}
