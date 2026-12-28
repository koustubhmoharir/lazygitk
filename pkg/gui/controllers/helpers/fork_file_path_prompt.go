package helpers

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// Fork: a prompt for a file's path, which completes files and directories as the repository path
// prompt (fork_open_repo_path.go) completes directories.

// FilePathPrompt is one such prompt. Input is the text it starts with, and Root is what a relative
// path is relative to. DirectoriesOnly leaves files out of the completion. Confirm gets the typed
// text; Cancel, when set, runs on Escape.
type FilePathPrompt struct {
	Title   string
	Input   string
	Root    string
	Confirm func(input string) error
	Cancel  func() error

	DirectoriesOnly bool
}

func (self *ReposHelper) PromptForFilePath(prompt FilePathPrompt) {
	self.repoPathSeq++ // A Tab completion from an earlier opening is dropped (see repoPathTab)
	home := userHomeDir()
	// The prompt asks for suggestions with an empty string when it is made.
	typed := func(input string) string {
		if input == "" {
			return prompt.Input
		}
		return input
	}
	self.c.Prompt(types.PromptOpts{
		Title:          prompt.Title,
		InitialContent: prompt.Input,
		FindSuggestionsFunc: ColourPathSuggestions(func(input string) []*types.Suggestion {
			return filePathSuggestions(typed(input), prompt.Root, home, !prompt.DirectoriesOnly)
		}),
		HandleConfirm: prompt.Confirm,
		HandleClose:   prompt.Cancel,
		HandleTab: func() (bool, error) {
			return self.completePathInput(prompt.Input, func(input string) (string, bool) {
				if prompt.DirectoriesOnly {
					return completeRepoPathText(input, prompt.Root, home)
				}
				return completeFilePathText(input, prompt.Root, home)
			})
		},
	})
}

// ResolvePromptPath is the absolute path that the typed text of a path prompt names: a leading ~
// is the home directory, and a relative path is relative to root.
func ResolvePromptPath(input string, root string) string {
	return resolveRepoPath(input, root, userHomeDir())
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// filePathSuggestions lists the directories that complete the typed text, and the files too when
// files is set. A directory has a separator added.
func filePathSuggestions(input string, root string, home string, files bool) []*types.Suggestion {
	dirText, prefix := splitRepoPathInput(input)
	dir := resolveRepoPath(dirText, root, home)
	names := matchPathNames(dir, prefix, files)
	names = names[:min(len(names), repoPathSuggestionLimit)]
	return lo.Map(names, func(name string, _ int) *types.Suggestion {
		if isDirectory(filepath.Join(dir, name)) {
			return &types.Suggestion{Value: dirText + name + string(filepath.Separator), Label: name + "/"}
		}
		return &types.Suggestion{Value: dirText + name, Label: name}
	})
}

// completeFilePathText is completeRepoPathText over files and directories. A single match that is
// a file gets no separator.
func completeFilePathText(input string, root string, home string) (string, bool) {
	dirText, prefix := splitRepoPathInput(input)
	dir := resolveRepoPath(dirText, root, home)
	names := matchPathNames(dir, prefix, true)
	completed, ok := completeRepoPathMatches(dirText, prefix, names)
	if ok && len(names) == 1 && !isDirectory(filepath.Join(dir, names[0])) {
		completed = strings.TrimSuffix(completed, string(filepath.Separator))
		ok = completed != input
	}
	return completed, ok
}
