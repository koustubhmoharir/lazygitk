package controllers

import (
	"errors"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// Fork: g p in Remotes and in Remote branches prunes the remote-tracking branches
// that the remote no longer has (git_commands/fork_remote_prune.go). The remote
// is asked first, in the background, as a fetch asks for credentials. Nothing is
// removed until the user confirms the names. The deletion uses the same guard as
// tag deletion (fork_tag_delete.go): a repository that changed since the question
// was asked is not touched.

// forkPruneRemote asks the remote which of its branches are gone, then confirms.
func forkPruneRemote(c *ControllerCommon, remote string) error {
	repository := captureTagDeleteRepository(c)
	return c.WithWaitingStatus(fill(c.Tr.ForkPruneChecking, "remote", remote), func(task gocui.Task) error {
		if err := repository.check(); err != nil {
			return err
		}
		candidates, err := repository.git.Remote.RemotePruneCandidates(task, remote)
		if err != nil {
			return err
		}
		if len(candidates) == 0 {
			c.Toast(fill(c.Tr.ForkPruneNothing, "remote", remote))
			return nil
		}
		unreachable, err := repository.git.Remote.CountRemotePruneUnreachable(candidates)
		if err != nil {
			return err
		}
		c.OnUIThread(func() error {
			if err := repository.check(); err != nil {
				return err
			}
			c.Confirm(types.ConfirmOpts{
				Title:         fill(c.Tr.ForkPruneTitle, "remote", remote),
				Prompt:        forkPrunePrompt(c.Tr, remote, candidates, unreachable),
				HandleConfirm: func() error { return forkPruneDelete(c, repository, remote, candidates) },
			})
			return nil
		})
		return nil
	})
}

// forkPruneDelete removes the listed branches, or none of them when one moved.
func forkPruneDelete(c *ControllerCommon, repository tagDeleteRepository, remote string, candidates []git_commands.RemotePruneCandidate) error {
	if err := repository.check(); err != nil {
		return err
	}
	c.LogAction(c.Tr.ForkPruneAction)
	if err := repository.git.Remote.DeleteRemotePruneCandidates(candidates); err != nil {
		return errors.New(fill(c.Tr.ForkPruneFailed, "error", err.Error()))
	}
	c.Toast(forkPruneRemoved(c.Tr, remote, len(candidates)))
	c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.BRANCHES, types.REMOTES, types.COMMITS}})
	return nil
}

// forkPrunePromptNames is how many names a confirmation lists; the rest are counted.
const forkPrunePromptNames = 20

// forkPrunePrompt asks the question, names the branches, and says what the
// deletion would leave unreachable, when it would leave any.
func forkPrunePrompt(tr *i18n.TranslationSet, remote string, candidates []git_commands.RemotePruneCandidate, unreachable int) string {
	paragraphs := []string{forkPruneQuestion(tr, remote, len(candidates))}

	shown := lo.Map(candidates[:min(len(candidates), forkPrunePromptNames)],
		func(candidate git_commands.RemotePruneCandidate, _ int) string {
			return promptmark.RemoteBranch(strings.TrimPrefix(candidate.Ref, "refs/remotes/"))
		})
	if more := len(candidates) - forkPrunePromptNames; more > 0 {
		shown = append(shown, fill(tr.ForkPruneAndMore, "count", promptmark.Count(strconv.Itoa(more))))
	}
	paragraphs = append(paragraphs, strings.Join(shown, "\n"))

	if unreachable > 0 {
		paragraphs = append(paragraphs, forkPruneUnreachable(tr, unreachable))
	}
	return strings.Join(paragraphs, "\n\n")
}

func forkPruneQuestion(tr *i18n.TranslationSet, remote string, count int) string {
	if count == 1 {
		return fill(tr.ForkPruneQuestionOne, "remote", promptmark.Remote(remote))
	}
	return fill(tr.ForkPruneQuestionMany, "count", promptmark.Count(strconv.Itoa(count)), "remote", promptmark.Remote(remote))
}

func forkPruneUnreachable(tr *i18n.TranslationSet, count int) string {
	if count == 1 {
		return tr.ForkPruneUnreachableOne
	}
	return fill(tr.ForkPruneUnreachableMany, "count", promptmark.Count(strconv.Itoa(count)))
}

func forkPruneRemoved(tr *i18n.TranslationSet, remote string, count int) string {
	if count == 1 {
		return fill(tr.ForkPruneRemovedOne, "remote", remote)
	}
	return fill(tr.ForkPruneRemovedMany, "count", strconv.Itoa(count), "remote", remote)
}
