package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

// The labels are fixed here; the test checks the words, marks left out.
const (
	resetTargetLabel = "1a2b3c4d \"Target\""
	resetHeadLabel   = "9f8e7d6c \"Head\""
)

func TestResetPromptText(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	base := resetWording{Current: "main", Target: resetTargetLabel, Head: resetHeadLabel, Unreachable: 0}
	with := func(change func(*resetWording)) resetWording {
		w := base
		change(&w)
		return w
	}
	for _, tc := range []struct {
		name string
		w    resetWording
		want string
	}{
		{
			name: "soft asks and says what it does",
			w:    with(func(w *resetWording) { w.Mode = "soft" }),
			want: "Reset main to 1a2b3c4d \"Target\"?\n\n" +
				"main is currently at 9f8e7d6c \"Head\".\n\n" +
				"The index and working tree will not be reset.",
		},
		{
			name: "mixed with commits that become unreachable",
			w:    with(func(w *resetWording) { w.Mode = "mixed"; w.Unreachable = 2 }),
			want: "Reset main to 1a2b3c4d \"Target\"?\n\n" +
				"main is currently at 9f8e7d6c \"Head\". 2 of its commits would become unreachable from any branch.\n\n" +
				"The index will be reset. The working tree will not.",
		},
		{
			name: "one commit that becomes unreachable",
			w:    with(func(w *resetWording) { w.Mode = "soft"; w.Unreachable = 1 }),
			want: "Reset main to 1a2b3c4d \"Target\"?\n\n" +
				"main is currently at 9f8e7d6c \"Head\". 1 of its commits would become unreachable from any branch.\n\n" +
				"The index and working tree will not be reset.",
		},
		{
			name: "hard without tracked changes",
			w:    with(func(w *resetWording) { w.Mode = "hard" }),
			want: "Reset main to 1a2b3c4d \"Target\"?\n\n" +
				"main is currently at 9f8e7d6c \"Head\".\n\n" +
				"The index and working tree will be reset.",
		},
		{
			name: "hard with tracked changes says they are lost on the same line",
			w:    with(func(w *resetWording) { w.Mode = "hard"; w.TrackedChanges = true; w.Unreachable = 1 }),
			want: "Reset main to 1a2b3c4d \"Target\"?\n\n" +
				"main is currently at 9f8e7d6c \"Head\". 1 of its commits would become unreachable from any branch.\n\n" +
				"The index and working tree will be reset. All uncommitted changes to tracked files will be lost.",
		},
		{
			name: "detached HEAD moves and counts its own commits",
			w:    with(func(w *resetWording) { w.Mode = "mixed"; w.Current = ""; w.Unreachable = 2 }),
			want: "Move HEAD to 1a2b3c4d \"Target\"?\n\n" +
				"HEAD is currently at 9f8e7d6c \"Head\". 2 commits would become unreachable from any branch.\n\n" +
				"The index will be reset. The working tree will not.",
		},
		{
			name: "detached HEAD with one commit",
			w:    with(func(w *resetWording) { w.Mode = "soft"; w.Current = ""; w.Unreachable = 1 }),
			want: "Move HEAD to 1a2b3c4d \"Target\"?\n\n" +
				"HEAD is currently at 9f8e7d6c \"Head\". 1 commit would become unreachable from any branch.\n\n" +
				"The index and working tree will not be reset.",
		},
		{
			name: "unborn branch is created, and HEAD is not named as at a commit",
			w:    with(func(w *resetWording) { w.Mode = "hard"; w.Unborn = true; w.Head = "" }),
			want: "Create main at 1a2b3c4d \"Target\"?\n\n" +
				"The index and working tree will be reset.",
		},
		{
			name: "a branch source is named",
			w: with(func(w *resetWording) {
				w.Mode = "soft"
				w.SourceName, w.SourceRef = "origin/main", "refs/remotes/origin/main"
			}),
			want: "Reset main to origin/main, 1a2b3c4d \"Target\"?\n\n" +
				"main is currently at 9f8e7d6c \"Head\".\n\n" +
				"The index and working tree will not be reset.",
		},
		{
			name: "a tag source is named on a detached HEAD",
			w: with(func(w *resetWording) {
				w.Mode = "mixed"
				w.Current = ""
				w.SourceName, w.SourceRef = "v1.0", "refs/tags/v1.0"
			}),
			want: "Move HEAD to v1.0, 1a2b3c4d \"Target\"?\n\n" +
				"HEAD is currently at 9f8e7d6c \"Head\".\n\n" +
				"The index will be reset. The working tree will not.",
		},
		{
			name: "a branch source is named for an unborn branch",
			w: with(func(w *resetWording) {
				w.Mode = "soft"
				w.Unborn = true
				w.Head = ""
				w.SourceName, w.SourceRef = "origin/main", "refs/remotes/origin/main"
			}),
			want: "Create main at origin/main, 1a2b3c4d \"Target\"?\n\n" +
				"The index and working tree will not be reset.",
		},
		{
			name: "files at risk are named in the question and explained",
			w:    with(func(w *resetWording) { w.Mode = "hard"; w.Overwrite = true; w.Unreachable = 1 }),
			want: "Reset main to 1a2b3c4d \"Target\" and overwrite the files below?\n\n" +
				"They are untracked or ignored, and Git can't restore them. Back up the ones you need first.\n\n" +
				"main is currently at 9f8e7d6c \"Head\". 1 of its commits would become unreachable from any branch.\n\n" +
				"The index and working tree will be reset.",
		},
		{
			name: "files at risk with a named source and a merge in progress",
			w: with(func(w *resetWording) {
				w.Mode = "mixed"
				w.Overwrite = true
				w.SourceName, w.SourceRef = "origin/main", "refs/remotes/origin/main"
				w.Ends = "merge"
			}),
			want: "Reset main to origin/main, 1a2b3c4d \"Target\" and overwrite the files below?\n\n" +
				"They are untracked or ignored, and Git can't restore them. Back up the ones you need first.\n\n" +
				"main is currently at 9f8e7d6c \"Head\".\n\n" +
				"The index will be reset. The working tree will not.\n\n" +
				"This also ends the merge in progress.",
		},
		{
			name: "a mixed reset ends a cherry-pick in progress",
			w:    with(func(w *resetWording) { w.Mode = "mixed"; w.Ends = "cherry-pick" }),
			want: "Reset main to 1a2b3c4d \"Target\"?\n\n" +
				"main is currently at 9f8e7d6c \"Head\".\n\n" +
				"The index will be reset. The working tree will not.\n\n" +
				"This also ends the cherry-pick in progress.",
		},
		{
			name: "a hard reset ends a revert in progress",
			w:    with(func(w *resetWording) { w.Mode = "hard"; w.Ends = "revert" }),
			want: "Reset main to 1a2b3c4d \"Target\"?\n\n" +
				"main is currently at 9f8e7d6c \"Head\".\n\n" +
				"The index and working tree will be reset.\n\n" +
				"This also ends the revert in progress.",
		},
		{
			name: "same commit, hard, tracked changes: discard them",
			w:    with(func(w *resetWording) { w.Mode = "hard"; w.Same = true; w.TrackedChanges = true }),
			want: "Discard all uncommitted changes to tracked files?",
		},
		{
			name: "same commit, hard, tracked changes and a merge in progress",
			w:    with(func(w *resetWording) { w.Mode = "hard"; w.Same = true; w.TrackedChanges = true; w.Ends = "merge" }),
			want: "Discard all uncommitted changes to tracked files?\n\n" +
				"This also ends the merge in progress.",
		},
		{
			name: "same commit, hard, tracked changes and files at risk",
			w: with(func(w *resetWording) {
				w.Mode = "hard"
				w.Same = true
				w.TrackedChanges = true
				w.Overwrite = true
			}),
			want: "Discard all uncommitted changes to tracked files and overwrite the files below?\n\n" +
				"They are untracked or ignored, and Git can't restore them. Back up the ones you need first.",
		},
		{
			name: "same commit, mixed, staged changes: unstage them",
			w:    with(func(w *resetWording) { w.Mode = "mixed"; w.Same = true; w.StagedChanges = true }),
			want: "Unstage all changes?",
		},
		{
			name: "same commit, mixed, unstaged changes only, with a merge in progress",
			w:    with(func(w *resetWording) { w.Mode = "mixed"; w.Same = true; w.TrackedChanges = true; w.Ends = "merge" }),
			want: "Reset main to 1a2b3c4d \"Target\"?\n\n" +
				"This also ends the merge in progress.",
		},
		{
			name: "same commit, soft, with a cherry-pick in progress",
			w:    with(func(w *resetWording) { w.Mode = "soft"; w.Same = true; w.Ends = "cherry-pick" }),
			want: "Reset main to 1a2b3c4d \"Target\"?\n\n" +
				"This also ends the cherry-pick in progress.",
		},
		{
			name: "same commit, hard, files at risk",
			w:    with(func(w *resetWording) { w.Mode = "hard"; w.Same = true; w.Overwrite = true; w.Ends = "revert" }),
			want: "Reset main to 1a2b3c4d \"Target\" and overwrite the files below?\n\n" +
				"They are untracked or ignored, and Git can't restore them. Back up the ones you need first.\n\n" +
				"This also ends the revert in progress.",
		},
		{
			name: "same commit on a detached HEAD, nothing to end: the plain question",
			w:    with(func(w *resetWording) { w.Mode = "soft"; w.Same = true; w.Current = "" }),
			want: "Move HEAD to 1a2b3c4d \"Target\"?",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, promptmark.Strip(resetPrompt(tr, tc.w)))
		})
	}
}

func TestResetSameCommitHasSomethingToResetOnlyWhenItChangesSomething(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	for _, tc := range []struct {
		name string
		w    resetWording
		want bool
	}{
		{name: "soft with nothing to end", w: resetWording{Mode: "soft", Same: true}, want: false},
		{name: "soft that ends a cherry-pick", w: resetWording{Mode: "soft", Same: true, Ends: "cherry-pick"}, want: true},
		{name: "mixed with nothing staged", w: resetWording{Mode: "mixed", Same: true, TrackedChanges: true}, want: false},
		{name: "mixed with staged changes", w: resetWording{Mode: "mixed", Same: true, StagedChanges: true}, want: true},
		{name: "hard with nothing to discard", w: resetWording{Mode: "hard", Same: true, StagedChanges: true}, want: false},
		{name: "hard with tracked changes", w: resetWording{Mode: "hard", Same: true, TrackedChanges: true}, want: true},
		{name: "hard that ends a merge", w: resetWording{Mode: "hard", Same: true, Ends: "merge"}, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, anything := resetSameQuestion(tr, tc.w)
			assert.Equal(t, tc.want, anything)
		})
	}
}

func TestResetMenuPromptText(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	base := resetWording{Current: "main", Target: resetTargetLabel, Head: resetHeadLabel}
	with := func(change func(*resetWording)) resetWording {
		w := base
		change(&w)
		return w
	}
	for _, tc := range []struct {
		name string
		w    resetWording
		want string
	}{
		{
			name: "the question and what HEAD is at",
			w:    with(func(w *resetWording) { w.Unreachable = 2 }),
			want: "Reset main to 1a2b3c4d \"Target\"?\n\n" +
				"main is currently at 9f8e7d6c \"Head\". 2 of its commits would become unreachable from any branch.",
		},
		{
			name: "a merge in progress that a mixed or hard reset ends",
			w:    with(func(w *resetWording) { w.Ends = "merge" }),
			want: "Reset main to 1a2b3c4d \"Target\"?\n\n" +
				"main is currently at 9f8e7d6c \"Head\".\n\n" +
				"A mixed or hard reset also ends the merge in progress.",
		},
		{
			name: "a cherry-pick in progress",
			w:    with(func(w *resetWording) { w.Ends = "cherry-pick" }),
			want: "Reset main to 1a2b3c4d \"Target\"?\n\n" +
				"main is currently at 9f8e7d6c \"Head\".\n\n" +
				"A mixed or hard reset also ends the cherry-pick in progress.",
		},
		{
			name: "a revert in progress on the same commit",
			w:    with(func(w *resetWording) { w.Same = true; w.Ends = "revert" }),
			want: "Reset main to 1a2b3c4d \"Target\"?\n\n" +
				"A mixed or hard reset also ends the revert in progress.",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, promptmark.Strip(resetMenuPrompt(tr, tc.w)))
		})
	}
}
