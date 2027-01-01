package controllers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// A filter applies to the displayed tree only. Never pass the expression
// to Git, which has different matching rules.
type globList interface {
	types.IListContext
	filetree.GlobFilter
	SetTree()
	GetSelectedPath() string
	GetIndexForPath(string) (int, bool)
	SetSelection(int)
}

func globBinding(c *ControllerCommon, list globList) *types.Binding {
	return &types.Binding{
		CommandID: "file.filter-glob", Verb: "filter-glob", Description: "Filter files by glob", OpensMenu: true,
		Handler: func() error {
			c.Contexts().Files.GuardLeaving(func() { promptGlob(c, list) })
			return nil
		},
	}
}

func applyGlob(c *ControllerCommon, list globList, g *filetree.Glob, path string) {
	list.SetGlob(g)
	list.SetTree()
	if ctx, ok := list.(*context.CommitFilesContext); ok && ctx.Comparison != nil && ctx.Comparison.Merge != nil {
		selectMergeFile(ctx, path, c.UserConfig().Gui.ShowRootItemInFileTree)
		c.PostRefreshUpdate(list)
		return
	}
	idx, found := list.GetIndexForPath(filetree.InternalTreePathForFilePath(path, c.UserConfig().Gui.ShowRootItemInFileTree))
	if path == "" || !found || idx < 0 {
		idx = 0
	}
	list.SetSelection(idx)
	c.PostRefreshUpdate(list)
}

func promptGlob(c *ControllerCommon, list globList) {
	original, path := list.Glob(), list.GetSelectedPath()
	origin := list.GetView().OriginY()
	preview := func(input string) bool {
		g, err := filetree.CompileGlob(input)
		if err != nil {
			c.Views().Prompt.Subtitle = err.Error()
			return false
		}
		if input != list.Glob().String() {
			applyGlob(c, list, g, path)
		}
		c.Views().Prompt.Subtitle = fmt.Sprintf("%d/%d files · Space separates patterns · ! excludes · ** recursive", list.MatchCount(), list.FileCount())
		return true
	}
	c.Prompt(types.PromptOpts{
		Title: "Filter files by glob", InitialContent: original.String(), AllowEmptyInput: true, PreserveWhitespace: true,
		Preview: preview,
		HandleConfirm: func(string) error {
			// Track confirmed changes only. Live preview and Cancel preserve Escape order.
			if ctx, ok := list.(*context.CommitFilesContext); ok && ctx.Comparison != nil && ctx.Comparison.Merge != nil && original.String() != list.Glob().String() {
				ctx.Comparison.GlobNewer = list.Glob() != nil
			}
			return nil
		},
		HandleClose: func() error {
			applyGlob(c, list, original, path)
			list.GetView().SetOriginY(origin)
			return nil
		},
	})
	preview(original.String())
}

// A filtered folder is a set of files. Capture the visible leaves before
// asking for confirmation and never remove the directory from the index.
func (self *FilesController) ignoreFilteredFolder(list fileList, node *filetree.FileNode, title string, rule ignoreRule, action string, addRule func(string) error) error {
	var files []*models.File
	if err := node.ForEachFile(func(file *models.File) error {
		if file.Path == ".gitignore" {
			return errors.New(rule.refusal)
		}
		files = append(files, file)
		return nil
	}); err != nil {
		return err
	}
	apply := func() error {
		self.c.LogAction(action)
		defer self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES}})
		tree := self.c.Git().WorkingTree
		for _, file := range files {
			if file.HasStagedChanges {
				if err := tree.UnStageFile(file.Names(), file.Tracked); err != nil {
					return err
				}
			}
			if file.Tracked && !file.Added {
				if err := tree.RemoveTrackedFiles(file.Path); err != nil {
					return err
				}
			}
			if err := addRule(file.Path); err != nil {
				return err
			}
		}
		return nil
	}
	if !node.GetIsTracked() {
		return apply()
	}
	prompt, err := self.trackedIgnorePrompt(list, node, rule)
	if err != nil {
		return err
	}
	self.c.Confirm(types.ConfirmOpts{Title: title, Prompt: prompt, HandleConfirm: apply})
	return nil
}
