package git_commands

import "strings"

// Fork: v i says why a path is ignored, or why it is not. The rules come from IgnoreRulesFor, so that
// the answer is Git's own. The order of the checks is Git's: a folder that is ignored takes the files in
// it, and a rule for the file alone can't include them again.

// IgnoreKind says how the rules treat a path.
type IgnoreKind int

const (
	// IgnoreNone: no rule matches the path.
	IgnoreNone IgnoreKind = iota
	// IgnoreByRule: the last rule that matches the path itself ignores it.
	IgnoreByRule
	// IgnoreByFolder: a folder above the path is ignored, and with it everything inside.
	IgnoreByFolder
	// IgnoreTracked: a rule that ignores the path matches it, but it is tracked, so the rule has no effect.
	IgnoreTracked
	// IgnoreKept: the last rule that matches the path starts with "!", and keeps it from being ignored.
	IgnoreKept
)

// IgnoreExplanation is the answer to why a path is ignored.
type IgnoreExplanation struct {
	Kind IgnoreKind
	// Rule is the rule that decides, unless Kind is IgnoreNone.
	Rule IgnoreRule
	// Folder is the folder above the path that is ignored, for IgnoreByFolder and for a tracked
	// path under such a folder. It is relative to the repo root.
	Folder string
}

// ExplainIgnore says which rule decides whether the path is ignored. tracked says that the path is in the
// index, so that a rule that matches it has no effect.
func (self *WorkingTreeCommands) ExplainIgnore(file string, tracked bool) (IgnoreExplanation, error) {
	ancestors := ancestorFolders(file)
	folderRules, err := self.IgnoreRulesFor(ancestors)
	if err != nil {
		return IgnoreExplanation{}, err
	}

	// The topmost folder that is ignored decides for everything inside it.
	for _, folder := range ancestors {
		if rule, ok := folderRules[folder]; ok && !rule.IsNegated() {
			kind := IgnoreByFolder
			if tracked {
				kind = IgnoreTracked
			}
			return IgnoreExplanation{Kind: kind, Rule: rule, Folder: folder}, nil
		}
	}

	fileRules, err := self.IgnoreRulesFor([]string{file})
	if err != nil {
		return IgnoreExplanation{}, err
	}
	rule, ok := fileRules[file]
	switch {
	case !ok:
		return IgnoreExplanation{Kind: IgnoreNone}, nil
	case rule.IsNegated():
		return IgnoreExplanation{Kind: IgnoreKept, Rule: rule}, nil
	case tracked:
		return IgnoreExplanation{Kind: IgnoreTracked, Rule: rule}, nil
	default:
		return IgnoreExplanation{Kind: IgnoreByRule, Rule: rule}, nil
	}
}

// ancestorFolders returns the folders above the path, topmost first. "a/b/c" has "a" and "a/b".
func ancestorFolders(file string) []string {
	parts := strings.Split(file, "/")
	folders := make([]string, 0, len(parts)-1)
	for i := 1; i < len(parts); i++ {
		folders = append(folders, strings.Join(parts[:i], "/"))
	}
	return folders
}
