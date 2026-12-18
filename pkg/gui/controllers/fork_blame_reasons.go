package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/blame"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: why a key of the blame view is crossed out. A line not committed yet has no commit, so the
// keys that need one say so; and the v b of a line says why there is no version before its commit.

// committedLineReason applies to the keys that need the commit of the selected line.
func (self *BlameController) committedLineReason() *types.DisabledReason {
	_, line, ok := self.helper().SelectedLine()
	if !ok {
		return &types.DisabledReason{Text: self.c.Tr.NoItemSelected}
	}
	if line.CommitHash == "" {
		return &types.DisabledReason{Text: self.c.Tr.BlameUncommittedReason}
	}
	return nil
}

// previousReason applies to v b: a line that is committed has a version before its commit, unless
// the commit added the file, or it is the oldest commit of a shallow clone whose history is not here.
// A line not committed yet is blamed on HEAD's version, which needs HEAD to have a commit.
func (self *BlameController) previousReason() *types.DisabledReason {
	_, line, ok := self.helper().SelectedLine()
	if !ok {
		return &types.DisabledReason{Text: self.c.Tr.NoItemSelected}
	}
	if line.CommitHash == "" {
		// git gives the version the line had in HEAD, unless the file is new there.
		if line.Previous == nil {
			return &types.DisabledReason{Text: self.c.Tr.BlameNoHeadReason}
		}
		return nil
	}

	commit := self.context().Result().Commits[line.CommitHash]
	if _, ok := commit.Previous[line.Path]; ok {
		return nil
	}
	if commit.Boundary {
		hasParent, err := self.c.Git().Blame.CommitHasParent(line.CommitHash)
		if err == nil && hasParent {
			return &types.DisabledReason{Text: self.c.Tr.BlameShallowReason}
		}
	}
	return &types.DisabledReason{Text: self.c.Tr.BlameAddedFileReason}
}

// editReason applies to e: only the working file is open in the editor, so a line of another version
// has no line in a file to go to.
func (self *BlameController) editReason() *types.DisabledReason {
	frame, ok := self.context().Stack().Top()
	if !ok {
		return &types.DisabledReason{Text: self.c.Tr.NoItemSelected}
	}
	if frame.Version.Kind != blame.KindWorking {
		return &types.DisabledReason{Text: self.c.Tr.BlameEditNotWorkingReason}
	}
	return nil
}
