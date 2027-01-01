package helpers

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// Fork: the `s n` prompt opens a repository by typed path (roadmap item 14).
// Switching goes through DispatchSwitchTo, as the recent-repositories menu
// does. The prompt's suggestions and Tab completion are computed here, and the
// prompt is reopened with the typed text when a switch is refused.

// repoPathSuggestionLimit caps the directory suggestions under the prompt.
const repoPathSuggestionLimit = 15

// repoPathSeparators end a directory segment in typed input. On Linux the
// second one is already the separator, so LastIndexAny finds either.
var repoPathSeparators = string(filepath.Separator) + "/"

// OpenRepoPathPrompt opens the "Repository path" prompt, prefilled with the
// current repository’s parent, or the launch directory before the first open.
func (self *ReposHelper) OpenRepoPathPrompt() error {
	if self.c.Git() == nil {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		self.openRepoPathPrompt(cwd, strings.TrimSuffix(cwd, string(filepath.Separator))+string(filepath.Separator))
		return nil
	}
	repoRoot := self.c.Git().RepoPaths.WorktreePath()
	self.openRepoPathPrompt(repoRoot, repoPathDefaultInput(repoRoot))
	return nil
}

func (self *ReposHelper) openRepoPathPrompt(repoRoot string, initialContent string) {
	self.openFolderPrompt(self.c.Tr.RepoPathPrompt, repoRoot, initialContent,
		func(input string) error { return self.confirmRepoPath(repoRoot, input) })
}

// openFolderPrompt opens a prompt for a folder. Its suggestions and Tab completion are those of the
// repository path prompt, and relative input is resolved against repoRoot. Fork: the clone and create
// prompts use it too (fork_clone.go, fork_create_repo.go).
func (self *ReposHelper) openFolderPrompt(title string, repoRoot string, initialContent string, handleConfirm func(string) error) {
	self.repoPathSeq++ // Fork: a Tab completion from an earlier opening is dropped (see repoPathTab)
	self.c.Prompt(types.PromptOpts{
		Title:               title,
		InitialContent:      initialContent,
		FindSuggestionsFunc: repoPathSuggestionsFunc(repoRoot, initialContent),
		HandleConfirm:       handleConfirm,
		HandleTab:           func() (bool, error) { return self.completeRepoPathInput(repoRoot, initialContent) },
	})
}

// reopenRepoPathPrompt shows errMsg (when set) and reopens the prompt with the
// text the user typed, so they can correct it.
func (self *ReposHelper) reopenRepoPathPrompt(repoRoot string, input string, errMsg string) error {
	return self.reopenFolderPrompt(self.c.Tr.RepoPathPrompt, repoRoot, input, errMsg,
		func(input string) error { return self.confirmRepoPath(repoRoot, input) })
}

// reopenFolderPrompt is reopenRepoPathPrompt for a folder prompt with the given title and confirm.
func (self *ReposHelper) reopenFolderPrompt(title string, repoRoot string, input string, errMsg string, handleConfirm func(string) error) error {
	if errMsg != "" {
		self.c.ErrorToast(errMsg)
	}
	self.openFolderPrompt(title, repoRoot, input, handleConfirm)
	return nil
}

func (self *ReposHelper) confirmRepoPath(repoRoot string, input string) error {
	path := resolveRepoPath(input, repoRoot, userHomeDir())
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return self.reopenRepoPathPrompt(repoRoot, input,
			utils.ResolvePlaceholderString(self.c.Tr.ErrRepoPathNotDirectory, map[string]string{"path": path}))
	}

	// A refused switch leaves the prompt open with its text. The busy check
	// comes first: the refusal is then shown here, and the prompt keeps its text.
	if self.switchRefusedBecauseBusy() {
		return self.reopenRepoPathPrompt(repoRoot, input, "")
	}

	if err := self.DispatchSwitchTo(path, self.c.Tr.ErrRepositoryMovedOrDeleted, context.NO_CONTEXT); err != nil {
		// Fork: only a directory git cannot open keeps the prompt open with its
		// text. Other failures, such as a repo config that does not load, are
		// shown as errors (notAGitRepoError, fork_repo_switch.go).
		var notRepo notAGitRepoError
		if errors.As(err, &notRepo) {
			self.c.Log.WithError(err).Warn("repository path is not a Git repository")
			return self.reopenRepoPathPrompt(repoRoot, input,
				utils.ResolvePlaceholderString(self.c.Tr.ErrRepoPathNotGitRepo, map[string]string{"path": path}))
		}
		return err
	}
	return nil
}

// repoPathTab is one Tab press in the repository path prompt. Its completion
// is computed on a worker and applied on the UI thread only while the press is
// still the latest, the prompt is still open and its input is unchanged.
type repoPathTab struct {
	seq   uint64 // the value of ReposHelper.repoPathSeq when Tab was pressed
	input string // the prompt's input when Tab was pressed
}

// repoPathTabIsCurrent reports whether a completion for tab may still be
// applied: no later Tab or opening of the prompt has happened, the prompt is
// still open, and the input is what it was when Tab was pressed.
func repoPathTabIsCurrent(tab repoPathTab, latestSeq uint64, promptOpen bool, currentInput string) bool {
	return tab.seq == latestSeq && promptOpen && tab.input == currentInput
}

// completeRepoPathInput is the prompt's Tab hook. The directory reads run on a
// worker, so Tab does not hold the UI thread on a slow or large directory. Tab
// is always handled here: when the completion arrives and finds nothing to
// complete, focus moves to the suggestions, as a Tab that cannot complete
// always did.
func (self *ReposHelper) completeRepoPathInput(repoRoot, initialContent string) (bool, error) {
	home := userHomeDir()
	return self.completePathInput(initialContent, func(input string) (string, bool) {
		return completeRepoPathText(input, repoRoot, home)
	})
}

// completePathInput is the Tab hook of a path prompt; complete is run on a worker.
func (self *ReposHelper) completePathInput(initialContent string, complete func(input string) (string, bool)) (bool, error) {
	self.repoPathSeq++
	tab := repoPathTab{seq: self.repoPathSeq, input: self.c.GetPromptInput()}
	input := tab.input
	if input == "" {
		input = initialContent
	}
	self.c.OnWorker(func(_ gocui.Task) error {
		completed, ok := complete(input)
		self.c.OnUIThread(func() error {
			self.applyRepoPathCompletion(tab, completed, ok)
			return nil
		})
		return nil
	})
	return true, nil
}

// applyRepoPathCompletion runs on the UI thread. It drops the completion unless
// repoPathTabIsCurrent holds for it.
func (self *ReposHelper) applyRepoPathCompletion(tab repoPathTab, completed string, ok bool) {
	// The prompt's Tab hook is set only while this prompt is open.
	promptOpen := self.c.Contexts().Prompt.State.HandleTab != nil
	if !repoPathTabIsCurrent(tab, self.repoPathSeq, promptOpen, self.c.GetPromptInput()) {
		return
	}

	if !ok {
		// Same as the prompt's own Tab fallback: focus the suggestions, if any.
		// The repo path prompt has no delete action, so the subtitle is empty.
		if len(self.c.Contexts().Suggestions.State.Suggestions) > 0 {
			self.c.Views().Suggestions.Subtitle = ""
			self.c.Context().Replace(self.c.Contexts().Suggestions)
		}
		return
	}

	textArea := self.c.Views().Prompt.TextArea
	textArea.Clear()
	textArea.TypeString(completed)
	self.c.Views().Prompt.RenderTextArea()
	self.c.Contexts().Suggestions.RefreshSuggestions()
}

// repoPathDefaultInput is the initial prompt text: the repository's parent
// directory with a trailing separator.
func repoPathDefaultInput(repoRoot string) string {
	parent := filepath.Dir(repoRoot)
	if strings.HasSuffix(parent, string(filepath.Separator)) {
		return parent
	}
	return parent + string(filepath.Separator)
}

// normalizeRepoPathInput treats empty input as the initial content. The
// suggestions for "" then match the prefilled prompt, so the list is correct
// before the user types, without changing shared prompt code.
func normalizeRepoPathInput(input string, repoRoot string) string {
	if input == "" {
		return repoPathDefaultInput(repoRoot)
	}
	return input
}

// splitRepoPathInput splits typed input at its last separator. dirText keeps
// the separator and prefix is the partly typed name.
func splitRepoPathInput(input string) (dirText string, prefix string) {
	i := strings.LastIndexAny(input, repoPathSeparators)
	return input[:i+1], input[i+1:]
}

// resolveRepoPath expands a leading ~ and resolves a relative path against the
// current repository's root.
func resolveRepoPath(input string, repoRoot string, home string) string {
	path := input
	if home != "" && (path == "~" || strings.HasPrefix(path, "~/") || strings.HasPrefix(path, "~"+string(filepath.Separator))) {
		path = filepath.Join(home, path[1:])
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(repoRoot, path)
	}
	return filepath.Clean(path)
}

func userHomeDir() string {
	home, _ := os.UserHomeDir()
	return home
}

// pathListing holds the names in a directory that a typed segment may match. The
// suggestions and Tab both start from it.
type pathListing struct {
	dir     string
	segment string
	// files is whether entries other than directories count
	files bool
	// names are sorted; entries[i] is the entry of names[i]
	names   []string
	entries []fs.DirEntry
}

// readPathListing reads dir. Hidden names are listed only when the segment starts
// with a dot. An unreadable dir gives no names.
func readPathListing(dir string, segment string, files bool) pathListing {
	listing := pathListing{dir: dir, segment: segment, files: files}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return listing
	}
	showHidden := strings.HasPrefix(segment, ".")
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") && !showHidden {
			continue
		}
		listing.names = append(listing.names, entry.Name())
		listing.entries = append(listing.entries, entry)
	}
	return listing
}

// take returns the first limit names at indexes, leaving out what is not a
// directory unless files count. Only matched names are passed in, so that other
// symlinks are not followed.
func (self pathListing) take(indexes []int, limit int) []string {
	var names []string
	for _, i := range indexes {
		if len(names) == limit {
			break
		}
		if self.files || isRepoPathDir(self.dir, self.entries[i]) {
			names = append(names, self.names[i])
		}
	}
	return names
}

// tabNames are the names that Tab completes: those of the first of these steps
// that has any. It takes all of them, not just the ones suggested, because the
// common prefix must cover them all.
func (self pathListing) tabNames() []string {
	// Names that start with the segment as typed come first, so that names which
	// differ in case don't stop the completion
	asTyped := lo.Filter(lo.Range(len(self.names)), func(i int, _ int) bool {
		return repoPathNameHasPrefix(self.names[i], self.segment)
	})
	if names := self.take(asTyped, len(asTyped)); len(names) > 0 {
		return names
	}

	matches := utils.MatchPathSegment(self.segment, self.names)
	if names := self.take(matches.Prefix, len(matches.Prefix)); len(names) > 0 {
		return names
	}

	// Other matches replace what was typed, so only an unambiguous one is taken
	if names := self.take(slices.Concat(matches.Substring, matches.Fuzzy), 2); len(names) == 1 {
		return names
	}
	return nil
}

// matchRepoPathDirs returns the names of the subdirectories of dir to suggest
// for segment, best first.
func matchRepoPathDirs(dir string, segment string) []string {
	return matchPathNames(dir, segment, false)
}

// matchPathNames is matchRepoPathDirs, with the names of the other entries too when files is set.
func matchPathNames(dir string, segment string, files bool) []string {
	listing := readPathListing(dir, segment, files)
	return listing.take(utils.MatchPathSegment(segment, listing.names).All(), repoPathSuggestionLimit)
}

func repoPathNameHasPrefix(name string, prefix string) bool {
	if runtime.GOOS == "windows" {
		return strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix))
	}
	return strings.HasPrefix(name, prefix)
}

// isRepoPathDir reports whether entry is a directory, following a symlink.
func isRepoPathDir(dir string, entry fs.DirEntry) bool {
	if entry.IsDir() {
		return true
	}
	if entry.Type()&fs.ModeSymlink == 0 {
		return false
	}
	info, err := os.Stat(filepath.Join(dir, entry.Name()))
	return err == nil && info.IsDir()
}

// repoPathSuggestionsFunc returns the suggestion function for the prompt. It
// reads the directory again for each input.
func repoPathSuggestionsFunc(repoRoot, initialContent string) func(string) []*types.Suggestion {
	home := userHomeDir()
	return ColourPathSuggestions(func(input string) []*types.Suggestion {
		// The prompt asks for suggestions with an empty string on creation,
		// including when it reopens after a rejected path.
		if input == "" {
			input = initialContent
		}
		return repoPathSuggestions(input, repoRoot, home)
	})
}

// ColourPathSuggestions gives the labels of find's suggestions the colours of paths. The label of a
// folder ends in a separator. It is for the UI thread: the styles are copied here, because find
// runs on a worker.
func ColourPathSuggestions(find func(input string) []*types.Suggestion) func(input string) []*types.Suggestion {
	paths, textStyle := theme.Paths, theme.DefaultTextColor
	styleLabel := func(label string) string { return paths.File(label, textStyle) }
	return func(input string) []*types.Suggestion {
		suggestions := find(input)
		for _, suggestion := range suggestions {
			suggestion.StyleLabel = styleLabel
		}
		return suggestions
	}
}

// completeRepoPathText returns the input after one Tab press, and whether Tab
// can make progress.
func completeRepoPathText(input string, repoRoot string, home string) (string, bool) {
	dirText, prefix := splitRepoPathInput(input)
	listing := readPathListing(resolveRepoPath(dirText, repoRoot, home), prefix, false)
	return completeRepoPathMatches(dirText, prefix, listing.tabNames())
}

// repoPathSuggestions lists up to repoPathSuggestionLimit subdirectories of the
// typed directory whose names match the typed segment. Each value is the
// full input with that name completed and a separator added.
func repoPathSuggestions(input string, repoRoot string, home string) []*types.Suggestion {
	dirText, prefix := splitRepoPathInput(normalizeRepoPathInput(input, repoRoot))
	names := matchRepoPathDirs(resolveRepoPath(dirText, repoRoot, home), prefix)
	return lo.Map(names, func(name string, _ int) *types.Suggestion {
		return &types.Suggestion{
			Value: dirText + name + string(filepath.Separator),
			Label: name + "/",
		}
	})
}

// completeRepoPathMatches returns the input after one shell-style Tab press
// for the given matches. It inserts the longest common prefix of the names when
// that extends the typed prefix, and adds a separator when there is exactly one
// match. ok is false when Tab can't make progress.
func completeRepoPathMatches(dirText string, prefix string, names []string) (completed string, ok bool) {
	if len(names) == 0 {
		return "", false
	}
	common := longestCommonRunePrefix(names)
	if utf8.RuneCountInString(common) > utf8.RuneCountInString(prefix) {
		completed = dirText + common
	} else if len(names) == 1 {
		completed = dirText + names[0]
	} else {
		return "", false
	}
	if len(names) == 1 {
		completed += string(filepath.Separator)
	}
	return completed, completed != dirText+prefix
}

// longestCommonRunePrefix compares whole runes, so the result is valid UTF-8.
func longestCommonRunePrefix(names []string) string {
	common := []rune(names[0])
	for _, name := range names[1:] {
		runes := []rune(name)
		n := 0
		for n < len(common) && n < len(runes) && common[n] == runes[n] {
			n++
		}
		common = common[:n]
	}
	return string(common)
}
