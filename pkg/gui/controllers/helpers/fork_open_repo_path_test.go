package helpers

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func makeRepoPathTree(t *testing.T, dirs ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// suggestionLabels are the labels as they are drawn.
func suggestionLabels(suggestions []*types.Suggestion) []string {
	return lo.Map(suggestions, func(s *types.Suggestion, _ int) string {
		if s.StyleLabel != nil {
			return s.StyleLabel(s.Label)
		}
		return s.Label
	})
}

func TestSplitRepoPathInput(t *testing.T) {
	dir, prefix := splitRepoPathInput("/src/lazy")
	assert.Equal(t, "/src/", dir)
	assert.Equal(t, "lazy", prefix)

	dir, prefix = splitRepoPathInput("lazy")
	assert.Equal(t, "", dir)
	assert.Equal(t, "lazy", prefix)

	dir, prefix = splitRepoPathInput("/src/")
	assert.Equal(t, "/src/", dir)
	assert.Equal(t, "", prefix)
}

func TestResolveRepoPath(t *testing.T) {
	sep := string(filepath.Separator)
	root := filepath.Join(sep, "work", "lazygitk")
	home := filepath.Join(sep, "home", "me")

	assert.Equal(t, filepath.Join(sep, "abs", "dir"), resolveRepoPath("/abs/dir", root, home))
	assert.Equal(t, filepath.Join(home, "src"), resolveRepoPath("~/src", root, home))
	assert.Equal(t, home, resolveRepoPath("~", root, home))
	// A ~ that is not a whole leading segment is an ordinary name.
	assert.Equal(t, filepath.Join(root, "~src"), resolveRepoPath("~src", root, home))
	assert.Equal(t, filepath.Join(filepath.Dir(root), "other"), resolveRepoPath("../other", root, home))
	assert.Equal(t, filepath.Join(root, "sub"), resolveRepoPath("sub", root, home))
}

func TestRepoPathDefaultInputAndNormalize(t *testing.T) {
	sep := string(filepath.Separator)
	assert.Equal(t, filepath.Join(sep, "work")+sep, repoPathDefaultInput(filepath.Join(sep, "work", "lazygitk")))
	assert.Equal(t, sep, repoPathDefaultInput(sep))
	assert.Equal(t, filepath.Join(sep, "work")+sep, normalizeRepoPathInput("", filepath.Join(sep, "work", "lazygitk")))
	assert.Equal(t, "x", normalizeRepoPathInput("x", "/work/lazygitk"))
}

func TestMatchRepoPathDirsPrefixHiddenAndSorting(t *testing.T) {
	root := makeRepoPathTree(t, "beta", "alpha", "alphabet", "gamma", ".hidden", ".alpha-dot")
	if err := os.WriteFile(filepath.Join(root, "alpha-file"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, []string{"alpha", "alphabet"}, matchRepoPathDirs(root, "alp"))
	// Files never match.
	assert.Equal(t, []string{"alpha", "alphabet"}, matchRepoPathDirs(root, "alpha"))
	// Hidden directories are hidden unless the prefix starts with a dot.
	assert.Equal(t, []string{"alpha", "alphabet", "beta", "gamma"}, matchRepoPathDirs(root, ""))
	assert.Equal(t, []string{".alpha-dot", ".hidden"}, matchRepoPathDirs(root, "."))
	assert.Equal(t, []string{".alpha-dot"}, matchRepoPathDirs(root, ".a"))
	assert.Empty(t, matchRepoPathDirs(filepath.Join(root, "missing"), ""))
}

func TestMatchRepoPathDirsFollowsSymlinkToDirectory(t *testing.T) {
	root := makeRepoPathTree(t, "real")
	if err := os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, []string{"link", "real"}, matchRepoPathDirs(root, ""))
}

func TestRepoPathSuggestionsValuesLabelsAndCap(t *testing.T) {
	dirs := make([]string, 0, 23)
	dirs = append(dirs, "a", "b", "c")
	for i := range 20 {
		dirs = append(dirs, "proj"+string(rune('a'+i)))
	}
	root := makeRepoPathTree(t, dirs...)
	sep := string(filepath.Separator)
	repoRoot := filepath.Join(root, "current")
	if err := os.MkdirAll(repoRoot, 0o755); err != nil {
		t.Fatal(err)
	}

	// Typed absolute path with a prefix: values carry the full input and a separator.
	suggestions := repoPathSuggestions(root+sep+"pro", repoRoot, "")
	assert.Len(t, suggestions, repoPathSuggestionLimit)
	assert.Equal(t, root+sep+"proja"+sep, suggestions[0].Value)
	assert.Equal(t, "proja/", suggestions[0].Label)

	// Names are sorted and the list is capped.
	all := repoPathSuggestions(root+sep, repoRoot, "")
	assert.Len(t, all, repoPathSuggestionLimit)
	assert.Equal(t, "a/", all[0].Label)
	assert.Equal(t, "b/", all[1].Label)
	assert.Equal(t, "c/", all[2].Label)
}

func TestRepoPathSuggestionsEmptyInputMatchesPrefilledParent(t *testing.T) {
	parent := makeRepoPathTree(t, "repo", "other")
	repoRoot := filepath.Join(parent, "repo")
	sep := string(filepath.Separator)

	fromEmpty := repoPathSuggestions("", repoRoot, "")
	fromPrefill := repoPathSuggestions(repoPathDefaultInput(repoRoot), repoRoot, "")
	assert.Equal(t, fromPrefill, fromEmpty)
	assert.Equal(t, []string{"other/", "repo/"}, suggestionLabels(fromEmpty))
	assert.Equal(t, parent+sep+"other"+sep, fromEmpty[0].Value)
}

func TestRepoPathSuggestionsRelativeAndTilde(t *testing.T) {
	parent := makeRepoPathTree(t, "repo", "sibling", "home/projects")
	repoRoot := filepath.Join(parent, "repo")
	home := filepath.Join(parent, "home")
	sep := string(filepath.Separator)

	relative := repoPathSuggestions("../sib", repoRoot, home)
	assert.Len(t, relative, 1)
	assert.Equal(t, "../sibling"+sep, relative[0].Value)

	tilde := repoPathSuggestions("~"+sep, repoRoot, home)
	assert.Equal(t, []string{"projects/"}, suggestionLabels(tilde))
	assert.Equal(t, "~"+sep+"projects"+sep, tilde[0].Value)
}

func TestRepoPathSuggestionsNonexistentDirectoryGivesNone(t *testing.T) {
	repoRoot := makeRepoPathTree(t, "repo")
	assert.Empty(t, repoPathSuggestions(filepath.Join(repoRoot, "nope")+string(filepath.Separator), repoRoot, ""))
}

func TestCompleteRepoPathMatches(t *testing.T) {
	sep := string(filepath.Separator)

	// Longest common prefix of several matches, no separator.
	completed, ok := completeRepoPathMatches("/src/", "pro", []string{"project-a", "project-b"})
	assert.True(t, ok)
	assert.Equal(t, "/src/project-", completed)

	// Exactly one match: the name plus a separator.
	completed, ok = completeRepoPathMatches("/src/", "sib", []string{"sibling"})
	assert.True(t, ok)
	assert.Equal(t, "/src/sibling"+sep, completed)

	// A fully typed unique name still gains the separator.
	completed, ok = completeRepoPathMatches("/src/", "sibling", []string{"sibling"})
	assert.True(t, ok)
	assert.Equal(t, "/src/sibling"+sep, completed)

	// Several matches with nothing more in common: no progress, Tab moves on.
	completed, ok = completeRepoPathMatches("/src/", "pro", []string{"project-a", "proxy"})
	assert.False(t, ok)
	assert.Empty(t, completed)

	// A single match that is already complete still gains a separator.
	_, ok = completeRepoPathMatches("/src/", "pro", []string{"pro"})
	assert.True(t, ok)

	// No matches: no progress.
	_, ok = completeRepoPathMatches("/src/", "zzz", nil)
	assert.False(t, ok)
}

func TestCompleteRepoPathMatchesKeepsRunesWhole(t *testing.T) {
	// "é" and "è" share their first UTF-8 byte; the completion must not cut it.
	completed, ok := completeRepoPathMatches("", "", []string{"école", "èté"})
	assert.False(t, ok)
	assert.Empty(t, completed)

	completed, ok = completeRepoPathMatches("", "", []string{"éa", "éb"})
	assert.True(t, ok)
	assert.Equal(t, "é", completed)
}

func TestRepoPathTabIsCurrent(t *testing.T) {
	tab := repoPathTab{seq: 3, input: "/src/pro"}
	assert.True(t, repoPathTabIsCurrent(tab, 3, true, "/src/pro"))

	// The input changed since Tab was pressed.
	assert.False(t, repoPathTabIsCurrent(tab, 3, true, "/src/prog"))
	// A later Tab press, or a reopening of the prompt, supersedes this one.
	assert.False(t, repoPathTabIsCurrent(tab, 4, true, "/src/pro"))
	// The prompt was closed.
	assert.False(t, repoPathTabIsCurrent(tab, 3, false, "/src/pro"))
}

// repoPathTabUI stands in for the GUI. Workers and UI-thread work are queued
// and run only when the test runs them, so the test can change the prompt
// while a completion is in flight.
type repoPathTabUI struct {
	types.IGuiCommon
	input   string
	workers []func(gocui.Task) error
	uiQueue []func() error
	views   types.Views
}

func (u *repoPathTabUI) GetPromptInput() string            { return u.input }
func (u *repoPathTabUI) OnWorker(f func(gocui.Task) error) { u.workers = append(u.workers, f) }
func (u *repoPathTabUI) OnUIThread(f func() error)         { u.uiQueue = append(u.uiQueue, f) }
func (u *repoPathTabUI) Views() types.Views                { return u.views }

// repoPathTabContexts supplies the contexts that an open repo path prompt uses.
type repoPathTabContexts struct{ tree *context.ContextTree }

func (c repoPathTabContexts) Contexts() *context.ContextTree { return c.tree }

func TestRepoPathTabCompletionRunsOnWorkerAndIsDroppedWhenInputChanges(t *testing.T) {
	root := makeRepoPathTree(t, "project-a", "project-b")
	sep := string(filepath.Separator)
	ui := &repoPathTabUI{
		input: root + sep + "proj",
		views: types.Views{Prompt: gocui.NewView("prompt", 0, 0, 40, 2, gocui.OutputNormal)},
	}
	tree := &context.ContextTree{Prompt: &context.PromptContext{State: context.ConfirmationContextState{
		HandleTab: func() (bool, error) { return true, nil },
	}}}
	h := &ReposHelper{c: &HelperCommon{IGuiCommon: ui, IGetContexts: repoPathTabContexts{tree}}}

	handled, err := h.completeRepoPathInput(root, repoPathDefaultInput(root))
	assert.NoError(t, err)
	assert.True(t, handled)
	// Tab only queues the directory work; nothing has been applied yet.
	assert.Len(t, ui.workers, 1)
	assert.Empty(t, ui.uiQueue)

	// The worker reads the directory and hands the result back to the UI thread.
	assert.NoError(t, ui.workers[0](nil))
	assert.Len(t, ui.uiQueue, 1)

	// The user types before the result arrives, so the result is dropped and
	// the prompt keeps what was typed.
	ui.input = root + sep + "project-"
	assert.NoError(t, ui.uiQueue[0]())
	assert.Empty(t, ui.views.Prompt.TextArea.GetContent())
}

func TestRepoPathStartupSuggestions(t *testing.T) {
	root := makeRepoPathTree(t, "launch/project", "other")
	cwd := filepath.Join(root, "launch")
	suggestions := repoPathSuggestionsFunc(cwd, cwd+string(filepath.Separator))
	assert.Equal(t, []string{folderLabel("project/")}, suggestionLabels(suggestions("")))
	assert.Equal(t, []string{folderLabel("other/")}, suggestionLabels(suggestions("../ot")))
}

func TestFilePathCompletion(t *testing.T) {
	root := t.TempDir()
	assert.NoError(t, os.MkdirAll(filepath.Join(root, "notes-dir"), 0o755))
	assert.NoError(t, os.WriteFile(filepath.Join(root, "notes.txt"), nil, 0o644))
	assert.NoError(t, os.WriteFile(filepath.Join(root, "other.txt"), nil, 0o644))
	sep := string(filepath.Separator)

	completed, ok := completeFilePathText("no", root, "")
	assert.True(t, ok)
	assert.Equal(t, "notes", completed)
	completed, ok = completeFilePathText("oth", root, "")
	assert.True(t, ok)
	assert.Equal(t, "other.txt", completed, "a file gets no separator")
	_, ok = completeFilePathText("other.txt", root, "")
	assert.False(t, ok)
	completed, ok = completeFilePathText("notes-", root, "")
	assert.True(t, ok)
	assert.Equal(t, "notes-dir"+sep, completed)

	values := lo.Map(filePathSuggestions("", root, "", true), func(s *types.Suggestion, _ int) string { return s.Value })
	assert.Equal(t, []string{"notes-dir" + sep, "notes.txt", "other.txt"}, values)
}

func TestPathSuggestionsAreRankedBeforeTheCap(t *testing.T) {
	// The fuzzy and substring matches sort before the prefix matches by name
	dirs := []string{"a-p-r-o", "b-pro", ".pro-hidden"}
	for i := range repoPathSuggestionLimit - 1 {
		dirs = append(dirs, "pro"+string(rune('a'+i)))
	}
	root := makeRepoPathTree(t, dirs...)

	names := matchRepoPathDirs(root, "pro")
	assert.Len(t, names, repoPathSuggestionLimit)
	assert.Equal(t, "proa", names[0])
	assert.Equal(t, "b-pro", names[repoPathSuggestionLimit-1])
	assert.Equal(t, []string{".pro-hidden"}, matchRepoPathDirs(root, ".pro"))
}

func TestPathSuggestionsMixedCaseAndFuzzy(t *testing.T) {
	root := makeRepoPathTree(t, "Alpha", "beta-alpha", "a-l-p", "gamma")
	assert.Equal(t, []string{"Alpha", "beta-alpha", "a-l-p"}, matchRepoPathDirs(root, "alp"))
	assert.Equal(t, []string{"Alpha"}, matchRepoPathDirs(root, "Alp"))

	values := lo.Map(filePathSuggestions("gma", root, "", true), func(s *types.Suggestion, _ int) string { return s.Value })
	assert.Equal(t, []string{"gamma" + string(filepath.Separator)}, values)
}

// Names that differ only in case cannot all be created on every file system, so
// the steps of Tab are tested without one
func TestPathTabSteps(t *testing.T) {
	sep := string(filepath.Separator)
	type scenario struct {
		name     string
		segment  string
		names    []string
		expected string // empty when Tab leaves the text alone
	}

	scenarios := []scenario{
		{name: "prefix with only another case", segment: "foo", names: []string{"Foo-b"}, expected: "Foo-b" + sep},
		{name: "common prefix in another case", segment: "foo", names: []string{"Foo-a", "Foo-b"}, expected: "Foo-"},
		{name: "cases that disagree don't shorten the text", segment: "fo", names: []string{"Foo-a", "fOo-b", "x-fo"}},
		{name: "prefix wins over other matches", segment: "pro", names: []string{"a-pro", "project"}, expected: "project" + sep},
		{name: "ambiguous prefix doesn't fall through", segment: "pro", names: []string{"pro-a", "proxy", "x-pro"}},
		{name: "one substring match", segment: "ject", names: []string{"other", "project"}, expected: "project" + sep},
		{name: "one fuzzy match", segment: "pjt", names: []string{"other", "project"}, expected: "project" + sep},
		{name: "several fuzzy matches", segment: "pjt", names: []string{"project-a", "project-b"}},
		{name: "a substring and a fuzzy match", segment: "ab", names: []string{"a-b", "x-ab"}},
		{name: "uppercase doesn't match lowercase", segment: "Pro", names: []string{"a-pro", "p-r-o"}},
	}
	// On Windows the typed prefix ignores case anyway
	if runtime.GOOS != "windows" {
		scenarios = append(scenarios,
			scenario{name: "prefix as typed wins over another case", segment: "foo", names: []string{"Foo-b", "foo-a"}, expected: "foo-a" + sep},
			scenario{name: "uppercase prefix doesn't match lowercase", segment: "Pro", names: []string{"project"}},
		)
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			listing := pathListing{segment: s.segment, files: true, names: s.names}
			completed, ok := completeRepoPathMatches("", s.segment, listing.tabNames())
			assert.Equal(t, s.expected != "", ok)
			assert.Equal(t, s.expected, completed)
		})
	}
}

func TestPathTabCompletionOnDisk(t *testing.T) {
	root := makeRepoPathTree(t, "project")
	assert.NoError(t, os.WriteFile(filepath.Join(root, "pro-file.txt"), nil, 0o644))
	assert.NoError(t, os.WriteFile(filepath.Join(root, "notes.txt"), nil, 0o644))
	sep := string(filepath.Separator)

	// Only directories count in a prompt for directories
	completed, ok := completeRepoPathText("PRO", root, "")
	assert.False(t, ok)
	assert.Empty(t, completed)
	completed, ok = completeRepoPathText("pro", root, "")
	assert.True(t, ok)
	assert.Equal(t, "project"+sep, completed)
	completed, ok = completeRepoPathText("pjt", root, "")
	assert.True(t, ok)
	assert.Equal(t, "project"+sep, completed)

	completed, ok = completeFilePathText("nts", root, "")
	assert.True(t, ok)
	assert.Equal(t, "notes.txt", completed, "a file gets no separator")
}
