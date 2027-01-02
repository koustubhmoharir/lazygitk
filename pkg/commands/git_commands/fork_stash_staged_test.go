package git_commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseStashStagedChanges(t *testing.T) {
	scenarios := []struct {
		name     string
		output   string
		expected []StashStagedChange
		wantErr  bool
	}{
		{name: "no staged changes", output: "", expected: nil},
		{
			name:   "modified, deleted and new files",
			output: "M\x00a\x00D\x00c\x00A\x00n\x00",
			expected: []StashStagedChange{
				{Path: "a"}, {Path: "c"}, {Path: "n", Added: true},
			},
		},
		{
			name:     "a path with a space",
			output:   "A\x00my file\x00",
			expected: []StashStagedChange{{Path: "my file", Added: true}},
		},
		{name: "an unpaired field is an error", output: "M\x00a\x00D\x00", wantErr: true},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			changes, err := parseStashStagedChanges(s.output)
			if s.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, s.expected, changes)
		})
	}
}
