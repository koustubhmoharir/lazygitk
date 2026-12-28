package utils

import (
	"slices"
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

func TestMatchPathSegment(t *testing.T) {
	type scenario struct {
		name      string
		segment   string
		names     []string
		prefix    []string
		substring []string
		fuzzy     []string
	}

	scenarios := []scenario{
		{
			name:    "empty segment",
			segment: "",
			names:   []string{"b", "A", ".c"},
			prefix:  []string{"b", "A", ".c"},
		},
		{
			name:      "each group, with prefix and substring in the order of the names",
			segment:   "ab",
			names:     []string{"z-ab", "abz", "a-b", "y-ab", "aba", "none"},
			prefix:    []string{"abz", "aba"},
			substring: []string{"z-ab", "y-ab"},
			fuzzy:     []string{"a-b"},
		},
		{
			name:    "fuzzy matches are ordered by score",
			segment: "fb",
			names:   []string{"xxfxxbxx", "foo-bar"},
			fuzzy:   []string{"foo-bar", "xxfxxbxx"},
		},
		{
			name:      "lowercase ignores case",
			segment:   "read",
			names:     []string{"README", "my-Read", "R-e-a-d"},
			prefix:    []string{"README"},
			substring: []string{"my-Read"},
			fuzzy:     []string{"R-e-a-d"},
		},
		{
			name:      "uppercase makes case count in every group",
			segment:   "Re",
			names:     []string{"readme", "Readme", "my-re", "my-Re", "r-e", "R-e"},
			prefix:    []string{"Readme"},
			substring: []string{"my-Re"},
			fuzzy:     []string{"R-e"},
		},
		{
			name:      "spaces are literal",
			segment:   "a b",
			names:     []string{"ab", "b a", "a b c", "x a b", "a-x b"},
			prefix:    []string{"a b c"},
			substring: []string{"x a b"},
			fuzzy:     []string{"a-x b"},
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			matches := MatchPathSegment(s.segment, s.names)
			named := func(indexes []int) []string {
				var result []string
				for _, i := range indexes {
					result = append(result, s.names[i])
				}
				return result
			}

			assert.Equal(t, s.prefix, named(matches.Prefix))
			assert.Equal(t, s.substring, named(matches.Substring))
			assert.Equal(t, s.fuzzy, named(matches.Fuzzy))
			assert.Equal(t, slices.Concat(s.prefix, s.substring, s.fuzzy), named(matches.All()))
		})
	}
}
