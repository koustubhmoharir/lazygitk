package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

func TestDiscardFromCommitPrompt(t *testing.T) {
	label := promptmark.Hash("abc1234") + ` "Fix the parser"`
	for _, tc := range []struct {
		name string
		opts discardFromCommitOptions
		want string
	}{
		{
			name: "one file",
			opts: discardFromCommitOptions{Paths: []string{"a.go"}, Label: label},
			want: `Remove the changes to a.go from abc1234 "Fix the parser"? The change will be lost.`,
		},
		{
			name: "several files",
			opts: discardFromCommitOptions{Paths: []string{"a.go", "b/c.go", "d"}, Label: label},
			want: `Remove the changes to 3 files from abc1234 "Fix the parser"? The changes will be lost.`,
		},
		{
			name: "one commit after it",
			opts: discardFromCommitOptions{Paths: []string{"a.go"}, Label: label, Rebased: 1},
			want: "Remove the changes to a.go from abc1234 \"Fix the parser\"? The change will be lost.\n\n" +
				"The commit after it will be rebased, which may cause conflicts.",
		},
		{
			name: "several commits after it",
			opts: discardFromCommitOptions{Paths: []string{"a.go", "b.go"}, Label: label, Rebased: 4},
			want: "Remove the changes to 2 files from abc1234 \"Fix the parser\"? The changes will be lost.\n\n" +
				"The 4 commits after it will be rebased, which may cause conflicts.",
		},
		{
			name: "custom patch",
			opts: discardFromCommitOptions{Paths: []string{"a.go"}, Label: label, CustomPatch: true},
			want: "Remove the changes to a.go from abc1234 \"Fix the parser\"? The change will be lost.\n\n" +
				"The custom patch you are building will be discarded.",
		},
		{
			name: "commits after it and a custom patch",
			opts: discardFromCommitOptions{Paths: []string{"a.go"}, Label: label, Rebased: 2, CustomPatch: true},
			want: "Remove the changes to a.go from abc1234 \"Fix the parser\"? The change will be lost.\n\n" +
				"The 2 commits after it will be rebased, which may cause conflicts.\n\n" +
				"The custom patch you are building will be discarded.",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, promptmark.Strip(discardFromCommitPrompt(i18n.EnglishTranslationSet(), tc.opts)))
		})
	}
}
