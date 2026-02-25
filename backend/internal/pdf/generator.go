package pdf

import (
	"context"
	"embed"
	"fmt"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

//go:embed assets/github-markdown.css
var assets embed.FS

// Generator defines the interface for converting HTML to PDF.
type Generator interface {
	Generate(ctx context.Context, htmlContent []byte) ([]byte, error)
}

// ChromedpGenerator is an implementation of Generator using Headless Chrome.
type ChromedpGenerator struct {
	timeout time.Duration
	sem     chan struct{}
}

// NewChromedpGenerator creates a new ChromedpGenerator.
func NewChromedpGenerator(timeout time.Duration, maxWorkers int) *ChromedpGenerator {
	if timeout == 0 {
		timeout = 15 * time.Second
	}
	if maxWorkers <= 0 {
		maxWorkers = 5
	}
	return &ChromedpGenerator{
		timeout: timeout,
		sem:     make(chan struct{}, maxWorkers),
	}
}

// Generate converts HTML byte slice into a PDF byte slice.
func (g *ChromedpGenerator) Generate(ctx context.Context, htmlContent []byte) ([]byte, error) {
	// Wait for an available worker slot
	select {
	case g.sem <- struct{}{}:
		defer func() { <-g.sem }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	// Setup a timeout context
	ctx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()

	// Prepare the headless environment
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.DisableGPU,
		chromedp.NoSandbox,
		chromedp.Headless,
	)

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, opts...)
	defer cancelAlloc()

	taskCtx, cancelTask := chromedp.NewContext(allocCtx)
	defer cancelTask()

	var pdfBuffer []byte

	// Load CSS from embed
	cssData, err := assets.ReadFile("assets/github-markdown.css")
	if err != nil {
		return nil, fmt.Errorf("failed to read embedded CSS: %w", err)
	}

	// Navigate to a blank page and set its content to our HTML
	// then print to PDF.
	htmlString := string(htmlContent)

	err = chromedp.Run(taskCtx,
		chromedp.Navigate("about:blank"),
		// Set document content
		chromedp.ActionFunc(func(c context.Context) error {
			fullHTML := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        %s
        .markdown-body {
            box-sizing: border-box;
            min-width: 200px;
            max-width: 980px;
            margin: 0 auto;
            padding: 45px;
        }
        @media (max-width: 767px) {
            .markdown-body {
                padding: 15px;
            }
        }
    </style>
</head>
<body>
    <article class="markdown-body">
        %s
    </article>
</body>
</html>`, string(cssData), htmlString)

			frameTree, err := page.GetResourceTree().Do(c)
			if err != nil {
				return err
			}
			return page.SetDocumentContent(frameTree.Frame.ID, fullHTML).Do(c)
		}),
		chromedp.ActionFunc(func(c context.Context) error {
			buf, _, err := page.PrintToPDF().
				WithPrintBackground(true).
				WithMarginTop(0.4).
				WithMarginBottom(0.4).
				WithMarginLeft(0.4).
				WithMarginRight(0.4).
				Do(c)
			if err != nil {
				return err
			}
			pdfBuffer = buf
			return nil
		}),
	)

	if err != nil {
		return nil, fmt.Errorf("failed to generate PDF: %w", err)
	}

	return pdfBuffer, nil
}
