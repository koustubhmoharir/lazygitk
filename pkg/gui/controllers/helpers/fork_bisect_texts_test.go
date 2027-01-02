package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

const (
	bisectTestStartHash = "0123456789abcdef0123456789abcdef01234567"
	bisectTestFirstHash = "1111111111111111111111111111111111111111"
	bisectTestOtherHash = "2222222222222222222222222222222222222222"
)

// bisectTestLabel names a commit as bisectCommitLabel does, with a fixed subject.
func bisectTestLabel(hash string) string {
	return bisectCommitLabel(hash, "subject of "+hash[:4])
}

func TestBisectEndPrompt(t *testing.T) {
	tr := i18n.EnglishTranslationSet()

	scenarios := []struct {
		name       string
		start      string
		otherTerms bool
		expected   string
	}{
		{
			name:     "started on a branch",
			start:    "master",
			expected: promptmark.Branch("master") + " will be checked out again, and the good and bad marks will be removed.",
		},
		{
			name:       "started on a branch with other terms",
			start:      "master",
			otherTerms: true,
			expected:   promptmark.Branch("master") + " will be checked out again, and the marks will be removed.",
		},
		{
			name:     "started on a commit",
			start:    bisectTestStartHash,
			expected: bisectTestLabel(bisectTestStartHash) + " will be checked out again, and the good and bad marks will be removed.",
		},
		{
			name:     "start unknown",
			start:    "",
			expected: "The commit or branch where the bisect started will be checked out again, and the good and bad marks will be removed.",
		},
		{
			name:       "start unknown with other terms",
			start:      "",
			otherTerms: true,
			expected:   "The commit or branch where the bisect started will be checked out again, and the marks will be removed.",
		},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			assert.Equal(t, s.expected, bisectEndPrompt(tr, s.start, s.otherTerms, bisectTestLabel))
		})
	}
	assert.Equal(t, promptmark.Hash("01234567")+" subject of 0123", bisectTestLabel(bisectTestStartHash))
}

func TestBisectFirstBadPrompt(t *testing.T) {
	tr := i18n.EnglishTranslationSet()

	t.Run("one commit", func(t *testing.T) {
		expected := bisectTestLabel(bisectTestFirstHash) + " is the first bad commit. " +
			promptmark.Branch("master") + " will be checked out again."
		assert.Equal(t, expected, bisectFirstBadPrompt(tr, "master", "bad", []string{bisectTestFirstHash}, bisectTestLabel))
	})

	t.Run("one commit with other terms", func(t *testing.T) {
		expected := bisectTestLabel(bisectTestFirstHash) + " is the first broken commit. " +
			promptmark.Branch("master") + " will be checked out again."
		assert.Equal(t, expected, bisectFirstBadPrompt(tr, "master", "broken", []string{bisectTestFirstHash}, bisectTestLabel))
	})

	t.Run("several commits", func(t *testing.T) {
		expected := "The first bad commit is one of these, but some were skipped:\n\n" +
			"1. " + bisectTestLabel(bisectTestFirstHash) + "\n" +
			"2. " + bisectTestLabel(bisectTestOtherHash) + "\n\n" +
			"The commit or branch where the bisect started will be checked out again."
		assert.Equal(t, expected, bisectFirstBadPrompt(tr, "", "bad",
			[]string{bisectTestFirstHash, bisectTestOtherHash}, bisectTestLabel))
	})
}
