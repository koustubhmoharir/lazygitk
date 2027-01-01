package controllers

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// Fork: v i in Files and in All files says why the selected path is ignored, as a menu titled with the path.
// Its item o opens the file of the rule at the rule's line, as e e does with a line. Git is asked on a worker,
// and the answer comes from git_commands/fork_ignore_explain.go. Files and All files share this.

// explainIgnoreBinding is the v i route, which Files and All files put in their v menus.
func explainIgnoreBinding(c *ControllerCommon, handler func() error, disabled func() *types.DisabledReason) *types.Binding {
	return &types.Binding{
		CommandID:         "file.explain-ignore",
		Verb:              "explain-ignore",
		Handler:           handler,
		GetDisabledReason: disabled,
		Description:       c.Tr.ExplainIgnore,
	}
}

// explainIgnore asks why the node's path is ignored, and shows the answer in the menu.
func explainIgnore(c *ControllerCommon, node *filetree.FileNode) error {
	path := node.GetPath()
	// A file in the index is tracked, so a rule that matches it has no effect; a folder is never in the index.
	tracked := node.File != nil && inIndex(node.File)
	worktree := c.Git().RepoPaths.WorktreePath()
	generation := c.State().GetRepoGeneration()
	workingTree := c.Git().WorkingTree

	c.OnWorker(func(gocui.Task) error {
		explanation, err := workingTree.ExplainIgnore(path, tracked)
		c.OnUIThread(func() error {
			if generation != c.State().GetRepoGeneration() {
				return nil
			}
			if err != nil {
				return err
			}
			return showIgnoreExplanation(c, path, explanation, worktree)
		})
		return nil
	})
	return nil
}

// showIgnoreExplanation is the menu of v i. Without a rule there is no item to open one.
func showIgnoreExplanation(c *ControllerCommon, path string, explanation git_commands.IgnoreExplanation, worktree string) error {
	tr := c.Tr
	if explanation.Kind == git_commands.IgnoreNone {
		return c.Menu(types.CreateMenuOptions{Title: path, Prompt: tr.NoRuleIgnores})
	}

	rule := explanation.Rule
	source := displayRuleSource(worktree, homeFolder(), rule.Source)
	placeholders := map[string]string{
		"rule":   rule.Pattern,
		"source": source,
		"line":   strconv.Itoa(rule.Line),
	}
	var text string
	switch explanation.Kind {
	case git_commands.IgnoreByFolder:
		placeholders["folder"] = promptmark.Folder(explanation.Folder)
		text = tr.IgnoreByFolderExplanation
	case git_commands.IgnoreTracked:
		text = tr.IgnoreTrackedExplanation
	case git_commands.IgnoreKept:
		text = tr.IgnoreKeptExplanation
	default:
		text = tr.IgnoreByRuleExplanation
	}

	ruleFile := rule.Source
	if !filepath.IsAbs(ruleFile) {
		ruleFile = filepath.Join(worktree, filepath.FromSlash(ruleFile))
	}
	return c.Menu(types.CreateMenuOptions{
		Title:  path,
		Prompt: utils.ResolvePlaceholderString(text, placeholders),
		Items: []*types.MenuItem{
			{
				LabelColumns: []string{tr.OpenIgnoreRule},
				CommandID:    "file.explain-ignore.open-rule",
				Verb:         "open-rule",
				OnPress: func() error {
					return c.Helpers().Files.EditFileAtLine(ruleFile, rule.Line)
				},
				Keys: menuKey('o'),
			},
		},
	})
}

// displayRuleSource names the file of a rule as the user sees it: relative to the worktree when it is
// inside it, with ~ when it is in the home folder, and otherwise as it is. A file relative to the
// worktree is already named that way.
func displayRuleSource(worktree string, home string, source string) string {
	if !filepath.IsAbs(source) {
		return source
	}
	if rel, ok := folderRelative(worktree, source); ok {
		return filepath.ToSlash(rel)
	}
	if rel, ok := folderRelative(home, source); ok {
		return "~/" + filepath.ToSlash(rel)
	}
	return source
}

// folderRelative returns the path relative to the folder, and whether the path is inside the folder.
func folderRelative(folder string, path string) (string, bool) {
	if folder == "" {
		return "", false
	}
	rel, err := filepath.Rel(folder, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return rel, true
}

// homeFolder is the user's home folder, or "" when there is none.
func homeFolder() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}
