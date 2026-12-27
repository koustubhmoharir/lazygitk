package controllers

import (
	"errors"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// submoduleTarget is the submodule an action started on, with its repository.
type submoduleTarget struct {
	c          *ControllerCommon
	git        *commands.GitCommand
	generation int
	config     *models.SubmoduleConfig
}

func newSubmoduleTarget(c *ControllerCommon, config *models.SubmoduleConfig) *submoduleTarget {
	return &submoduleTarget{c: c, git: c.Git(), generation: c.State().GetRepoGeneration(), config: config}
}

func (target *submoduleTarget) checkRepository() error {
	if target.c.Git() != target.git || target.c.State().GetRepoGeneration() != target.generation {
		return errors.New(target.c.Tr.BranchSyncRepositoryChanged)
	}
	return nil
}

// refresh shows the actual state, also after a failure: Git may have done a
// part of the work.
func (target *submoduleTarget) refresh() {
	if target.checkRepository() == nil {
		target.c.RefreshFromWorker(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES, types.SUBMODULES}})
	}
}

// inspect reads the submodule on a worker and hands the result to the UI thread.
func (target *submoduleTarget) inspect(
	status string,
	recordedIn git_commands.SubmoduleRecordedIn,
	then func(git_commands.SubmoduleUpdateInspection) error,
) error {
	return target.c.WithWaitingStatus(status, func(gocui.Task) error {
		if err := target.checkRepository(); err != nil {
			return err
		}
		inspection, err := target.git.Submodule.InspectSubmoduleUpdate(target.config, recordedIn)
		if err != nil {
			target.refresh()
			return err
		}
		target.c.OnUIThread(func() error {
			if err := target.checkRepository(); err != nil {
				return err
			}
			return then(inspection)
		})
		return nil
	})
}

func (target *submoduleTarget) placeholders() map[string]string {
	return map[string]string{"path": target.config.FullPath()}
}

// recordedCommit names the commit in a prompt or menu label.
func recordedCommit(inspection git_commands.SubmoduleUpdateInspection) string {
	commit := promptmark.Hash(utils.ShortHash(inspection.Recorded))
	if inspection.Subject != "" {
		commit += " " + inspection.Subject
	}
	return commit
}

// stagedCommitsWarning is "" when nothing is staged below.
func stagedCommitsWarning(tr *i18n.TranslationSet, staged []git_commands.SubmoduleStagedCommits) string {
	var lines []string
	for _, entry := range staged {
		for _, child := range entry.Submodules {
			lines = append(lines, utils.ResolvePlaceholderString(tr.SubmoduleWillBeUnstaged, map[string]string{
				"path":   promptmark.Path(path.Join(entry.Path, child)),
				"parent": promptmark.Path(entry.Path),
			}))
		}
	}
	return strings.Join(lines, "\n")
}

// joinParagraphs leaves out the empty ones.
func joinParagraphs(paragraphs ...string) string {
	return strings.Join(lo.Compact(paragraphs), "\n\n")
}

// leftBehindWarning is "" when no commits are on no branch.
func leftBehindWarning(tr *i18n.TranslationSet, leftBehind []git_commands.SubmoduleLeftBehind) string {
	if len(leftBehind) == 0 {
		return ""
	}
	lines := lo.Map(leftBehind, func(left git_commands.SubmoduleLeftBehind, _ int) string {
		template := tr.SubmoduleLeftBehindCommits
		if left.Count == 1 {
			template = tr.SubmoduleLeftBehindOneCommit
		}
		return utils.ResolvePlaceholderString(template,
			map[string]string{"path": left.Path, "count": strconv.Itoa(left.Count)})
	})
	return strings.Join(append(lines, tr.SubmoduleLeftBehindConsequence), "\n")
}

// updateSubmoduleToRecorded is g u s, in Submodules and in Files.
func updateSubmoduleToRecorded(c *ControllerCommon, config *models.SubmoduleConfig) error {
	target := newSubmoduleTarget(c, config)
	return target.inspect(c.Tr.UpdatingSubmoduleStatus, git_commands.SubmoduleInIndex,
		func(inspection git_commands.SubmoduleUpdateInspection) error {
			if len(inspection.LeftBehind) == 0 {
				return target.update(!inspection.Differs)
			}
			c.Confirm(types.ConfirmOpts{
				Title: c.Tr.SubmoduleUpdateTitle,
				Prompt: leftBehindWarning(c.Tr, inspection.LeftBehind) + "\n\n" +
					utils.ResolvePlaceholderString(c.Tr.SubmoduleUpdateConfirm,
						map[string]string{"commit": recordedCommit(inspection)}),
				HandleConfirm: func() error { return target.update(false) },
			})
			return nil
		})
}

// update also runs when the submodule is at its commit: those below it may not
// be, and it may belong on a branch.
func (target *submoduleTarget) update(unchanged bool) error {
	if err := target.checkRepository(); err != nil {
		return err
	}
	return target.c.WithWaitingStatus(target.c.Tr.UpdatingSubmoduleStatus, func(task gocui.Task) error {
		if err := target.checkRepository(); err != nil {
			return err
		}
		defer target.refresh()
		target.c.LogAction(target.c.Tr.Actions.UpdateSubmodule)
		if err := target.git.Submodule.UpdateToRecorded(target.config, true, task); err != nil {
			return err
		}
		if unchanged {
			target.c.OnUIThread(func() error {
				target.c.Toast(utils.ResolvePlaceholderString(target.c.Tr.SubmoduleAlreadyAtRecorded, target.placeholders()))
				return nil
			})
		}
		return nil
	})
}

// topLevelSubmodule finds the submodule a Files entry is. Paths of nested
// configs are relative to their own parent, so they are not considered.
func (self *FilesController) topLevelSubmodule(file *models.File) (*models.SubmoduleConfig, bool) {
	return lo.Find(self.c.Model().Submodules, func(config *models.SubmoduleConfig) bool {
		return config.ParentModule == nil && config.Path == file.Path
	})
}

func (self *FilesController) submoduleUpdateBinding() *types.Binding {
	return &types.Binding{
		CommandID:         "submodule.update",
		Verb:              "update",
		Handler:           self.updateSelectedSubmodule,
		GetDisabledReason: self.submoduleUpdateDisabledReason,
		Description:       self.c.Tr.SubmoduleUpdateTitle,
		Tooltip:           self.c.Tr.SubmoduleUpdateTooltip,
	}
}

func (self *FilesController) selectedSubmoduleToUpdate() (*models.SubmoduleConfig, bool) {
	nodes, _, _ := self.context().GetSelectedItems()
	if len(nodes) != 1 || nodes[0].File == nil || nodes[0].File.HasMergeConflicts {
		return nil, false
	}
	return self.topLevelSubmodule(nodes[0].File)
}

// submoduleUpdateDisabledReason is inapplicable rather than disabled, so that
// g u offers nothing on other entries.
func (self *FilesController) submoduleUpdateDisabledReason() *types.DisabledReason {
	if _, ok := self.selectedSubmoduleToUpdate(); !ok {
		return self.inspectNotApplicable()
	}
	return nil
}

func (self *FilesController) updateSelectedSubmodule() error {
	config, ok := self.selectedSubmoduleToUpdate()
	if !ok {
		return nil
	}
	return updateSubmoduleToRecorded(self.c, config)
}

// submoduleDiscardDisabledReason refuses x on a submodule that is new or moved
// here: HEAD has no commit for it to go back to.
func (self *FilesController) submoduleDiscardDisabledReason(nodes []*filetree.FileNode) *types.DisabledReason {
	file := findSubmoduleNode(nodes, self.c.Model().Submodules)
	if file == nil {
		return nil
	}
	added := file.ShortStatus != "" && file.ShortStatus[0] == 'A' && !file.HasMergeConflicts
	if added || file.IsRename() || slices.Contains([]string{"UA", "DU"}, file.ShortStatus) {
		return &types.DisabledReason{Text: self.c.Tr.SubmoduleNotInHead}
	}
	return nil
}

// discardSubmoduleChanges is x on a submodule: a menu of what takes it back to
// the commit that HEAD records. The menu is the confirmation.
func (self *FilesController) discardSubmoduleChanges(file *models.File) error {
	config, ok := self.topLevelSubmodule(file)
	if !ok {
		return nil
	}
	target := newSubmoduleTarget(self.c, config)
	return target.inspect(self.c.Tr.ResettingSubmoduleStatus, git_commands.SubmoduleInHead,
		func(inspection git_commands.SubmoduleUpdateInspection) error {
			item := target.discardItem(file, inspection)
			if item == nil {
				self.c.Toast(utils.ResolvePlaceholderString(self.c.Tr.SubmoduleNothingToDiscard, target.placeholders()))
				self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES, types.SUBMODULES}})
				return nil
			}
			return self.c.Menu(types.CreateMenuOptions{
				Title: config.FullPath(),
				Prompt: joinParagraphs(stagedCommitsWarning(self.c.Tr, inspection.Unstage),
					leftBehindWarning(self.c.Tr, inspection.LeftBehind)),
				Items: []*types.MenuItem{item},
			})
		})
}

// discardItem returns the one thing there is to discard, or nil.
func (target *submoduleTarget) discardItem(file *models.File, inspection git_commands.SubmoduleUpdateInspection) *types.MenuItem {
	tr := target.c.Tr
	restore := func() error { return target.restoreRecorded(file, inspection) }
	tooltip := ""
	switch {
	case inspection.Conflicted:
		tooltip = tr.SubmoduleResolvesConflict
	case inspection.Staged:
		tooltip = tr.SubmoduleUnstagesCommit
	}

	var label, commandID string
	onPress := restore
	switch {
	case inspection.Differs && inspection.Dirty:
		label, commandID = tr.SubmoduleStashAndCheckOutRecorded, "submodule.stash-and-reset"
	case inspection.Differs:
		label, commandID = tr.SubmoduleCheckOutRecorded, "submodule.check-out-recorded"
	case inspection.Dirty:
		label, commandID = tr.SubmoduleStashChanges, "submodule.stash-changes"
	case inspection.Conflicted:
		label, commandID = tr.SubmoduleResolveWithRecorded, "submodule.resolve-with-recorded"
		tooltip = ""
	case inspection.Staged || len(inspection.Unstage) > 0:
		label, commandID = tr.SubmoduleUnstageCommit, "submodule.unstage-commit"
		tooltip = ""
		// Commits staged below are unstaged on the way through restore.
		if len(inspection.Unstage) == 0 {
			onPress = func() error { return target.unstage(file) }
		}
	default:
		return nil
	}
	return &types.MenuItem{
		Label:     utils.ResolvePlaceholderString(label, map[string]string{"commit": recordedCommit(inspection)}),
		Tooltip:   tooltip,
		CommandID: commandID,
		Verb:      "discard",
		OnPress:   onPress,
	}
}

// unstage leaves the submodule's own checkout, and those below it, alone.
func (target *submoduleTarget) unstage(file *models.File) error {
	if err := target.checkRepository(); err != nil {
		return err
	}
	return target.c.WithWaitingStatus(target.c.Tr.ResettingSubmoduleStatus, func(gocui.Task) error {
		if err := target.checkRepository(); err != nil {
			return err
		}
		defer target.refresh()
		target.c.LogAction(target.c.Tr.Actions.ResetSubmodule)
		return target.git.WorkingTree.UnStageFile(file.Names(), file.Tracked)
	})
}

// restoreRecorded stashes only when the chosen item said so.
func (target *submoduleTarget) restoreRecorded(file *models.File, inspection git_commands.SubmoduleUpdateInspection) error {
	if err := target.checkRepository(); err != nil {
		return err
	}
	return target.c.WithWaitingStatus(target.c.Tr.ResettingSubmoduleStatus, func(task gocui.Task) error {
		if err := target.checkRepository(); err != nil {
			return err
		}
		defer target.refresh()
		// Checked first: stashing would already disturb an operation in progress.
		if err := target.git.Submodule.RejectSubmoduleOperation(target.config); err != nil {
			return err
		}
		target.c.LogAction(target.c.Tr.Actions.ResetSubmodule)
		if err := target.git.WorkingTree.UnStageFile(file.Names(), file.Tracked); err != nil {
			return err
		}
		if err := target.git.Submodule.UnstageSubmoduleCommits(inspection.Unstage); err != nil {
			return err
		}
		if inspection.Dirty {
			if err := target.git.Submodule.Stash(target.config); err != nil {
				return err
			}
		}
		return target.git.Submodule.UpdateToRecorded(target.config, true, task)
	})
}
