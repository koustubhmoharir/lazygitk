package mergeconflicts

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindConflictsAux(t *testing.T) {
	// A markerSize of 0 means the file has no conflict-marker-size gitattribute,
	// so git's default size applies.
	type scenario struct {
		content    string
		markerSize int
		expected   bool
	}

	scenarios := []scenario{
		{
			content:  "",
			expected: false,
		},
		{
			content:  "blah",
			expected: false,
		},
		{
			content:  ">>>>>>> ",
			expected: true,
		},
		{
			content:  "<<<<<<< ",
			expected: true,
		},
		{
			content:  " <<<<<<< ",
			expected: false,
		},
		{
			content:  ">>>>>>>",
			expected: true,
		},
		{
			content:  "a\nb\nc\n<<<<<<< ",
			expected: true,
		},
		{
			content:    "a\nb\nc\n" + strings.Repeat("<", 32) + " HEAD",
			markerSize: 32,
			expected:   true,
		},
		{
			content:    "a\nb\nc\n" + strings.Repeat(">", 32) + " blah",
			markerSize: 32,
			expected:   true,
		},
		// Marker-looking lines of the default size are the file's regular content
		{
			content:    "a\nb\nc\n<<<<<<< HEAD\n=======\n>>>>>>> blah",
			markerSize: 32,
			expected:   false,
		},
	}

	for _, s := range scenarios {
		reader := strings.NewReader(s.content)
		result, err := fileHasConflictMarkersAux(reader, s.markerSize)
		assert.NoError(t, err)
		assert.EqualValues(t, s.expected, result, s.content)
	}
}
