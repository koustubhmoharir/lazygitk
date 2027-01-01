package controllers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// Fork: Delete on tags. The commits that deleting the
// tags here would leave unreachable are counted in the background before the
// menu opens, as for branches, so Escape stops the count and no menu opens. The
// menu names the tags and says the count. Choosing a remote starts the deletion
// at once.

// tagDeleteRepository is the repository that a deletion started in. The count
// runs on a worker, so the menu opens only if it is still that repository.
type tagDeleteRepository struct {
	c          *ControllerCommon
	git        *commands.GitCommand
	generation int
}

func captureTagDeleteRepository(c *ControllerCommon) tagDeleteRepository {
	return tagDeleteRepository{c: c, git: c.Git(), generation: c.State().GetRepoGeneration()}
}

func (target tagDeleteRepository) check() error {
	if target.c.Git() != target.git || target.c.State().GetRepoGeneration() != target.generation {
		return errors.New(target.c.Tr.BranchSyncRepositoryChanged)
	}
	return nil
}

// forkDelete counts the unreachable commits, then opens the menu.
func (self *TagsController) forkDelete(tags []*models.Tag) error {
	c := self.c
	repository := captureTagDeleteRepository(c)
	names := tagNames(tags)
	return c.WithWaitingStatus(tagDeleteCheckingStatus(c, tags), func(gocui.Task) error {
		if err := repository.check(); err != nil {
			return err
		}
		unreachable, err := repository.git.Tag.CountTagDeleteUnreachable(names)
		if err != nil {
			return err
		}
		c.OnUIThread(func() error {
			if err := repository.check(); err != nil {
				return err
			}
			return self.deleteMenu(tags, unreachable)
		})
		return nil
	})
}

func (self *TagsController) deleteMenu(tags []*models.Tag, unreachable int) error {
	c := self.c
	many := len(tags) > 1
	items := []*types.MenuItem{
		{
			CommandID: "tag.delete-local",
			Verb:      "delete",
			Label:     lo.Ternary(many, c.Tr.DeleteLocalTags, c.Tr.DeleteLocalTag),
			Keys:      menuKey('c'),
			OnPress: func() error {
				return self.localDelete(tags)
			},
		},
		{
			CommandID: "tag.delete-remote",
			Verb:      "delete",
			Label:     lo.Ternary(many, c.Tr.DeleteRemoteTags, c.Tr.DeleteRemoteTag),
			Keys:      menuKey('r'),
			OpensMenu: true,
			OnPress: func() error {
				return self.deleteOnRemote(tags, false)
			},
		},
		{
			CommandID: "tag.delete-local-and-remote",
			Verb:      "delete",
			Label:     lo.Ternary(many, c.Tr.DeleteLocalAndRemoteTags, c.Tr.DeleteLocalAndRemoteTag),
			Keys:      menuKey('b'),
			OpensMenu: true,
			OnPress: func() error {
				return self.deleteOnRemote(tags, true)
			},
		},
	}

	return c.Menu(types.CreateMenuOptions{
		Title:  tagDeleteTitle(c, tags),
		Prompt: tagDeletePrompt(c, tags, unreachable),
		Items:  items,
	})
}

// deleteOnRemote asks for the remote, and the choice starts the deletion. With
// local, the tags are also deleted here, after the remote ones.
func (self *TagsController) deleteOnRemote(tags []*models.Tag, local bool) error {
	c := self.c
	// The fork uses configured remotes in place of the upstream free-text prompt.
	return forkRemotePicker(c, tagDeleteRemoteTitle(c, tags), "origin", false, nil, func(upstream string) error {
		return helpers.WithInlineStatusOnItems(c.HelperCommon, tags, types.ItemOperationDeleting, context.TAGS_CONTEXT_KEY, func(task gocui.Task) error {
			c.LogAction(c.Tr.Actions.DeleteRemoteTag)
			if err := c.Git().Remote.DeleteRemoteTag(task, upstream, tagNames(tags)); err != nil {
				return err
			}
			c.Toast(tagDeletedOnRemote(c, tags, upstream))
			if !local {
				c.RefreshFromWorker(types.RefreshOptions{Scope: []types.RefreshableView{types.COMMITS, types.TAGS}})
				return nil
			}
			c.LogAction(c.Tr.Actions.DeleteLocalTag)
			if err := c.Git().Tag.LocalDelete(tagNames(tags)); err != nil {
				return err
			}
			self.refreshAfterLocalDelete()
			return nil
		})
	})
}

func tagDeleteCheckingStatus(c *ControllerCommon, tags []*models.Tag) string {
	if len(tags) == 1 {
		return fmt.Sprintf(c.Tr.TagDeleteChecking, tags[0].Name)
	}
	return fmt.Sprintf(c.Tr.TagDeleteCheckingMany, len(tags))
}

func tagDeleteTitle(c *ControllerCommon, tags []*models.Tag) string {
	if len(tags) == 1 {
		return fmt.Sprintf(c.Tr.TagDeleteTitle, tags[0].Name)
	}
	return fmt.Sprintf(c.Tr.TagDeleteTitleMany, len(tags))
}

func tagDeleteRemoteTitle(c *ControllerCommon, tags []*models.Tag) string {
	if len(tags) == 1 {
		return fmt.Sprintf(c.Tr.TagDeleteRemoteTitle, tags[0].Name)
	}
	return fmt.Sprintf(c.Tr.TagDeleteRemoteTitleMany, len(tags))
}

func tagDeletedOnRemote(c *ControllerCommon, tags []*models.Tag, remote string) string {
	if len(tags) == 1 {
		return fmt.Sprintf(c.Tr.TagDeletedOnRemote, tags[0].Name, remote)
	}
	return fmt.Sprintf(c.Tr.TagDeletedOnRemoteMany, len(tags), remote)
}

// tagDeletePrompt has a paragraph for each that applies: the names of several
// tags, one per line, and the commits that would become unreachable.
func tagDeletePrompt(c *ControllerCommon, tags []*models.Tag, unreachable int) string {
	var paragraphs []string
	if len(tags) > 1 {
		names := lo.Map(tags, func(tag *models.Tag, _ int) string { return promptmark.Tag(tag.Name) })
		paragraphs = append(paragraphs, strings.Join(names, "\n"))
	}
	if unreachable > 0 {
		paragraphs = append(paragraphs, tagDeleteUnreachable(c, len(tags), unreachable))
	}
	return strings.Join(paragraphs, "\n\n")
}

// tagDeleteUnreachable says "it" for one tag and "them" for several, and
// "commit" for one commit and "commits" for more.
func tagDeleteUnreachable(c *ControllerCommon, tagCount, count int) string {
	switch {
	case tagCount == 1 && count == 1:
		return fmt.Sprintf(c.Tr.TagDeleteUnreachableItOne, count)
	case tagCount == 1:
		return fmt.Sprintf(c.Tr.TagDeleteUnreachableItMany, count)
	case count == 1:
		return fmt.Sprintf(c.Tr.TagDeleteUnreachableThemOne, count)
	default:
		return fmt.Sprintf(c.Tr.TagDeleteUnreachableThemMany, count)
	}
}
