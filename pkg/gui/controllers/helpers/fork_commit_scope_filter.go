package helpers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/modes/filtering"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// Fork: the commit scope filters (w a, w d, w b) show the selected commits with their
// ancestors or descendants, or a branch, remote branch or tag with its history. Unlike
// the path filter they keep the screen mode, and they are applied and cleared the same
// way otherwise (see ModeHelper).

// SetCommitScopeFilter applies scope in place of any path, author or scope filter.
// cursorHash is the commit the cursor is on, which stays selected, and Commits is
// focused. Commits passes its own selection; Branches passes the branch's tip,
// because its own selection is not a commit.
func (self *ModeHelper) SetCommitScopeFilter(scope filtering.CommitScope, cursorHash string) error {
	commits := self.c.Contexts().LocalCommits
	// A cursor on a collapsed row stays on the row; on a commit it stays on that commit.
	selectCursor := commits.SelectCommitByHash
	if commits.CursorOnCollapsedRow() && commits.GetSelectedCommitHash() == cursorHash {
		selectCursor = commits.RestoreCursorByHash
	}
	return self.changeFilteringWithLayout(
		func() {
			// As for path filters, the scope replaces whatever filter was set.
			self.c.Modes().Filtering.Reset()
			self.c.Modes().Filtering.SetCommitScope(scope)
			self.c.Modes().Filtering.SetSelectedCommitHash(cursorHash)
		},
		func(land func()) {
			// The cursor commit is one of the scope's commits, so it stays visible.
			if !selectCursor(cursorHash) {
				self.c.Contexts().LocalCommits.SetSelection(0)
			}
			land()
		},
		self.commitScopeFilteringLayout,
	)
}

// commitScopeFilteringLayout leaves the screen mode alone when a commit scope is
// applied or cleared, and focuses Commits. The screen mode is the user's: a half
// screen may have come from + as well as from a path filter that a scope replaced,
// and the two cannot be told apart.
func (self *ModeHelper) commitScopeFilteringLayout(bool) {
	self.c.Context().Push(self.c.Contexts().LocalCommits, types.OnFocusOpts{})
}

// commitScopeDescription describes the active scope in plain text (see filterDescription).
// With marked, the refs it names are marked for a prompt.
func (self *ModeHelper) commitScopeDescription(marked bool) string {
	scope := self.c.Modes().Filtering.GetCommitScope()
	count := len(scope.Hashes)

	switch {
	case scope.Ref != "":
		return self.refScopeDescription(scope.Ref, marked)
	case len(scope.Refs) > 0:
		return self.refsScopeDescription(scope, marked)
	case scope.Descendants && count == 1:
		return fmt.Sprintf(self.c.Tr.ShowingCommitDescendantsOne, count)
	case scope.Descendants:
		return fmt.Sprintf(self.c.Tr.ShowingCommitDescendantsMany, count)
	case count == 1:
		return fmt.Sprintf(self.c.Tr.ShowingCommitAncestorsOne, count)
	default:
		return fmt.Sprintf(self.c.Tr.ShowingCommitAncestorsMany, count)
	}
}

// refsScopeDescription describes a scope of refs, which w a and w d take from a ref list.
// One ref is named; several are counted by kind. The refs of one list have one kind, so
// the first one gives it.
func (self *ModeHelper) refsScopeDescription(scope filtering.CommitScope, marked bool) string {
	if len(scope.Refs) == 1 {
		format := self.c.Tr.ShowingRefAncestorsOne
		if scope.Descendants {
			format = self.c.Tr.ShowingRefDescendantsOne
		}
		return fmt.Sprintf(format, self.refLabelSubject(scope.Refs[0], marked))
	}
	format := self.c.Tr.ShowingRefAncestorsMany
	if scope.Descendants {
		format = self.c.Tr.ShowingRefDescendantsMany
	}
	return fmt.Sprintf(format, self.refCountLabel(len(scope.Refs), scope.Refs[0]))
}

// refLabelSubject names one full ref name in a label: a local branch by its name, a remote
// branch by its name with the remote, and a tag as "tag name".
func (self *ModeHelper) refLabelSubject(ref string, marked bool) string {
	if name, isBranch := strings.CutPrefix(ref, "refs/heads/"); isBranch {
		return markValue(marked, promptmark.Branch, name)
	}
	if name, isTag := strings.CutPrefix(ref, "refs/tags/"); isTag {
		return "tag " + markValue(marked, promptmark.Tag, name)
	}
	return markValue(marked, promptmark.RemoteBranch, strings.TrimPrefix(ref, "refs/remotes/"))
}

// refCountLabel counts count refs of the kind of sample, a full ref name.
func (self *ModeHelper) refCountLabel(count int, sample string) string {
	switch {
	case strings.HasPrefix(sample, "refs/tags/"):
		return fmt.Sprintf(self.c.Tr.RefCountTags, count)
	case strings.HasPrefix(sample, "refs/remotes/"):
		return fmt.Sprintf(self.c.Tr.RefCountRemoteBranches, count)
	default:
		return fmt.Sprintf(self.c.Tr.RefCountBranches, count)
	}
}

// refScopeDescription describes a ref scope. A local branch names its upstream, as the
// model knows it when the label is drawn; the loader uses the same upstream, so a gone
// upstream counts as none.
func (self *ModeHelper) refScopeDescription(ref string, marked bool) string {
	if name, isBranch := strings.CutPrefix(ref, "refs/heads/"); isBranch {
		if upstream, ok := LocalBranchScopeUpstream(self.c.Model().Branches, name); ok {
			return fmt.Sprintf(self.c.Tr.ShowingBranchWithUpstream,
				markValue(marked, promptmark.Branch, name), markValue(marked, promptmark.RemoteBranch, upstream))
		}
		return fmt.Sprintf(self.c.Tr.ShowingBranchNoUpstream, markValue(marked, promptmark.Branch, name))
	}
	if name, isTag := strings.CutPrefix(ref, "refs/tags/"); isTag {
		return fmt.Sprintf(self.c.Tr.ShowingTagHistory, markValue(marked, promptmark.Tag, name))
	}
	return fmt.Sprintf(self.c.Tr.ShowingRemoteBranchHistory,
		markValue(marked, promptmark.RemoteBranch, strings.TrimPrefix(ref, "refs/remotes/")))
}

// LocalBranchScopeUpstream returns the upstream that a ref scope shows for the local
// branch called name, and false when it has none. It is shared by the status label
// and the w b menu, so that they agree with the loader about the upstream.
func LocalBranchScopeUpstream(branches []*models.Branch, name string) (string, bool) {
	for _, branch := range branches {
		if branch.Name == name && branch.IsTrackingRemote() && !branch.UpstreamGone {
			return branch.ShortUpstreamRefName(), true
		}
	}
	return "", false
}
