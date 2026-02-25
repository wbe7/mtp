package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"backend/internal/api"
	"backend/internal/config"
	"backend/internal/markdown"
	"backend/internal/pdf"
)

func hasChrome() bool {
	_, err := exec.LookPath("google-chrome")
	if err == nil {
		return true
	}
	_, err = exec.LookPath("chromium")
	if err == nil {
		return true
	}
	_, err = exec.LookPath("chrome")
	return err == nil
}

func TestAPI_E2E(t *testing.T) {
	// Setup dependencies
	cfg := &config.Config{
		HTTP: config.HTTP{Port: "8080"},
		PDF:  config.PDF{Timeout: 30 * time.Second, MaxWorkers: 1},
		CORS: config.CORS{AllowedOrigins: []string{"*"}},
	}
	logger, _ := zap.NewDevelopment()
	parser := markdown.NewGoldmarkParser()
	generator := pdf.NewChromedpGenerator(cfg.PDF.Timeout, cfg.PDF.MaxWorkers)

	// Setup router
	ginEngine := api.NewRouterForTest(cfg, logger, parser, generator)

	t.Run("HealthCheck", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/health", nil)
		ginEngine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var resp map[string]string
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, "ok", resp["status"])
	})

	t.Run("ConvertMarkdown", func(t *testing.T) {
		if !hasChrome() {
			t.Skip("skipping PDF conversion test because Chrome is not installed")
		}

		w := httptest.NewRecorder()
		reqBody := `{"markdown":"# Test Document\n\n- Item 1\n- Item 2"}`
		req, _ := http.NewRequest("POST", "/api/convert", bytes.NewBufferString(reqBody))
		req.Header.Set("Content-Type", "application/json")

		ginEngine.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/pdf", w.Header().Get("Content-Type"))
		assert.True(t, len(w.Body.Bytes()) > 0)
	})
}
