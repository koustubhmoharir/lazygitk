package controllers

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

func TestForkUpdateDecision(t *testing.T) {
	for _, tc := range []struct {
		name          string
		ahead, behind int
		want          forkUpdateDecisionKind
	}{
		{"equal", 0, 0, forkUpdateNoop},
		{"ahead", 1, 0, forkUpdateNoop},
		{"behind", 0, 1, forkUpdateBehind},
		{"diverged", 1, 1, forkUpdateDiverged},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, forkUpdateDecision(git_commands.ForkUpdateComparison{Ahead: tc.ahead, Behind: tc.behind}))
		})
	}
}

// The checks run in this order, and each reason is the one that is true for
// the settings. Git's upstream atoms are empty for most of these cases, so the
// configured remote and merge decide.
func TestForkUpdateTrackingProblem(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	remotes := []string{"origin", "upstream"}
	tracked := git_commands.BranchSyncInfo{Name: "feature", HasTrackingConfig: true, ConfiguredRemote: "origin", ConfiguredMerge: "refs/heads/main", UpstreamTrackingRef: "refs/remotes/origin/main"}
	withRemote := func(remote, merge string) git_commands.BranchSyncInfo {
		info := tracked
		info.ConfiguredRemote, info.ConfiguredMerge = remote, merge
		return info
	}
	for _, tc := range []struct {
		name        string
		info        git_commands.BranchSyncInfo
		localExists bool
		want        string
	}{
		{"no tracking settings", git_commands.BranchSyncInfo{Name: "feature"}, false, "feature doesn't track any branch."},
		{"merge without remote", git_commands.BranchSyncInfo{Name: "feature", HasTrackingConfig: true, ConfiguredMerge: "refs/heads/main"}, false, "feature doesn't track any branch."},
		{"remote without merge", git_commands.BranchSyncInfo{Name: "feature", HasTrackingConfig: true, ConfiguredRemote: "origin"}, false, "feature doesn't track any branch."},
		{"duplicated settings", git_commands.BranchSyncInfo{Name: "feature", HasTrackingConfig: true}, false, "feature can't be updated, because its tracking settings are duplicated, inherited or invalid."},
		{"duplicated or inherited settings that Git resolves", git_commands.BranchSyncInfo{Name: "feature", HasTrackingConfig: true, UpstreamRemote: "origin", UpstreamRef: "refs/heads/main", UpstreamTrackingRef: "refs/remotes/origin/main"}, false, ""},
		{"URL", withRemote("https://example.invalid/repo.git", "refs/heads/main"), false, "feature tracks main at a URL and not on a named remote, so it can't be updated here."},
		{"remote name not configured", withRemote("gone", "refs/heads/main"), false, "feature tracks main on gone, but there is no remote with that name."},
		{"refspec does not include branch", func() git_commands.BranchSyncInfo {
			info := tracked
			info.UpstreamTrackingRef = ""
			return info
		}(), false, "feature tracks main on origin, but the fetch refspecs of origin don't include that branch."},
		{"local branch missing", withRemote(".", "refs/heads/topic"), false, "feature tracks the local branch topic, which doesn't exist."},
		{"local branch present", withRemote(".", "refs/heads/topic"), true, ""},
		{"usable tracking branch", tracked, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := forkUpdateTrackingProblem(tr, tc.info, remotes, tc.localExists)
			assert.Equal(t, tc.want, promptmark.Strip(got))
			if tc.name == "URL" {
				assert.NotContains(t, got, "example.invalid")
			}
		})
	}
}

// A fetch that finds no tracked branch asks for the tracking settings to change.
func TestForkUpdateFetchErrorForMissingRemoteBranch(t *testing.T) {
	f := newBranchSyncPushFixture(t)
	flow := &branchSyncUpdateFlow{
		target:      newBranchSyncTarget(f.sync.c, branchSyncSource{name: "main"}),
		info:        git_commands.BranchSyncInfo{Name: "main"},
		options:     git_commands.BranchFetchOptions{Remote: "origin", RemoteRef: "refs/heads/gone", TrackingRef: "refs/remotes/origin/gone"},
		quickUpdate: true,
	}
	if err := flow.fetchError(errors.New("fatal: couldn't find remote ref refs/heads/gone")); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	menu := f.ui.menus[len(f.ui.menus)-1]
	assert.Equal(t, "main tracks gone on origin, but that branch no longer exists there.", promptmark.Strip(menu.Prompt))
}

// A changed branch reports the message for the update, and still matches
// git_commands.ErrBranchSyncChanged for callers that check it.
func TestForkUpdateChangedErrorKeepsSentinel(t *testing.T) {
	f := newBranchSyncPushFixture(t)
	flow := &branchSyncUpdateFlow{
		target:      newBranchSyncTarget(f.sync.c, branchSyncSource{name: "main"}),
		info:        git_commands.BranchSyncInfo{Name: "main"},
		quickUpdate: true,
	}
	err := flow.reinspectOffBranch()
	assert.ErrorIs(t, err, git_commands.ErrBranchSyncChanged)
	assert.EqualError(t, err, "main was not updated, because the branch or its remote settings changed in the meantime. Try again.")
	err = flow.reinspectCurrent()
	assert.ErrorIs(t, err, git_commands.ErrBranchSyncChanged)
	assert.EqualError(t, err, "main was not updated, because the branch or its remote settings changed in the meantime. Try again.")
}

// forkUpdateIntegrationFlow is an update of main from origin/main, whose plan
// is reviewed by integrationReviewPrompt.
func forkUpdateIntegrationFlow(f *branchSyncPushFixture) *branchSyncUpdateFlow {
	return &branchSyncUpdateFlow{
		target:  newBranchSyncTarget(f.sync.c, branchSyncSource{name: "main"}),
		options: git_commands.BranchFetchOptions{Remote: "origin", RemoteRef: "refs/heads/main", TrackingRef: "refs/remotes/origin/main"},
	}
}

// forkUpdateDivergeMain adds a commit to main that topic does not have, so that
// integrating topic into main is not a fast-forward.
func forkUpdateDivergeMain(t *testing.T, f *branchSyncPushFixture) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(f.root, "main-only"), []byte("change"), 0o600); err != nil {
		t.Fatal(err)
	}
	branchSyncPushGit(t, f.root, "add", "main-only")
	branchSyncPushGit(t, f.root, "commit", "-qm", "main extra")
}

// Each integration method asks its own question, and the paragraphs after it
// say what Git does on its own.
func TestForkUpdateIntegrationReviewPrompt(t *testing.T) {
	type question struct {
		name   string
		setup  func(t *testing.T, f *branchSyncPushFixture)
		method git_commands.PullIntegrationMethod
		want   func(hash string) string
	}
	for _, tc := range []question{
		{"fast-forward", nil, git_commands.PullIntegrationFastForwardOnly, func(h string) string {
			return "Fast-forward main to origin/main (" + h + ")?"
		}},
		{"merge", forkUpdateDivergeMain, git_commands.PullIntegrationMerge, func(h string) string {
			return "Merge origin/main (" + h + ") into main?"
		}},
		{"merge with a merge commit", nil, git_commands.PullIntegrationMergeNoFF, func(h string) string {
			return "Merge origin/main (" + h + ") into main with a merge commit?"
		}},
		{"rebase", forkUpdateDivergeMain, git_commands.PullIntegrationRebase, func(h string) string {
			return "Rebase main onto origin/main (" + h + ")?"
		}},
		{"rebase keeping merge commits", forkUpdateDivergeMain, git_commands.PullIntegrationRebaseMerges, func(h string) string {
			return "Rebase main onto origin/main (" + h + "), keeping merge commits?"
		}},
		{"interactive rebase", forkUpdateDivergeMain, git_commands.PullIntegrationRebaseInteractive, func(h string) string {
			return "Start an interactive rebase of main onto origin/main (" + h + ")?"
		}},
		{"configured merge with ff", func(t *testing.T, f *branchSyncPushFixture) {
			t.Helper()
			branchSyncPushGit(t, f.root, "config", "branch.main.mergeOptions", "--no-ff")
			branchSyncPushGit(t, f.root, "config", "pull.ff", "false")
		}, git_commands.PullIntegrationDefault, func(h string) string {
			return "Merge origin/main (" + h + ") into main as configured in Git?\n\nbranch.main.mergeOptions: --no-ff\npull.ff: false"
		}},
		{"configured merge without pull.ff", func(t *testing.T, f *branchSyncPushFixture) {
			t.Helper()
			branchSyncPushGit(t, f.root, "config", "branch.main.mergeOptions", "--no-ff")
		}, git_commands.PullIntegrationDefault, func(h string) string {
			return "Merge origin/main (" + h + ") into main as configured in Git?\n\nbranch.main.mergeOptions: --no-ff"
		}},
		{"configured rebase", func(t *testing.T, f *branchSyncPushFixture) {
			t.Helper()
			forkUpdateDivergeMain(t, f)
			branchSyncPushGit(t, f.root, "config", "branch.main.rebase", "true")
		}, git_commands.PullIntegrationDefault, func(h string) string {
			return "Rebase main onto origin/main (" + h + ") as configured in Git?\n\nThe rebase will use your rebase settings in Git, except rebase.updateRefs, which will be off: other branches will not be moved."
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newBranchSyncPushFixture(t)
			if tc.setup != nil {
				tc.setup(t, f)
			}
			plan := integrationExecPlan(t, f, tc.method)
			got := promptmark.Strip(forkUpdateIntegrationFlow(f).integrationReviewPrompt(plan, false))
			assert.Equal(t, tc.want(utils.ShortHash(plan.TargetOID())), got)
		})
	}
}

// Git resolves tracking settings that are duplicated or inherited, so u updates such a branch.
func TestForkUpdateAcceptsTrackingThatGitResolves(t *testing.T) {
	f := newBranchSyncPushFixture(t)
	branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/origin/topic", "refs/heads/topic")
	branchSyncPushGit(t, f.root, "config", "branch.topic.remote", "origin")
	branchSyncPushGit(t, f.root, "config", "branch.topic.merge", "refs/heads/topic")
	branchSyncPushGit(t, f.root, "config", "--add", "branch.topic.merge", "refs/heads/topic")

	info, err := f.sync.c.Git().Sync.InspectBranchSync("topic")
	assert.NoError(t, err)
	assert.True(t, info.HasTrackingConfig)
	assert.Empty(t, info.ConfiguredRemote)
	assert.Empty(t, forkUpdateTrackingProblem(i18n.EnglishTranslationSet(), info, []string{"origin"}, false))
}
