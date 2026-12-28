package helpers

import (
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/jesseduffield/generics/set"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
	"golang.org/x/exp/slices"
	"gopkg.in/ozeidan/fuzzy-patricia.v3/patricia"
)

// Thinking out loud: I'm typically a staunch advocate of organising code by feature rather than type,
// because colocating code that relates to the same feature means far less effort
// to get all the context you need to work on any particular feature. But the one
// major benefit of grouping by type is that it makes it makes it less likely that
// somebody will re-implement the same logic twice, because they can quickly see
// if a certain method has been used for some use case, given that as a starting point
// they know about the type. In that vein, I'm including all our functions for
// finding suggestions in this file, so that it's easy to see if a function already
// exists for fetching a particular model.

type SuggestionsHelper struct {
	c *HelperCommon

	// files holds the repo's paths for file-path suggestions. It's rebuilt
	// asynchronously and read from the suggestions worker goroutine, so it lives
	// here as an atomic pointer rather than in the (UI-thread-only) model.
	files atomic.Pointer[repoPaths]
}

// repoPaths are the files of a repository and their folders. Neither changes once stored.
type repoPaths struct {
	trie *patricia.Trie
	// Fork: folders are the paths in trie that are folders, to colour them as such.
	folders *set.Set[string]
}

func NewSuggestionsHelper(
	c *HelperCommon,
) *SuggestionsHelper {
	self := &SuggestionsHelper{c: c}
	self.files.Store(&repoPaths{trie: patricia.NewTrie(), folders: set.New[string]()})
	return self
}

func (self *SuggestionsHelper) getRemoteNames() []string {
	return lo.Map(self.c.Model().Remotes, func(remote *models.Remote, _ int) string {
		return remote.Name
	})
}

func matchesToSuggestions(matches []string) []*types.Suggestion {
	return lo.Map(matches, func(match string, _ int) *types.Suggestion {
		return &types.Suggestion{
			Value: match,
			Label: match,
		}
	})
}

func (self *SuggestionsHelper) GetRemoteSuggestionsFunc() func(string) []*types.Suggestion {
	remoteNames := self.getRemoteNames()

	return FilterFunc(remoteNames)
}

func (self *SuggestionsHelper) getBranchNames() []string {
	return lo.Map(self.c.Model().Branches, func(branch *models.Branch, _ int) string {
		return branch.Name
	})
}

func (self *SuggestionsHelper) GetBranchNameSuggestionsFunc() func(string) []*types.Suggestion {
	branchNames := self.getBranchNames()

	return func(input string) []*types.Suggestion {
		// Fork: not matched as gui.filterMode says, see FilterFunc
		return lo.Map(matchSuggestionNames(input, branchNames), func(branchName string, _ int) *types.Suggestion {
			return &types.Suggestion{
				Value: branchName,
				Label: presentation.GetBranchTextStyle(branchName).Sprint(branchName),
			}
		})
	}
}

// GetWorktreeBranchNameSuggestionsFunc suggests branches you can base a new
// worktree on: local branches that aren't checked out in any worktree (you can't
// make a second worktree for them), plus remote branches that don't yet have a
// local branch of the same name. Picking a remote branch creates a new local
// tracking branch, which would fail if that local branch already existed (whether
// or not it's checked out), so we leave those out and you reach the branch via its
// local entry instead.
func (self *SuggestionsHelper) GetWorktreeBranchNameSuggestionsFunc() func(string) []*types.Suggestion {
	localBranchNames := lo.FilterMap(self.c.Model().Branches, func(branch *models.Branch, _ int) (string, bool) {
		_, checkedOut := git_commands.WorktreeForBranch(branch, self.c.Model().Worktrees)
		return branch.Name, !checkedOut
	})

	existingLocalBranches := set.NewFromSlice(self.getBranchNames())
	remoteBranchNames := lo.Filter(self.getRemoteBranchNames("/"), func(remoteBranchName string, _ int) bool {
		_, branchName, _ := strings.Cut(remoteBranchName, "/")
		return !existingLocalBranches.Includes(branchName)
	})

	return FilterFunc(append(localBranchNames, remoteBranchNames...))
}

// newRepoPaths puts files and their folders into a trie.
func newRepoPaths(files []string) *repoPaths {
	trie := patricia.NewTrie()
	seen := set.New[string]()
	for _, file := range files {
		// For every file we also want to add its parent directories, but only once.
		for i := range len(file) {
			if file[i] == '/' {
				dir := file[:i]
				if !seen.Includes(dir) {
					trie.Insert(patricia.Prefix(dir), dir)
					seen.Add(dir)
				}
			}
		}

		trie.Insert(patricia.Prefix(file), file)
	}
	return &repoPaths{trie: trie, folders: seen}
}

// here we asynchronously fetch the latest set of paths in the repo and store in
// self.c.Model().FilesTrie. On the main thread we'll be doing a fuzzy search via
// self.c.Model().FilesTrie. So if we've looked for a file previously, we'll start with
// the old trie and eventually it'll be swapped out for the new one.
func (self *SuggestionsHelper) GetFilePathSuggestionsFunc() func(string) []*types.Suggestion {
	_ = self.c.WithWaitingStatus(self.c.Tr.LoadingFileSuggestions, func(gocui.Task) error {
		// load every file in the repo
		files, err := self.c.Git().WorkingTree.AllRepoFiles()
		if err != nil {
			return err
		}

		// cache the trie for future use
		self.files.Store(newRepoPaths(files))
		self.c.OnUIThread(func() error {
			self.c.Contexts().Suggestions.RefreshSuggestions()
			return nil
		})

		return err
	})

	// Fork: the labels have the colours of paths. The styles and the submodules, which Git
	// lists as files, are copied here, on the UI thread.
	paths, textStyle := theme.Paths, theme.DefaultTextColor
	submodules := set.NewFromSlice(lo.Map(self.c.Model().Submodules, func(submodule *models.SubmoduleConfig, _ int) string {
		return submodule.FullPath()
	}))

	return func(input string) []*types.Suggestion {
		files := self.files.Load()
		filesTrie := files.trie
		// Fork: the trie is only walked for its order. Matching the names all at once
		// replaces upstream's choice by gui.filterMode, which is only for `/` here.
		names := []string{}
		_ = filesTrie.Visit(func(prefix patricia.Prefix, item patricia.Item) error {
			names = append(names, item.(string))
			return nil
		})
		matchingNames := matchSuggestionNames(input, names)

		styleLabel := func(name string) string {
			if files.folders.Includes(name) || submodules.Includes(name) {
				return paths.Folder(name, textStyle)
			}
			return paths.File(name, textStyle)
		}
		return lo.Map(matchingNames, func(name string, _ int) *types.Suggestion {
			return &types.Suggestion{Value: name, Label: name, StyleLabel: styleLabel}
		})
	}
}

func (self *SuggestionsHelper) getRemoteBranchNames(separator string) []string {
	return lo.FlatMap(self.c.Model().Remotes, func(remote *models.Remote, _ int) []string {
		return lo.Map(remote.Branches, func(branch *models.RemoteBranch, _ int) string {
			return fmt.Sprintf("%s%s%s", remote.Name, separator, branch.Name)
		})
	})
}

func (self *SuggestionsHelper) getRemoteBranchNamesForRemote(remoteName string) []string {
	remote, ok := lo.Find(self.c.Model().Remotes, func(remote *models.Remote) bool {
		return remote.Name == remoteName
	})
	if ok {
		return lo.Map(remote.Branches, func(branch *models.RemoteBranch, _ int) string {
			return branch.Name
		})
	}
	return nil
}

func (self *SuggestionsHelper) GetRemoteBranchesSuggestionsFunc(separator string) func(string) []*types.Suggestion {
	return FilterFunc(self.getRemoteBranchNames(separator))
}

func (self *SuggestionsHelper) GetRemoteBranchesForRemoteSuggestionsFunc(remoteName string) func(string) []*types.Suggestion {
	return FilterFunc(self.getRemoteBranchNamesForRemote(remoteName))
}

func (self *SuggestionsHelper) getTagNames() []string {
	return lo.Map(self.c.Model().Tags, func(tag *models.Tag, _ int) string {
		return tag.Name
	})
}

func (self *SuggestionsHelper) GetTagsSuggestionsFunc() func(string) []*types.Suggestion {
	tagNames := self.getTagNames()

	return FilterFunc(tagNames)
}

func (self *SuggestionsHelper) GetRefsSuggestionsFunc() func(string) []*types.Suggestion {
	remoteBranchNames := self.getRemoteBranchNames("/")
	localBranchNames := self.getBranchNames()
	tagNames := self.getTagNames()
	additionalRefNames := []string{"HEAD", "FETCH_HEAD", "MERGE_HEAD", "ORIG_HEAD"}

	refNames := append(append(append(remoteBranchNames, localBranchNames...), tagNames...), additionalRefNames...)

	return FilterFunc(refNames)
}

func (self *SuggestionsHelper) GetAuthorsSuggestionsFunc() func(string) []*types.Suggestion {
	authors := lo.Map(lo.Values(self.c.Model().Authors), func(author *models.Author, _ int) string {
		return author.Combined()
	})

	slices.Sort(authors)

	return FilterFunc(authors)
}

// Fork: upstream matches as gui.filterMode says; suggestions here are always
// matched by utils.MatchSuggestions.
func FilterFunc(options []string) func(string) []*types.Suggestion {
	return func(input string) []*types.Suggestion {
		return matchesToSuggestions(matchSuggestionNames(input, options))
	}
}

// matchSuggestionNames returns the names matching input, in display order
func matchSuggestionNames(input string, names []string) []string {
	return lo.Map(utils.MatchSuggestions(input, names), func(i int, _ int) string {
		return names[i]
	})
}
