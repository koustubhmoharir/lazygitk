package utils

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestMatchSuggestions(t *testing.T) {
	type scenario struct {
		name       string
		input      string
		candidates []string
		expected   []string
	}

	scenarios := []scenario{
		{
			name:       "empty input",
			input:      "",
			candidates: []string{"b", "a"},
			expected:   []string{"b", "a"},
		},
		{
			name:       "blank input",
			input:      "  ",
			candidates: []string{"b", "a"},
			expected:   []string{"b", "a"},
		},
		{
			name:       "literal matches come first, in the list's order",
			input:      "test",
			candidates: []string{"t_e_s_t", "a long name with test", "test"},
			expected:   []string{"a long name with test", "test", "t_e_s_t"},
		},
		{
			name:       "fuzzy matches are ordered by score",
			input:      "fb",
			candidates: []string{"xxfxxbxx", "foo-bar", "nothing"},
			expected:   []string{"foo-bar", "xxfxxbxx"},
		},
		{
			name:       "every word must match",
			input:      "origin main",
			candidates: []string{"origin/dev", "main", "origin/main"},
			expected:   []string{"origin/main"},
		},
		{
			name:       "words in any order",
			input:      "main origin",
			candidates: []string{"origin/main"},
			expected:   []string{"origin/main"},
		},
		{
			name:       "one word literal and another fuzzy",
			input:      "origin mn",
			candidates: []string{"origin/main", "origin/dev", "upstream/mn", "origin/mn"},
			expected:   []string{"origin/mn", "origin/main"},
		},
		{
			name:       "lowercase ignores case",
			input:      "readme",
			candidates: []string{"README", "Read_Me"},
			expected:   []string{"README", "Read_Me"},
		},
		{
			name:       "uppercase makes case count",
			input:      "RM",
			candidates: []string{"rm", "README", "ReadMe", "Readme"},
			expected:   []string{"ReadMe", "README"},
		},
		{
			name:       "only the word with uppercase is case-sensitive",
			input:      "Fx bar",
			candidates: []string{"fix/BAR", "Fix/BAR", "Fix/baz"},
			expected:   []string{"Fix/BAR"},
		},
		{
			name:       "no match",
			input:      "xyz",
			candidates: []string{"zyx", "xy"},
			expected:   []string{},
		},
		{
			name:       "non-ASCII literal",
			input:      "über",
			candidates: []string{"uber", "ü-b-e-r", "lib/Über"},
			expected:   []string{"lib/Über", "ü-b-e-r"},
		},
		{
			name:       "non-ASCII fuzzy",
			input:      "übr",
			candidates: []string{"uber", "Über/ref", "lib/über"},
			expected:   []string{"Über/ref", "lib/über"},
		},
		{
			name:       "non-ASCII fuzzy with uppercase",
			input:      "Zé",
			candidates: []string{"zoé", "Zoé", "Zoe"},
			expected:   []string{"Zoé"},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			matches := lo.Map(MatchSuggestions(s.input, s.candidates), func(i int, _ int) string {
				return s.candidates[i]
			})

			assert.Equal(t, s.expected, matches)
		})
	}
}
