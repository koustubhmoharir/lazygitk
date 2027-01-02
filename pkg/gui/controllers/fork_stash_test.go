package controllers

import (
	"errors"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

func TestStashUnavailable(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	submodule := &models.SubmoduleConfig{Name: "lib", Path: "lib"}
	subs := []*models.SubmoduleConfig{submodule}
	tracked := &models.File{Path: "a", Tracked: true, HasUnstagedChanges: true}
	trackedStaged := &models.File{Path: "s", Tracked: true, HasStagedChanges: true}
	untracked := &models.File{Path: "u"}
	submoduleChange := &models.File{Path: "lib", Tracked: true, HasUnstagedChanges: true}

	scenarios := []struct {
		name     string
		choice   stashChoice
		files    []*models.File
		expected string
	}{
		{name: "tracked: nothing", choice: stashTrackedChanges, files: nil, expected: tr.StashNoTrackedChanges},
		{name: "tracked: only untracked files", choice: stashTrackedChanges, files: []*models.File{untracked}, expected: tr.StashNoTrackedChanges},
		{name: "tracked: a tracked change", choice: stashTrackedChanges, files: []*models.File{untracked, tracked}},
		{name: "tracked: only a submodule", choice: stashTrackedChanges, files: []*models.File{submoduleChange}, expected: tr.StashNoTrackedChanges},
		{name: "untracked: nothing", choice: stashUntrackedChanges, files: nil, expected: tr.StashNothingToStash},
		{name: "untracked: only a submodule", choice: stashUntrackedChanges, files: []*models.File{submoduleChange}, expected: tr.StashNothingToStash},
		{name: "untracked: an untracked file", choice: stashUntrackedChanges, files: []*models.File{untracked}},
		{name: "staged: none", choice: stashStagedChanges, files: []*models.File{tracked}, expected: tr.StashNoStagedChanges},
		{name: "staged: one", choice: stashStagedChanges, files: []*models.File{tracked, trackedStaged}},
		{name: "unstaged: only staged", choice: stashUnstagedChanges, files: []*models.File{trackedStaged}, expected: tr.StashNoUnstagedChanges},
		{name: "unstaged: an unstaged change", choice: stashUnstagedChanges, files: []*models.File{tracked}},
		{name: "unstaged: an untracked file is not one", choice: stashUnstagedChanges, files: []*models.File{untracked}, expected: tr.StashNoUnstagedChanges},
	}
	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			reason := stashUnavailable(tr, s.choice, s.files, subs)
			if s.expected == "" {
				assert.Nil(t, reason)
			} else {
				assert.NotNil(t, reason)
				assert.Equal(t, s.expected, reason.Text)
			}
		})
	}
}

func TestStashStagedNote(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	modified := git_commands.StashStagedChange{Path: "a"}
	deleted := git_commands.StashStagedChange{Path: "c"}
	added := git_commands.StashStagedChange{Path: "n", Added: true}

	assert.Equal(t, "", stashStagedNote(tr, nil, nil))
	assert.Equal(t, "", stashStagedNote(tr, []git_commands.StashStagedChange{modified}, errors.New("no stash")))
	assert.Equal(t, tr.StashStagedBackUnstaged, stashStagedNote(tr, []git_commands.StashStagedChange{modified, deleted}, nil))
	assert.Equal(t, tr.StashStagedBackUnstagedNotNew, stashStagedNote(tr, []git_commands.StashStagedChange{modified, added}, nil))
	assert.Equal(t, "", stashStagedNote(tr, []git_commands.StashStagedChange{added}, nil))
}

func TestStashQuestions(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	entry := &models.StashEntry{Index: 1, Name: "WIP on main: 1a2b3c4 subject"}

	assert.Equal(t, "The changes of stash@{1} WIP on main: 1a2b3c4 subject will be added to your files.",
		promptmark.Strip(stashApplyQuestion(tr, entry, "")))
	assert.Equal(t, "The changes of stash@{1} WIP on main: 1a2b3c4 subject will be added to your files. Staged changes will come back unstaged.",
		promptmark.Strip(stashApplyQuestion(tr, entry, tr.StashStagedBackUnstaged)))
	assert.Equal(t, "The changes of stash@{1} WIP on main: 1a2b3c4 subject will be added to your files, and the stash will be dropped. "+
		"Staged changes will come back unstaged, except for new files. If there are conflicts, the stash will be kept.",
		promptmark.Strip(stashPopQuestion(tr, entry, tr.StashStagedBackUnstagedNotNew)))
	assert.Equal(t, "The changes of stash@{1} WIP on main: 1a2b3c4 subject will be added to your files, and the stash will be dropped. "+
		"If there are conflicts, the stash will be kept.",
		promptmark.Strip(stashPopQuestion(tr, entry, "")))
}

func TestStashDropQuestion(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	first := &models.StashEntry{Index: 0, Name: "first"}
	second := &models.StashEntry{Index: 1, Name: "second"}

	title, prompt := stashDropQuestion(tr, []*models.StashEntry{second})
	assert.Equal(t, "Drop the stash?", title)
	assert.Equal(t, "The changes in stash@{1} second will be lost.", promptmark.Strip(prompt))

	title, prompt = stashDropQuestion(tr, []*models.StashEntry{first, second})
	assert.Equal(t, "Drop 2 stashes?", title)
	assert.Equal(t, "The changes in them will be lost.\n\nstash@{0} first\nstash@{1} second", promptmark.Strip(prompt))
}
