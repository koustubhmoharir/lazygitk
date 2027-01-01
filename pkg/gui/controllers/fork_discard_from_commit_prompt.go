package controllers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// Fork: the question of discarding the changes to some files from a commit. It names the files and
// the commit, then what else the discard does: the commits after the commit are rebased, and a
// custom patch is discarded. discardFromCommitQuestion reads the counts from Git.

// discardFromCommitOptions describes what discarding the changes to Paths from a commit does.
type discardFromCommitOptions struct {
	// Paths are the paths of the changed files that are discarded.
	Paths []string
	// Label names the commit, as historyCommitLabel does.
	Label string
	// Rebased is the number of commits after the commit, which the discard rebases.
	Rebased int
	// CustomPatch is set when a custom patch is active, which the discard discards too.
	CustomPatch bool
}

// discardFromCommitPrompt words the question. Paragraphs are separated by an empty line.
func discardFromCommitPrompt(tr *i18n.TranslationSet, opts discardFromCommitOptions) string {
	var question string
	if len(opts.Paths) == 1 {
		question = fmt.Sprintf(tr.DiscardFromCommitOnePrompt, promptmark.Path(opts.Paths[0]), opts.Label)
	} else {
		question = fmt.Sprintf(tr.DiscardFromCommitManyPrompt, len(opts.Paths), opts.Label)
	}
	paragraphs := []string{question}
	if opts.Rebased > 0 {
		paragraphs = append(paragraphs, countText(opts.Rebased, tr.DiscardFromCommitRebasedOne, tr.DiscardFromCommitRebasedMany))
	}
	if opts.CustomPatch {
		paragraphs = append(paragraphs, tr.DiscardFromCommitCustomPatch)
	}
	return strings.Join(paragraphs, "\n\n")
}

// discardFromCommitQuestion words the discard of the given changed files from the captured commit,
// which is the first of its targets. The commits after it are counted from Git now, as the drop
// question counts them.
func (self *CommitFilesController) discardFromCommitQuestion(target *historyTarget, files []*models.CommitFile) (string, error) {
	hash := target.targets.Commits[0].Hash()
	label, err := historyCommitLabel(self.c, hash)
	if err != nil {
		return "", err
	}
	counts, err := self.c.Git().Branch.CountRewrittenCommits([]string{hash})
	if err != nil {
		return "", err
	}
	opts := discardFromCommitOptions{
		Label:       label,
		Rebased:     counts.Others,
		CustomPatch: self.c.Git().Patch.PatchBuilder.Active(),
	}
	for _, file := range files {
		opts.Paths = append(opts.Paths, file.Path)
	}
	return discardFromCommitPrompt(self.c.Tr, opts), nil
}
