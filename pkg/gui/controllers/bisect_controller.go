package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

type BisectController struct {
	baseController
	*ListControllerTrait[*models.Commit]
	c *ControllerCommon
}

var _ types.IController = &BisectController{}

func NewBisectController(
	c *ControllerCommon,
) *BisectController {
	return &BisectController{
		baseController: baseController{},
		c:              c,
		ListControllerTrait: NewListControllerTrait(
			c,
			c.Contexts().LocalCommits,
			c.Contexts().LocalCommits.GetSelected,
			c.Contexts().LocalCommits.GetSelectedItems,
		),
	}
}

func (self *BisectController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	bindings := []*types.Binding{
		{
			CommandID:   "bisect.options-menu",
			Verb:        "bisect-options",
			Keys:        opts.GetKeys(opts.Config.Commits.ViewBisectOptions),
			Handler:     opts.Guards.OutsideFilterModeFor(self.c.Tr.FilteredLogBisect, self.withItem(self.openMenu)),
			Description: self.c.Tr.ViewBisectOptions,
			OpensMenu:   true,
		},
	}

	// Fork: disabled while Commits holds an explicit set (see fork_commit_multi_select.go).
	return guardCommitSelectionBindings(self.c.Contexts().LocalCommits, self.c.Tr.ClearCommitSelectionFirst, bindings)
}

func (self *BisectController) openMenu(commit *models.Commit) error {
	// no shame in getting this directly rather than using the cached value
	// given how cheap it is to obtain
	info := self.c.Git().Bisect.GetInfo()
	if info.Started() {
		return self.openMidBisectMenu(info, commit)
	}
	return self.openStartBisectMenu(info, commit)
}

func (self *BisectController) openMidBisectMenu(info *git_commands.BisectInfo, commit *models.Commit) error {
	// if there is not yet a 'current' bisect commit, or if we have
	// selected the current commit, we need to jump to the next 'current' commit
	// after we perform a bisect action. The reason we don't unconditionally jump
	// is that sometimes the user will want to go and mark a few commits as skipped
	// in a row and they wouldn't want to be jumped back to the current bisect
	// commit each time.
	// Originally we were allowing the user to, from the bisect menu, select whether
	// they were talking about the selected commit or the current bisect commit,
	// and that was a bit confusing (and required extra keypresses).
	selectCurrentAfter := info.GetCurrentHash() == "" || info.GetCurrentHash() == commit.Hash()
	// we need to wait to reselect if our bisect commits aren't ancestors of our 'start'
	// ref, because we'll be reloading our commits in that case.
	waitToReselect := selectCurrentAfter && !self.c.Git().Bisect.ReachableFromStart(info)

	// If we have a current hash already, then we always want to use that one. If
	// not, we're still picking the initial commits before we really start, so
	// use the selected commit in that case.

	bisecting := info.GetCurrentHash() != ""
	hashToMark := lo.Ternary(bisecting, info.GetCurrentHash(), commit.Hash())
	labelToMark := self.c.Helpers().Bisect.CommitLabel(hashToMark)

	// For marking a commit as bad, when we're not already bisecting, we require
	// a single item selected, but once we are bisecting, it doesn't matter because
	// the action applies to the HEAD commit rather than the selected commit.
	var singleItemIfNotBisecting *types.DisabledReason
	if !bisecting {
		singleItemIfNotBisecting = self.require(self.singleItemSelected())()
	}

	skipLabel := self.c.Tr.Bisect.SkipCurrent
	if !bisecting {
		skipLabel = self.c.Tr.BisectSkipFirst
	}

	menuItems := []*types.MenuItem{
		{
			CommandID: "bisect.mark-new",
			Verb:      "mark-bisect-new",
			Label:     fmt.Sprintf(self.c.Tr.Bisect.Mark, labelToMark, info.NewTerm()),
			OnPress: func() error {
				self.c.LogAction(self.c.Tr.Actions.BisectMark)
				if err := self.c.Git().Bisect.Mark(hashToMark, info.NewTerm()); err != nil {
					return err
				}

				return self.afterMark(selectCurrentAfter, waitToReselect)
			},
			DisabledReason: singleItemIfNotBisecting,
			Keys:           menuKey('b'),
		},
		{
			CommandID: "bisect.mark-old",
			Verb:      "mark-bisect-old",
			Label:     fmt.Sprintf(self.c.Tr.Bisect.Mark, labelToMark, info.OldTerm()),
			OnPress: func() error {
				self.c.LogAction(self.c.Tr.Actions.BisectMark)
				if err := self.c.Git().Bisect.Mark(hashToMark, info.OldTerm()); err != nil {
					return err
				}

				return self.afterMark(selectCurrentAfter, waitToReselect)
			},
			DisabledReason: singleItemIfNotBisecting,
			Keys:           menuKey('g'),
		},
		{
			CommandID: "bisect.skip-current",
			Verb:      "skip-bisect",
			Label:     fmt.Sprintf(skipLabel, labelToMark),
			OnPress: func() error {
				self.c.LogAction(self.c.Tr.Actions.BisectSkip)
				if err := self.c.Git().Bisect.Skip(hashToMark); err != nil {
					return err
				}

				return self.afterMark(selectCurrentAfter, waitToReselect)
			},
			DisabledReason: singleItemIfNotBisecting,
			Keys:           menuKey('s'),
		},
	}
	if info.GetCurrentHash() != "" && info.GetCurrentHash() != commit.Hash() {
		menuItems = append(menuItems, lo.ToPtr(types.MenuItem{
			CommandID: "bisect.skip-selected",
			Verb:      "skip-bisect",
			Label:     fmt.Sprintf(self.c.Tr.Bisect.SkipSelected, self.c.Helpers().Bisect.CommitLabel(commit.Hash())),
			OnPress: func() error {
				self.c.LogAction(self.c.Tr.Actions.BisectSkip)
				if err := self.c.Git().Bisect.Skip(commit.Hash()); err != nil {
					return err
				}

				return self.afterMark(selectCurrentAfter, waitToReselect)
			},
			DisabledReason: self.require(self.singleItemSelected())(),
			Keys:           menuKey('S'),
		}))
	}
	menuItems = append(menuItems, lo.ToPtr(types.MenuItem{
		CommandID: "bisect.reset",
		Verb:      "reset-bisect",
		Label:     self.c.Tr.Bisect.ResetOption,
		OnPress: func() error {
			return self.c.Helpers().Bisect.Reset()
		},
		Keys: menuKey('r'),
	}))

	return self.c.Menu(types.CreateMenuOptions{
		Title: self.c.Tr.Bisect.BisectMenuTitle,
		Items: menuItems,
	})
}

func (self *BisectController) openStartBisectMenu(info *git_commands.BisectInfo, commit *models.Commit) error {
	return self.c.Menu(types.CreateMenuOptions{
		Title: self.c.Tr.Bisect.BisectMenuTitle,
		Items: []*types.MenuItem{
			{
				CommandID: "bisect.start-mark-new",
				Verb:      "start-bisect-new",
				Label:     fmt.Sprintf(self.c.Tr.Bisect.MarkStart, self.c.Helpers().Bisect.CommitLabel(commit.Hash()), info.NewTerm()),
				OnPress: func() error {
					self.c.LogAction(self.c.Tr.Actions.StartBisect)
					if err := self.c.Git().Bisect.Start(); err != nil {
						return err
					}

					if err := self.c.Git().Bisect.Mark(commit.Hash(), info.NewTerm()); err != nil {
						return err
					}

					self.c.Helpers().Bisect.PostBisectCommandRefresh()
					return nil
				},
				DisabledReason: self.require(self.singleItemSelected())(),
				Keys:           menuKey('b'),
			},
			{
				CommandID: "bisect.start-mark-old",
				Verb:      "start-bisect-old",
				Label:     fmt.Sprintf(self.c.Tr.Bisect.MarkStart, self.c.Helpers().Bisect.CommitLabel(commit.Hash()), info.OldTerm()),
				OnPress: func() error {
					self.c.LogAction(self.c.Tr.Actions.StartBisect)
					if err := self.c.Git().Bisect.Start(); err != nil {
						return err
					}

					if err := self.c.Git().Bisect.Mark(commit.Hash(), info.OldTerm()); err != nil {
						return err
					}

					self.c.Helpers().Bisect.PostBisectCommandRefresh()
					return nil
				},
				DisabledReason: self.require(self.singleItemSelected())(),
				Keys:           menuKey('g'),
			},
			{
				CommandID: "bisect.start-custom-terms",
				Verb:      "start-bisect",
				Label:     self.c.Tr.Bisect.ChooseTerms,
				OnPress: func() error {
					return self.promptOldTerm("", "")
				},
				Keys: menuKey('t'),
			},
		},
	})
}

// promptOldTerm asks for the term of the old commits. A term that Git refuses is asked for
// again, with the reason, and the typed text kept.
func (self *BisectController) promptOldTerm(initialContent string, refusal string) error {
	if refusal != "" {
		self.c.ErrorToast(refusal)
	}
	self.c.Prompt(types.PromptOpts{
		Title:          self.c.Tr.Bisect.OldTermPrompt,
		InitialContent: initialContent,
		HandleConfirm: func(oldTerm string) error {
			if err := self.c.Git().Bisect.CheckOldTerm(oldTerm); err != nil {
				return self.promptOldTerm(oldTerm, err.Error())
			}
			return self.promptNewTerm(oldTerm, "", "")
		},
	})
	return nil
}

// promptNewTerm asks for the term of the new commits. A pair of terms that Git refuses is asked
// for again, with the reason, and the typed text kept.
func (self *BisectController) promptNewTerm(oldTerm string, initialContent string, refusal string) error {
	if refusal != "" {
		self.c.ErrorToast(refusal)
	}
	self.c.Prompt(types.PromptOpts{
		Title:          self.c.Tr.Bisect.NewTermPrompt,
		InitialContent: initialContent,
		HandleConfirm: func(newTerm string) error {
			if err := self.c.Git().Bisect.CheckTerms(oldTerm, newTerm); err != nil {
				return self.promptNewTerm(oldTerm, newTerm, err.Error())
			}
			self.c.LogAction(self.c.Tr.Actions.StartBisect)
			if err := self.c.Git().Bisect.StartWithTerms(oldTerm, newTerm); err != nil {
				// Git has already started the bisect when it refuses the terms, so it is reset.
				if resetErr := self.c.Git().Bisect.Reset(); resetErr != nil {
					return resetErr
				}
				return self.promptNewTerm(oldTerm, newTerm, err.Error())
			}
			self.c.Helpers().Bisect.PostBisectCommandRefresh()
			return nil
		},
	})
	return nil
}

func (self *BisectController) showBisectCompleteMessage(candidateHashes []string) error {
	info := self.c.Git().Bisect.GetInfo()
	self.c.Confirm(types.ConfirmOpts{
		Title:  self.c.Tr.Bisect.CompleteTitle,
		Prompt: self.c.Helpers().Bisect.FirstBadPrompt(info, candidateHashes),
		HandleConfirm: func() error {
			self.c.LogAction(self.c.Tr.Actions.ResetBisect)
			if err := self.c.Git().Bisect.Reset(); err != nil {
				return err
			}

			self.c.Helpers().Bisect.PostBisectCommandRefresh()
			return nil
		},
	})

	return nil
}

func (self *BisectController) afterMark(selectCurrent bool, waitToReselect bool) error {
	done, candidateHashes, err := self.c.Git().Bisect.IsDone()
	if err != nil {
		return err
	}

	if err := self.afterBisectMarkRefresh(selectCurrent, waitToReselect); err != nil {
		return err
	}

	if done {
		return self.showBisectCompleteMessage(candidateHashes)
	}

	return nil
}

func (self *BisectController) afterBisectMarkRefresh(selectCurrent bool, waitToReselect bool) error {
	selectFn := func() error {
		if selectCurrent {
			self.selectCurrentBisectCommit()
		}
		return nil
	}

	if waitToReselect {
		self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{}, Then: selectFn})
		return nil
	}

	if err := selectFn(); err != nil {
		return err
	}

	self.c.Helpers().Bisect.PostBisectCommandRefresh()
	return nil
}

func (self *BisectController) selectCurrentBisectCommit() {
	info := self.c.Git().Bisect.GetInfo()
	if info.GetCurrentHash() != "" {
		// find index of commit with that hash, move cursor to that.
		for i, commit := range self.c.Model().Commits {
			if commit.Hash() == info.GetCurrentHash() {
				self.context().SetSelection(i)
				self.context().HandleFocus(types.OnFocusOpts{})
				break
			}
		}
	}
}

func (self *BisectController) context() *context.LocalCommitsContext {
	return self.c.Contexts().LocalCommits
}
