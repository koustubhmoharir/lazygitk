package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/sahilm/fuzzy"
	"github.com/samber/lo"
)

// Fork: suggestions for the Commits go-to prompt (# in Commits, see
// controllers/fork_go_to_ref.go). Local branches come first, then remote branches
// as remote/branch, then tags, each styled as its own pane styles it. Every local
// branch, remote branch and tag is listed once, so none is hidden by another. The
// detached HEAD entry is not a branch and is not listed.
//
// A suggestion shows the short name only when typing that short name resolves to
// the same ref under ClassifyCheckoutByName's rules. Otherwise it shows the full ref
// name, which always resolves to its ref:
//   - a local branch x is always x, because a local branch wins over the others;
//   - a remote branch r/b is r/b, unless a local branch or a tag named r/b exists;
//   - a tag t is t, unless a local branch named t or a remote branch t exists.

type goToRefEntry struct {
	value string
	style func(string) string
}

// GetGoToRefSuggestionsFunc returns the suggestions for the go-to prompt. The
// entries are read when the prompt opens. Typing filters them by their values with
// the same matching as the other name suggestions.
func (self *SuggestionsHelper) GetGoToRefSuggestionsFunc() func(string) []*types.Suggestion {
	entries := self.goToRefEntries()
	values := lo.Map(entries, func(entry goToRefEntry, _ int) string { return entry.value })

	return func(input string) []*types.Suggestion {
		indexes := lo.Range(len(entries))
		if input != "" {
			indexes = lo.Map(utils.Find(input, values, self.c.UserConfig().Gui.UseFuzzySearch()),
				func(match fuzzy.Match, _ int) int { return match.Index })
		}
		return lo.Map(indexes, func(i int, _ int) *types.Suggestion {
			return &types.Suggestion{
				Value: entries[i].value,
				Label: entries[i].style(entries[i].value),
			}
		})
	}
}

func (self *SuggestionsHelper) goToRefEntries() []goToRefEntry {
	branches := self.c.Model().Branches
	localNames := map[string]bool{}
	for _, branch := range branches {
		if !branch.DetachedHead {
			localNames[branch.Name] = true
		}
	}
	remoteNames := map[string]bool{}
	for _, remote := range self.c.Model().Remotes {
		for _, branch := range remote.Branches {
			remoteNames[branch.FullName()] = true
		}
	}
	tagNames := map[string]bool{}
	for _, tag := range self.c.Model().Tags {
		tagNames[tag.RefName()] = true
	}

	var entries []goToRefEntry
	for _, branch := range branches {
		if !branch.DetachedHead {
			entries = append(entries, goToRefEntry{value: branch.Name, style: branchNameStyle(branch.Name)})
		}
	}
	for _, remote := range self.c.Model().Remotes {
		for _, branch := range remote.Branches {
			value := branch.FullName()
			if localNames[value] || tagNames[value] {
				value = "refs/remotes/" + value
			}
			entries = append(entries, goToRefEntry{value: value, style: branchNameStyle(branch.Name)})
		}
	}
	for _, tag := range self.c.Model().Tags {
		value := tag.RefName()
		if localNames[value] || remoteNames[value] {
			value = "refs/tags/" + value
		}
		entries = append(entries, goToRefEntry{value: value, style: tagNameStyle})
	}
	return entries
}

// branchNameStyle styles a branch name as the Branches pane does. A remote branch
// is styled by its branch name, without the remote, as the Remote branches pane does.
func branchNameStyle(name string) func(string) string {
	return func(value string) string {
		return presentation.GetBranchTextStyle(name).Sprint(value)
	}
}

// tagNameStyle styles a tag name as the Tags pane does.
func tagNameStyle(value string) string {
	return theme.DefaultTextColor.Sprint(value)
}
