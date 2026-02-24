package markdown

import (
	"bytes"
	"regexp"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

// Parser defines the interface for converting Markdown to HTML.
type Parser interface {
	Parse(markdown []byte) ([]byte, error)
}

// GoldmarkParser is an implementation of Parser using yuin/goldmark.
type GoldmarkParser struct {
	md goldmark.Markdown
}

// NewGoldmarkParser creates a new GoldmarkParser with common GFM extensions.
func NewGoldmarkParser() *GoldmarkParser {
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Table,
			extension.Strikethrough,
			extension.TaskList,
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			html.WithHardWraps(),
			html.WithUnsafe(), // Allow raw HTML in markdown
		),
	)

	return &GoldmarkParser{
		md: md,
	}
}

// Parse converts a Markdown byte slice into an HTML byte slice.
func (g *GoldmarkParser) Parse(markdown []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := g.md.Convert(markdown, &buf); err != nil {
		return nil, err
	}

	// Sanitize the HTML output
	p := bluemonday.UGCPolicy()
	// Allow checkboxes for GFM task lists
	p.AllowAttrs("type", "disabled", "checked", "class").OnElements("input")
	// Allow class attribute for standard GFM output (e.g. syntax highlighting later)
	p.AllowAttrs("class").Matching(regexp.MustCompile("^language-[a-zA-Z0-9]+$")).OnElements("code")

	sanitized := p.SanitizeBytes(buf.Bytes())

	return sanitized, nil
}
