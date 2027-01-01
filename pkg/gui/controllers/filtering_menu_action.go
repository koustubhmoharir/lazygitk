package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

type FilteringMenuAction struct {
	c *ControllerCommon
}

func (self *FilteringMenuAction) Call() error {
	fileName := ""
	isFolder := false
	author := ""
	switch self.c.Context().CurrentSide() {
	case self.c.Contexts().Files:
		node := self.c.Contexts().Files.GetSelected()
		if node != nil {
			fileName = node.GetPath()
			file := node.File
			isFolder = file == nil || file.DirectoryKind != models.NotADirectory || file.IsWorktree ||
				file.IsSubmodule(self.c.Model().Submodules)
		}
	case self.c.Contexts().CommitFiles:
		node := self.c.Contexts().CommitFiles.GetSelected()
		if node != nil {
			fileName = node.GetPath()
			isFolder = node.File == nil || presentation.IsSubmoduleInCommit(node.File, self.c.Model().Submodules)
		}
	case self.c.Contexts().LocalCommits:
		// Fork: a collapsed row of the simplified graph has no one author.
		commit := self.c.Contexts().LocalCommits.GetSelectedUnlessCollapsed()
		if commit != nil {
			author = fmt.Sprintf("%s <%s>", commit.AuthorName, commit.AuthorEmail)
		}
	}

	menuItems := []*types.MenuItem{}
	// Fork: a path or author is added to the others, and only a commit scope replaces them all.
	tooltip := ""
	if self.c.Modes().Filtering.HasCommitScope() {
		tooltip = self.c.Tr.WillCancelExistingFilterTooltip
	}

	if fileName != "" {
		// Fork: the path is marked and its quotes dropped (fork_prompt_marks.go).
		markPath := promptmark.Path
		if isFolder {
			markPath = promptmark.Folder
		}
		menuItems = append(menuItems, &types.MenuItem{
			Label:     fmt.Sprintf("%s %s", self.c.Tr.FilterBy, markPath(fileName)),
			CommandID: "filter.by-selected-path",
			Verb:      "filter",
			OnPress: func() error {
				return self.c.Helpers().Mode.SetFilteringPath(fileName)
			},
			Tooltip: tooltip,
		})
	}

	if author != "" {
		menuItems = append(menuItems, &types.MenuItem{
			Label:     fmt.Sprintf("%s %s", self.c.Tr.FilterByAuthor, author),
			CommandID: "filter.by-selected-author",
			Verb:      "filter",
			OnPress: func() error {
				return self.c.Helpers().Mode.SetFilteringAuthor(author)
			},
			Tooltip: tooltip,
		})
	}

	menuItems = append(menuItems, &types.MenuItem{
		Label:     self.c.Tr.FilterPathOption,
		CommandID: "filter.prompt-path",
		Verb:      "filter",
		OnPress: func() error {
			self.c.Prompt(types.PromptOpts{
				FindSuggestionsFunc: self.c.Helpers().Suggestions.GetFilePathSuggestionsFunc(),
				Title:               self.c.Tr.EnterFileName,
				AllowEmptyInput:     true,
				HandleConfirm: func(response string) error {
					return self.c.Helpers().Mode.SetFilteringPath(response)
				},
			})

			return nil
		},
		Tooltip: tooltip,
	})

	menuItems = append(menuItems, &types.MenuItem{
		Label:     self.c.Tr.FilterAuthorOption,
		CommandID: "filter.prompt-author",
		Verb:      "filter",
		OnPress: func() error {
			self.c.Prompt(types.PromptOpts{
				FindSuggestionsFunc: self.c.Helpers().Suggestions.GetAuthorsSuggestionsFunc(),
				Title:               self.c.Tr.EnterAuthor,
				AllowEmptyInput:     true,
				HandleConfirm: func(response string) error {
					return self.c.Helpers().Mode.SetFilteringAuthor(response)
				},
			})

			return nil
		},
		Tooltip: tooltip,
	})

	if self.c.Modes().Filtering.Active() {
		menuItems = append(menuItems, &types.MenuItem{
			Label:     self.c.Tr.ExitFilterMode,
			CommandID: "filter.exit-mode",
			Verb:      "clear-filter",
			OnPress:   self.c.Helpers().Mode.ClearFiltering,
		})
	}

	return self.c.Menu(types.CreateMenuOptions{Title: self.c.Tr.FilteringMenuTitle, Items: menuItems})
}
