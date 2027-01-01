package controllers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: # in Commits opens a prompt to go to a branch, tag or commit. The suggestions
// are the branches, remote branches and tags (helpers/fork_go_to_ref_suggestions.go).
// The typed name is classified as checkout by name classifies it
// (ClassifyCheckoutByName), on a worker. A branch, remote branch or tag goes to its
// commit, and a typed commit is used as it is. An ambiguous name, a name that is not
// found, "-" and an empty input are refused. The commit is then shown by the same path
// as w v (fork_show_in_commits.go). The repository is captured when the prompt opens,
// and a change before the prompt is confirmed or its result lands is refused, as
// branchPlacementFlow refuses it. Like w v, the key is navigation: it stays enabled
// while Commits holds an explicit commit selection.

// goToRefBinding is # in Commits. Its keys come from the command ID in the keymap.
func (self *LocalCommitsController) goToRefBinding() *types.Binding {
	return &types.Binding{
		CommandID:   "commits.go-to-ref",
		Verb:        "go-to",
		Description: self.c.Tr.GoToRef,
		Handler:     self.goToRef,
	}
}

// goToRef opens the go-to prompt for the repository current now.
func (self *LocalCommitsController) goToRef() error {
	git := self.c.Git()
	self.c.Prompt(types.PromptOpts{
		Title:               self.c.Tr.GoToRefPrompt,
		FindSuggestionsFunc: self.c.Helpers().Suggestions.GetGoToRefSuggestionsFunc(),
		HandleClose:         func() error { return self.checkGoToRefRepository(git) },
		HandleConfirm:       func(response string) error { return self.confirmGoToRef(git, response) },
	})
	return nil
}

func (self *LocalCommitsController) checkGoToRefRepository(git *commands.GitCommand) error {
	if self.c.Git() != git {
		return errors.New(self.c.Tr.GoToRefRepositoryChanged)
	}
	return nil
}

// confirmGoToRef classifies the trimmed input on a worker, then shows its commit on the
// UI thread, or refuses it there.
func (self *LocalCommitsController) confirmGoToRef(git *commands.GitCommand, response string) error {
	c := self.c
	input := strings.TrimSpace(response)
	if err := self.checkGoToRefRepository(git); err != nil {
		return err
	}
	if input == "" {
		return errors.New(c.Tr.GoToRefEmpty)
	}
	return c.WithWaitingStatus(c.Tr.FindingCommitStatus, func(gocui.Task) error {
		hash, findErr := self.goToRefCommit(git, input)
		c.OnUIThread(func() error {
			if err := self.checkGoToRefRepository(git); err != nil {
				return err
			}
			if findErr != nil {
				return findErr
			}
			return showCommitInCommits(c, hash)
		})
		return nil
	})
}

// goToRefCommit returns the commit that input names. A name that is ambiguous, that
// names no commit, or that is "-", is refused with an error, which the UI thread shows.
// Errors of git itself are returned too. It runs git, so it is called on a worker.
func (self *LocalCommitsController) goToRefCommit(git *commands.GitCommand, input string) (string, error) {
	target, err := git.Branch.ClassifyCheckoutByName(input)
	if err != nil {
		return "", err
	}
	switch target.Kind {
	case git_commands.CheckoutByNameLocalBranch, git_commands.CheckoutByNameRemoteBranch, git_commands.CheckoutByNameTag:
		// ResolveRefCommitHash peels an annotated tag to its commit.
		return git.Commit.ResolveRefCommitHash(target.FullRef)
	case git_commands.CheckoutByNameCommit:
		return target.OID, nil
	case git_commands.CheckoutByNameAmbiguous:
		return "", fmt.Errorf(self.c.Tr.CheckoutByNameAmbiguous, input, helpers.JoinAlternatives(target.Refs))
	}
	// Not found, or "-", which is the previous checkout and not a commit to go to.
	return "", fmt.Errorf(self.c.Tr.GoToRefNotFound, input)
}
