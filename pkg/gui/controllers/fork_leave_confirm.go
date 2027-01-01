package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// Escape that would close a comparison, a merge review or a custom patch asks first: a press too
// many would otherwise lose it. A second Escape cancels the question.

// confirmByEscape asks, and calls leave when the user confirms.
func confirmByEscape(c *ControllerCommon, title string, prompt string, leave func() error) {
	c.Confirm(types.ConfirmOpts{Title: title, Prompt: prompt, HandleConfirm: leave})
}

// confirmUnlessUnsaved is confirmByEscape for a leave that asks about unsaved edits itself. That
// question has a Cancel, and is then the only one.
func confirmUnlessUnsaved(c *ControllerCommon, title string, prompt string, leave func()) {
	if session := c.Contexts().Files.EditSession(); session != nil && session.AnyModified() {
		leave()
		return
	}
	confirmByEscape(c, title, prompt, func() error {
		leave()
		return nil
	})
}

// leaveRevisionComparisonByEscape asks before leave closes a comparison of revisions or the merge
// review that has a list of files.
func leaveRevisionComparisonByEscape(c *ControllerCommon, r *context.Comparison, leave func()) {
	if r.Merge != nil {
		confirmUnlessUnsaved(c, c.Tr.LeaveMergeReviewConfirmTitle, mergeReviewText(c.Tr, r.Merge.Merge), leave)
		return
	}
	side := func(rev, ref string) string {
		switch {
		case ref != "":
			return promptmark.RefAs(ref, git_commands.RefShortName(ref))
		case rev == git_commands.ComparisonIndex:
			return "Stgd"
		case rev == "":
			return "Work"
		default:
			return promptmark.Hash(utils.ShortHash(rev))
		}
	}
	confirmUnlessUnsaved(c, c.Tr.LeaveComparisonConfirmTitle,
		fmt.Sprintf(c.Tr.LeaveComparisonText, side(r.Left, r.LeftRef), side(r.Right, r.RightRef)), leave)
}

// ConfirmLeaveMergeReview asks before leave closes the review of a single file, which has no list
// to go back to.
func ConfirmLeaveMergeReview(c *ControllerCommon, merge mergegit.Version, leave func()) {
	confirmByEscape(c, c.Tr.LeaveMergeReviewConfirmTitle, mergeReviewText(c.Tr, merge), func() error {
		leave()
		return nil
	})
}

// mergeReviewText names the merge commit under review by its hash and subject.
func mergeReviewText(tr *i18n.TranslationSet, merge mergegit.Version) string {
	name := promptmark.Hash(utils.ShortHash(merge.Hash))
	if merge.Subject != "" {
		name += " " + presentation.CommitSubject(merge.Subject)
	}
	return fmt.Sprintf(tr.LeaveMergeReviewText, name)
}

// leaveFileComparisonByEscape asks before the comparison of two files or texts is left, and then
// calls then, which moves the focus.
func leaveFileComparisonByEscape(c *ControllerCommon, then func()) {
	session := c.Contexts().Files.EditSession()
	side := func(side filediff.Side) string {
		name := fileSideName(c.Tr, session, side)
		if session.FilePath(side) == "" {
			return name
		}
		return promptmark.Path(name)
	}
	confirmUnlessUnsaved(c, c.Tr.LeaveComparisonConfirmTitle,
		fmt.Sprintf(c.Tr.LeaveComparisonText, side(filediff.SideOld), side(filediff.SideNew)),
		func() { LeaveFileComparison(c, then) })
}

// resetModeByEscape resets a mode as its reset button does, after a question for those that
// Escape is not to close by accident.
func resetModeByEscape(c *ControllerCommon, mode helpers.ModeStatus) error {
	switch mode.Kind {
	case helpers.ModeCustomPatch:
		count := len(c.Git().Patch.PatchBuilder.FilesInPatch())
		prompt := c.Tr.CustomPatchHasOneFile
		if count != 1 {
			prompt = fmt.Sprintf(c.Tr.CustomPatchHasFiles, count)
		}
		confirmByEscape(c, c.Tr.DiscardCustomPatchConfirmTitle, prompt, mode.Reset)
	default:
		return mode.Reset()
	}
	return nil
}
