package filediff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSplitLines(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []Line
	}{
		{
			name:    "empty content has no lines",
			content: "",
			want:    nil,
		},
		{
			name:    "one line without a newline",
			content: "a",
			want:    []Line{{Text: "a"}},
		},
		{
			name:    "one line with a newline",
			content: "a\n",
			want:    []Line{{Text: "a", Ending: "\n"}},
		},
		{
			name:    "CRLF and a last line without a newline",
			content: "a\r\nb",
			want:    []Line{{Text: "a", Ending: "\r\n"}, {Text: "b"}},
		},
		{
			name:    "a lone carriage return stays in the text",
			content: "a\rb\n",
			want:    []Line{{Text: "a\rb", Ending: "\n"}},
		},
		{
			name:    "a carriage return at the end without a newline stays in the text",
			content: "a\r",
			want:    []Line{{Text: "a\r"}},
		},
		{
			name:    "a carriage return before CRLF is text",
			content: "a\r\r\n",
			want:    []Line{{Text: "a\r", Ending: "\r\n"}},
		},
		{
			name:    "blank lines",
			content: "\n\n",
			want:    []Line{{Ending: "\n"}, {Ending: "\n"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := SplitLines(tt.content)
			assert.Equal(t, tt.want, lines)
			assert.Equal(t, tt.content, JoinLines(lines))
		})
	}
}

func TestJoinLinesRoundTripsAnyContent(t *testing.T) {
	contents := []string{"", "\n", "\r", "\r\n", "a\r\rb\n\r", "x\r\ny\r", "\r\n\r\n"}
	for _, content := range contents {
		assert.Equal(t, content, JoinLines(SplitLines(content)), "content %q", content)
	}
}
