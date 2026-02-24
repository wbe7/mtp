package api

import (
	"context"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"backend/internal/markdown"
	"backend/internal/pdf"
)

// ConvertRequest represents the JSON payload for conversion
type ConvertRequest struct {
	Markdown string `json:"markdown"`
}

// Handler holds the dependencies for API endpoints
type Handler struct {
	parser    markdown.Parser
	generator pdf.Generator
}

// NewHandler creates a new Handler instance
func NewHandler(p markdown.Parser, g pdf.Generator) *Handler {
	return &Handler{
		parser:    p,
		generator: g,
	}
}

// ConvertHandler handles POST /api/convert
func (h *Handler) ConvertHandler(c *gin.Context) {
	// Add Request Body size limit (Max 5MB)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 5<<20)

	var mdContent []byte

	// 1. Check if it's a multipart form (file upload)
	if c.ContentType() == "multipart/form-data" {
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "file field is required for multipart/form-data"})
			return
		}
		f, err := file.Open()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to open uploaded file"})
			return
		}
		defer func() { _ = f.Close() }()

		mdContent, err = io.ReadAll(f)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to read uploaded file"})
			return
		}
	} else {
		// 2. Otherwise assume JSON
		var req ConvertRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON payload or missing 'markdown' field"})
			return
		}
		if req.Markdown == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "markdown content cannot be empty"})
			return
		}
		mdContent = []byte(req.Markdown)
	}

	// 3. Parse Markdown to HTML
	htmlContent, err := h.parser.Parse(mdContent)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to parse markdown"})
		return
	}

	// 4. Generate PDF from HTML
	pdfBytes, err := h.generator.Generate(context.Background(), htmlContent)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate PDF"})
		return
	}

	// 5. Send PDF as response
	c.Header("Content-Disposition", "attachment; filename=\"document.pdf\"")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}

// HealthCheck handles GET /api/health
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

// RegisterRoutes registers the handlers on the given gin engine
func RegisterRoutes(r *gin.Engine, p markdown.Parser, g pdf.Generator) {
	h := NewHandler(p, g)
	r.GET("/api/health", h.HealthCheck)
	r.POST("/api/convert", h.ConvertHandler)
}
