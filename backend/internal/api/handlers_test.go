package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// MockParser implements markdown.Parser for testing
type MockParser struct {
	ParseFunc func(markdown []byte) ([]byte, error)
}

func (m *MockParser) Parse(markdown []byte) ([]byte, error) {
	if m.ParseFunc != nil {
		return m.ParseFunc(markdown)
	}
	return markdown, nil // echo by default
}

// MockGenerator implements pdf.Generator for testing
type MockGenerator struct {
	GenerateFunc func(ctx context.Context, htmlContent []byte) ([]byte, error)
}

func (m *MockGenerator) Generate(ctx context.Context, htmlContent []byte) ([]byte, error) {
	if m.GenerateFunc != nil {
		return m.GenerateFunc(ctx, htmlContent)
	}
	return []byte("%PDF-MOCK"), nil
}

func setupTestRouter(parser *MockParser, generator *MockGenerator) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterRoutes(r, parser, generator)
	return r
}

func TestConvertHandler_JSON_Success(t *testing.T) {
	parser := &MockParser{}
	generator := &MockGenerator{}
	r := setupTestRouter(parser, generator)

	reqBody := `{"markdown":"# Hello"}`
	req, _ := http.NewRequest(http.MethodPost, "/api/convert", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/pdf", w.Header().Get("Content-Type"))
	assert.Equal(t, "%PDF-MOCK", w.Body.String())
}

func TestConvertHandler_JSON_BadRequest(t *testing.T) {
	parser := &MockParser{}
	generator := &MockGenerator{}
	r := setupTestRouter(parser, generator)

	reqBody := `{"wrong":"data"}`
	req, _ := http.NewRequest(http.MethodPost, "/api/convert", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Contains(t, resp["error"], "cannot be empty")
}

func TestConvertHandler_Multipart_Success(t *testing.T) {
	parser := &MockParser{}
	generator := &MockGenerator{}
	r := setupTestRouter(parser, generator)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", "test.md")
	_, _ = part.Write([]byte("# Hello Multipart"))
	_ = writer.Close()

	req, _ := http.NewRequest(http.MethodPost, "/api/convert", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/pdf", w.Header().Get("Content-Type"))
	assert.Equal(t, "%PDF-MOCK", w.Body.String())
}

func TestConvertHandler_Parser_Error(t *testing.T) {
	parser := &MockParser{
		ParseFunc: func(markdown []byte) ([]byte, error) {
			return nil, errors.New("parse error")
		},
	}
	generator := &MockGenerator{}
	r := setupTestRouter(parser, generator)

	reqBody := `{"markdown":"# Hello"}`
	req, _ := http.NewRequest(http.MethodPost, "/api/convert", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestConvertHandler_Generator_Error(t *testing.T) {
	parser := &MockParser{}
	generator := &MockGenerator{
		GenerateFunc: func(ctx context.Context, htmlContent []byte) ([]byte, error) {
			return nil, errors.New("gen error")
		},
	}
	r := setupTestRouter(parser, generator)

	reqBody := `{"markdown":"# Hello"}`
	req, _ := http.NewRequest(http.MethodPost, "/api/convert", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
