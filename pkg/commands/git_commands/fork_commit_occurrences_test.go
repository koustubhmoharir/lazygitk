package git_commands

import (
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/stretchr/testify/assert"
)

func TestFilesWithTextChange(t *testing.T) {
	scenarios := []struct {
		name  string
		text  string
		paths []string
		// setup commits and returns the two revisions compared.
		setup func(t *testing.T, root string) (string, string)
		want  []string
	}{
		{
			name: "an added file that has the text is named, and a root commit compares with the empty tree",
			text: "needle",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "a", "plain\nneedle\n")
				commitOverviewWrite(t, root, "b", "plain\n")
				return models.EmptyTreeCommitHash, commitOverviewCommit(t, root, "one")
			},
			want: []string{"a"},
		},
		{
			name: "a deleted file that had the text is named",
			text: "needle",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "a", "needle\n")
				commitOverviewWrite(t, root, "b", "plain\n")
				commitOverviewCommit(t, root, "one")
				before := gitTest(t, root, "rev-parse", "HEAD")
				gitTest(t, root, "rm", "-q", "a")
				return before, commitOverviewCommit(t, root, "remove a")
			},
			want: []string{"a"},
		},
		{
			name: "a rename with a change that adds the text is named by its new path",
			text: "needle",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "old", strings.Repeat("line of text\n", 20))
				commitOverviewCommit(t, root, "one")
				before := gitTest(t, root, "rev-parse", "HEAD")
				gitTest(t, root, "mv", "old", "new")
				commitOverviewWrite(t, root, "new", strings.Repeat("line of text\n", 20)+"needle\n")
				return before, commitOverviewCommit(t, root, "rename and add")
			},
			want: []string{"new"},
		},
		{
			name: "a rename without a change of the count is not named",
			text: "needle",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "old", strings.Repeat("line\n", 20)+"needle\n")
				commitOverviewCommit(t, root, "one")
				before := gitTest(t, root, "rev-parse", "HEAD")
				gitTest(t, root, "mv", "old", "new")
				return before, commitOverviewCommit(t, root, "rename only")
			},
			want: nil,
		},
		{
			name: "text that is only moved within a file is not named",
			text: "needle",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "a", "needle\nother\n")
				commitOverviewCommit(t, root, "one")
				before := gitTest(t, root, "rev-parse", "HEAD")
				commitOverviewWrite(t, root, "a", "other\nneedle\n")
				return before, commitOverviewCommit(t, root, "move")
			},
			want: nil,
		},
		{
			name: "text in another case is not named",
			text: "needle",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "a", "NEEDLE\n")
				return models.EmptyTreeCommitHash, commitOverviewCommit(t, root, "one")
			},
			want: nil,
		},
		{
			name: "the text is literal, not a regular expression",
			text: "a.c",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "a", "abc\n")
				commitOverviewWrite(t, root, "b", "a.c\n")
				return models.EmptyTreeCommitHash, commitOverviewCommit(t, root, "one")
			},
			want: []string{"b"},
		},
		{
			name:  "only the filtered path is named",
			text:  "needle",
			paths: []string{"dir with space"},
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "a", "needle\n")
				commitOverviewWrite(t, root, "dir with space/b", "needle\n")
				commitOverviewWrite(t, root, "dir with space/né\nw", "needle\n")
				return models.EmptyTreeCommitHash, commitOverviewCommit(t, root, "one")
			},
			want: []string{"dir with space/b", "dir with space/né\nw"},
		},
		{
			name: "non-ASCII and spaced paths are named as git writes them",
			text: "needle",
			setup: func(t *testing.T, root string) (string, string) {
				t.Helper()
				commitOverviewWrite(t, root, "dir with space/né.txt", "needle\n")
				return models.EmptyTreeCommitHash, commitOverviewCommit(t, root, "one")
			},
			want: []string{"dir with space/né.txt"},
		},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			root, commands := commitOverviewRepo(t)
			from, to := s.setup(t, root)
			got, err := commands.FilesWithTextChange(from, to, s.text, s.paths)
			assert.NoError(t, err)
			if len(s.want) == 0 {
				assert.Empty(t, got)
			} else {
				assert.Equal(t, s.want, got)
			}
		})
	}
}
