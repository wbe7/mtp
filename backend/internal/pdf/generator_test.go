package pdf

import (
	"context"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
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

func skipIfNoChrome(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping test in short mode due to chromedp overhead")
	}
	if !hasChrome() {
		t.Skip("skipping test because Chrome/Chromium is not installed")
	}
}

func TestChromedpGenerator_Generate_Success(t *testing.T) {
	skipIfNoChrome(t)

	generator := NewChromedpGenerator(10*time.Second, 1)

	htmlContent := []byte("<h1>Hello PDF</h1><p>Testing chromedp</p>")

	pdfBytes, err := generator.Generate(context.Background(), htmlContent)

	assert.NoError(t, err)
	assert.NotEmpty(t, pdfBytes)

	// PDF files start with %PDF-
	assert.True(t, len(pdfBytes) > 5)
	assert.Equal(t, "%PDF-", string(pdfBytes[:5]))
}

func TestChromedpGenerator_Generate_Timeout(t *testing.T) {
	skipIfNoChrome(t)

	// Create a generator with an impossibly short timeout
	generator := NewChromedpGenerator(1*time.Microsecond, 1)

	htmlContent := []byte("<h1>Timeout Test</h1>")

	pdfBytes, err := generator.Generate(context.Background(), htmlContent)

	assert.Error(t, err)
	assert.Nil(t, pdfBytes)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestChromedpGenerator_Generate_EmptyHTML(t *testing.T) {
	skipIfNoChrome(t)

	generator := NewChromedpGenerator(10*time.Second, 1)

	pdfBytes, err := generator.Generate(context.Background(), []byte{})

	assert.NoError(t, err)
	assert.NotEmpty(t, pdfBytes)
	assert.Equal(t, "%PDF-", string(pdfBytes[:5]))
}
