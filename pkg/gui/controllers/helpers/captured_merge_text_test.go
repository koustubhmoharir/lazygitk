package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/stretchr/testify/assert"
)

func TestMergeCountLineSingularAndPlural(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	for _, tc := range []struct {
		name        string
		fastForward bool
		count       int
		want        string
	}{
		{name: "fast-forward one", fastForward: true, count: 1, want: "main can fast-forward by 1 commit."},
		{name: "fast-forward many", fastForward: true, count: 3, want: "main can fast-forward by 3 commits."},
		{name: "diverged one", count: 1, want: "topic has 1 commit that main doesn't."},
		{name: "diverged many", count: 3, want: "topic has 3 commits that main doesn't."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, mergeCountLine(tr, "topic", "main", tc.fastForward, tc.count))
		})
	}
}

func TestMergeFastForwardRefusalSingularAndPlural(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	assert.Equal(t, "Can't fast-forward: main has 1 commit that topic doesn't.", mergeFastForwardRefusal(tr, "main", "topic", 1))
	assert.Equal(t, "Can't fast-forward: main has 2 commits that topic doesn't.", mergeFastForwardRefusal(tr, "main", "topic", 2))
}
