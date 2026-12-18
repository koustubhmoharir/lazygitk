package filediff

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChangedSpans(t *testing.T) {
	tests := []struct {
		name      string
		old       string
		new       string
		wantOld   []Span
		wantNew   []Span
		wantWhole bool
	}{
		{
			name:    "identical lines have no changed words",
			old:     "foo bar",
			new:     "foo bar",
			wantOld: []Span{},
			wantNew: []Span{},
		},
		{
			name:    "one changed word",
			old:     "foo bar",
			new:     "foo baz",
			wantOld: []Span{{4, 7}},
			wantNew: []Span{{4, 7}},
		},
		{
			name:    "changed words separated only by whitespace merge into one span",
			old:     "foo bar baz",
			new:     "foo qux quux",
			wantOld: []Span{{4, 11}},
			wantNew: []Span{{4, 12}},
		},
		{
			name:    "words with digits and underscores are whole words",
			old:     "a_1 b",
			new:     "a_2 b",
			wantOld: []Span{{0, 3}},
			wantNew: []Span{{0, 3}},
		},
		{
			name:    "a multi-byte letter is one word",
			old:     "naïve x",
			new:     "naïve y",
			wantOld: []Span{{7, 8}},
			wantNew: []Span{{7, 8}},
		},
		{
			name:    "a letter with a combining mark is never split",
			old:     "e\u0301t x",
			new:     "e\u0301t y",
			wantOld: []Span{{5, 6}},
			wantNew: []Span{{5, 6}},
		},
		{
			name:    "an emoji with a skin tone modifier is never split",
			old:     "a 👍🏽 b",
			new:     "a 👍 b",
			wantOld: []Span{{2, 10}},
			wantNew: []Span{{2, 6}},
		},
		{
			name:      "lines with less than half their words in common are highlighted whole",
			old:       "alpha beta",
			new:       "zz qq yy",
			wantWhole: true,
		},
		{
			name:      "an added line is highlighted whole",
			old:       "",
			new:       "x",
			wantWhole: true,
		},
		{
			name:      "a line too long to compare is highlighted whole",
			old:       strings.Repeat("a ", 3000),
			new:       strings.Repeat("a ", 3000) + "x",
			wantWhole: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldSpans, newSpans := ChangedSpans(tt.old, tt.new)
			if tt.wantWhole {
				assert.Nil(t, oldSpans)
				assert.Nil(t, newSpans)
				return
			}
			assert.Equal(t, tt.wantOld, oldSpans)
			assert.Equal(t, tt.wantNew, newSpans)
		})
	}
}
