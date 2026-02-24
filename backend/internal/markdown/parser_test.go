package markdown

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGoldmarkParser_Parse(t *testing.T) {
	p := NewGoldmarkParser()

	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "Basic paragraph",
			input:    "Hello, world!",
			expected: []string{"<p>Hello, world!</p>"},
		},
		{
			name:     "Headers",
			input:    "# H1\n## H2",
			expected: []string{"<h1", ">H1</h1>", "<h2", ">H2</h2>"},
		},
		{
			name:     "GFM Strikethrough",
			input:    "~strike~",
			expected: []string{"<del>strike</del>"},
		},
		{
			name: "GFM Tables",
			input: `| Header 1 | Header 2 |
| -------- | -------- |
| Cell 1   | Cell 2   |`,
			expected: []string{"<table>", "<thead>", "<th>Header 1</th>", "<tbody>", "<td>Cell 1</td>"},
		},
		{
			name: "GFM Task List",
			input: `- [x] Done
- [ ] Todo`,
			expected: []string{"<li><input checked=\"\" disabled=\"\" type=\"checkbox\"> Done</li>", "<li><input disabled=\"\" type=\"checkbox\"> Todo</li>"},
		},
		{
			name:     "Raw HTML with Script",
			input:    "<div>Raw Html content</div><script>alert('xss')</script>",
			expected: []string{"<div>Raw Html content</div>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := p.Parse([]byte(tt.input))
			assert.NoError(t, err)

			resultStr := string(result)
			for _, exp := range tt.expected {
				assert.True(t, strings.Contains(resultStr, exp), "Expected result to contain %q\nGot: %s", exp, resultStr)
			}
		})
	}
}

func TestGoldmarkParser_ParseEmpty(t *testing.T) {
	p := NewGoldmarkParser()
	result, err := p.Parse([]byte(""))
	assert.NoError(t, err)
	assert.Empty(t, result)
}
