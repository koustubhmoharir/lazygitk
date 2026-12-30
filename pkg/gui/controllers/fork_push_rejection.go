package controllers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// branchSyncPushRejection is the reason for a refused push that lazygitk can
// explain above Git's own output.
type branchSyncPushRejection uint8

const (
	branchSyncPushRejectionNone branchSyncPushRejection = iota
	// branchSyncPushRejectionUnfetched: the remote branch has commits that the
	// local repository has not fetched.
	branchSyncPushRejectionUnfetched
	// branchSyncPushRejectionBehind: a plain push that the branch's commits do
	// not contain the remote branch's commits.
	branchSyncPushRejectionBehind
	// branchSyncPushRejectionLease: a forced push that Git refused, most likely
	// because the remote branch is no longer at the lease.
	branchSyncPushRejectionLease
)

// classifyBranchSyncPushRejection reads Git's error output for a failed push. The
// hints that Git prints with a rejected update name the cause. Git does not name a
// lease failure, so a forced push that failed without any other hint is taken as one.
func classifyBranchSyncPushRejection(forced bool, output string) branchSyncPushRejection {
	switch {
	case strings.Contains(output, "the remote contains work that you do"):
		return branchSyncPushRejectionUnfetched
	case !forced && (strings.Contains(output, "branch is behind") || strings.Contains(output, "branch tip is behind")):
		return branchSyncPushRejectionBehind
	case forced && strings.Contains(output, "failed to push some refs"):
		return branchSyncPushRejectionLease
	default:
		return branchSyncPushRejectionNone
	}
}

// explainRejectedPush puts a line above Git's output for a push that Git refused,
// and keeps the original error. Other failures are returned unchanged, and so is one of several push
// URLs, because the push to the others may have succeeded.
func (flow *branchSyncPushFlow) explainRejectedPush(plan git_commands.BranchPushPlan, err error) error {
	if err == nil || len(plan.ConfiguredPushURLs()) > 1 {
		return err
	}
	tr := flow.target.c.Tr
	name := plan.Name()
	tracked := flow.tracksDestination(plan.Options())
	var line string
	switch classifyBranchSyncPushRejection(plan.Options().ForceWithLease, err.Error()) {
	case branchSyncPushRejectionUnfetched:
		if tracked {
			line = fmt.Sprintf(tr.BranchSyncPushRejectedUnfetched, name, name)
		} else {
			line = fmt.Sprintf(tr.BranchSyncPushRejectedUnfetchedUntracked, name)
		}
	case branchSyncPushRejectionBehind:
		if tracked {
			line = fmt.Sprintf(tr.BranchSyncPushRejectedBehind, name, name, name)
		} else {
			line = fmt.Sprintf(tr.BranchSyncPushRejectedBehindUntracked, name, name)
		}
	case branchSyncPushRejectionLease:
		line = fmt.Sprintf(tr.BranchSyncPushRejectedLease, name, utils.ShortHash(plan.LeaseOID()))
	default:
		return err
	}
	return fmt.Errorf("%s\n\n%w", line, err)
}
