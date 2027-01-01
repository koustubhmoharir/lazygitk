package controllers

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

type branchUpstreamSwitchUI struct {
	*branchSyncPushTestUI
	activeGit                  *commands.GitCommand
	oldGit, newGit             *commands.GitCommand
	oldRefreshes, newRefreshes int
}

func (ui *branchUpstreamSwitchUI) Git() *commands.GitCommand { return ui.activeGit }
func (ui *branchUpstreamSwitchUI) RefreshFromWorker(types.RefreshOptions) {
	if ui.activeGit == ui.oldGit {
		ui.oldRefreshes++
	}
	if ui.activeGit == ui.newGit {
		ui.newRefreshes++
	}
}

// branchUpstreamOpenSet opens the set prompt of the topic branch and runs its inspection.
func branchUpstreamOpenSet(t *testing.T, f *branchSyncPushFixture) {
	t.Helper()
	if err := newBranchUpstreamFlow(f.sync.c, "topic").set(); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	if len(f.ui.prompts) != 1 {
		t.Fatalf("prompts=%d, want 1", len(f.ui.prompts))
	}
}

// branchUpstreamSubmit submits the set prompt and runs the change on the worker.
func branchUpstreamSubmit(t *testing.T, f *branchSyncPushFixture, input string) error {
	t.Helper()
	if err := f.ui.prompts[0].HandleConfirm(input); err != nil {
		return err
	}
	if err := f.ui.runWorker(t); err != nil {
		return err
	}
	return f.ui.runUI(t)
}

func branchUpstreamConfig(t *testing.T, f *branchSyncPushFixture) string {
	t.Helper()
	return branchSyncPushGit(t, f.root, "config", "--local", "--list")
}

func TestBranchUpstreamFlowSetByShortRemoteNameRunsWithoutQuestion(t *testing.T) {
	f := newBranchSyncPushFixture(t)
	branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/origin/other", f.sourceOID)
	f.ui.model.Remotes = []*models.Remote{{Name: "origin", Branches: []*models.RemoteBranch{{Name: "other", RemoteName: "origin"}}}}
	branchUpstreamOpenSet(t, f)
	if got := f.ui.prompts[0].Title; got != "Which branch should topic track?" {
		t.Fatalf("title %q", got)
	}
	if suggestions := f.ui.prompts[0].FindSuggestionsFunc(""); len(suggestions) == 0 || suggestions[0].Value != "origin/other" {
		t.Fatalf("remote branch is not suggested first: %+v", suggestions)
	}
	if err := branchUpstreamSubmit(t, f, "origin/other"); err != nil {
		t.Fatal(err)
	}
	if len(f.ui.confirms) != 0 {
		t.Fatalf("set asked %d questions", len(f.ui.confirms))
	}
	if got := branchSyncPushGit(t, f.root, "config", "branch.topic.remote"); got != "origin" {
		t.Fatalf("remote %q", got)
	}
	if got := branchSyncPushGit(t, f.root, "config", "branch.topic.merge"); got != "refs/heads/other" {
		t.Fatalf("merge %q", got)
	}
	if want := []string{"topic now tracks origin/other."}; strings.Join(f.ui.toasts, "\n") != strings.Join(want, "\n") {
		t.Fatalf("toasts %q, want %q", f.ui.toasts, want)
	}
}

func TestBranchUpstreamFlowSetRefusesWithTheWording(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(*testing.T, *branchSyncPushFixture)
		input string
		want  string
	}{
		{"empty", nil, "", "Enter the branch to track."},
		{"itself by name", nil, "topic", "A branch can't track itself."},
		{"itself by full ref", nil, "refs/heads/topic", "A branch can't track itself."},
		{"missing remote", nil, "origin/gone", "There is no branch origin/gone here. Fetch first if it is new."},
		{"missing full ref", nil, "refs/heads/gone", "There is no branch refs/heads/gone here. Fetch first if it is new."},
		{"both local and remote", func(t *testing.T, f *branchSyncPushFixture) {
			branchSyncPushGit(t, f.root, "update-ref", "refs/heads/origin/both", f.sourceOID)
			branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/origin/both", f.sourceOID)
		}, "origin/both", "origin/both is both a local and a remote branch. Enter refs/heads/origin/both or refs/remotes/origin/both."},
		{"symbolic alias", func(t *testing.T, f *branchSyncPushFixture) {
			branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/origin/other", f.sourceOID)
			branchSyncPushGit(t, f.root, "symbolic-ref", "refs/remotes/origin/alias", "refs/remotes/origin/other")
		}, "origin/alias", "origin/alias is a symbolic ref. Enter the branch it points to."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newBranchSyncPushFixture(t)
			if tc.setup != nil {
				tc.setup(t, f)
			}
			branchUpstreamOpenSet(t, f)
			err := branchUpstreamSubmit(t, f, tc.input)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("error %v, want %q", err, tc.want)
			}
			if strings.Contains(branchUpstreamConfig(t, f), "branch.topic.merge") {
				t.Fatal("refused input changed the tracking branch")
			}
		})
	}
}

// runUnset stops tracking: the inspection, then the change, which it queues.
func runUnset(t *testing.T, f *branchSyncPushFixture) error {
	t.Helper()
	if err := newBranchUpstreamFlow(f.sync.c, "topic").unset(); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runWorker(t); err != nil {
		return err
	}
	return f.ui.runUI(t)
}

func TestBranchUpstreamFlowUnsetRunsWithoutQuestion(t *testing.T) {
	for _, tracking := range []string{"refs/heads/topic", "refs/heads/gone"} {
		t.Run(tracking, func(t *testing.T) {
			f := newBranchSyncPushFixture(t)
			branchSyncPushGit(t, f.root, "config", "branch.topic.remote", "origin")
			branchSyncPushGit(t, f.root, "config", "branch.topic.merge", tracking)
			runUnset(t, f)
			if len(f.ui.confirms) != 0 {
				t.Fatalf("stop tracking asked %d questions", len(f.ui.confirms))
			}
			if config := branchUpstreamConfig(t, f); strings.Contains(config, "branch.topic.remote") || strings.Contains(config, "branch.topic.merge") {
				t.Fatalf("upstream config remains: %s", config)
			}
			if want := []string{"topic has no tracking branch now."}; strings.Join(f.ui.toasts, "\n") != strings.Join(want, "\n") {
				t.Fatalf("toasts %q, want %q", f.ui.toasts, want)
			}
		})
	}
}

func TestBranchUpstreamFlowCancelAndRepositoryGuards(t *testing.T) {
	f := newBranchSyncPushFixture(t)
	branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/origin/other", f.sourceOID)
	branchUpstreamOpenSet(t, f)
	if err := f.ui.prompts[0].HandleClose(); err != nil {
		t.Fatal(err)
	}
	if len(f.ui.workers) != 0 {
		t.Fatal("prompt cancel queued a write")
	}
	f.ui.state.generation++
	if err := f.ui.prompts[0].HandleConfirm("origin/other"); err == nil {
		t.Fatal("stale prompt confirmation was accepted")
	}
	if len(f.ui.workers) != 0 {
		t.Fatal("stale prompt confirmation queued a worker")
	}
	if strings.Contains(branchUpstreamConfig(t, f), "branch.topic.merge") {
		t.Fatal("stale prompt changed the tracking branch")
	}
}

func TestBranchUpstreamFlowRejectsStaleCallbacksAtEveryBoundary(t *testing.T) {
	for _, stage := range []string{"constructor-action", "inspect-worker-ui", "confirm-worker"} {
		for _, change := range []string{"pointer", "generation"} {
			t.Run(stage+"/"+change, func(t *testing.T) {
				f := newBranchSyncPushFixture(t)
				branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/origin/other", f.sourceOID)
				replacement := newBranchSyncPushFixture(t)
				switchUI := &branchUpstreamSwitchUI{branchSyncPushTestUI: f.ui, activeGit: f.git, oldGit: f.git, newGit: replacement.git}
				f.sync.c.HelperCommon.IGuiCommon = switchUI
				flow := newBranchUpstreamFlow(f.sync.c, "topic")
				makeStale := func() {
					if change == "pointer" {
						switchUI.activeGit = replacement.git
					} else {
						f.ui.state.generation++
					}
				}
				switch stage {
				case "constructor-action":
					makeStale()
					if err := flow.set(); err == nil {
						t.Fatal("stale action accepted")
					}
				case "inspect-worker-ui":
					if err := flow.set(); err != nil {
						t.Fatal(err)
					}
					if err := f.ui.runWorker(t); err != nil {
						t.Fatal(err)
					}
					makeStale()
					if err := f.ui.runUI(t); err == nil {
						t.Fatal("stale inspection callback accepted")
					}
				case "confirm-worker":
					branchUpstreamOpenSet(t, f)
					if err := f.ui.prompts[0].HandleConfirm("origin/other"); err != nil {
						t.Fatal(err)
					}
					makeStale()
					if err := f.ui.runWorker(t); err == nil {
						t.Fatal("stale change worker accepted")
					}
				}
				if switchUI.oldRefreshes != 0 || switchUI.newRefreshes != 0 {
					t.Fatalf("stale flow refreshed old=%d replacement=%d", switchUI.oldRefreshes, switchUI.newRefreshes)
				}
				if strings.Contains(branchUpstreamConfig(t, f), "branch.topic.merge") {
					t.Fatal("stale flow wrote tracking config")
				}
			})
		}
	}
}

func TestBranchUpstreamFlowCapturedBranchAndMutableModelDoNotRetarget(t *testing.T) {
	f := newBranchSyncPushFixture(t)
	branchSyncPushGit(t, f.root, "update-ref", "refs/heads/other", f.sourceOID)
	branchUpstreamOpenSet(t, f)
	f.ui.model.Branches = nil
	if err := branchUpstreamSubmit(t, f, "refs/heads/other"); err != nil {
		t.Fatal(err)
	}
	if got := branchSyncPushGit(t, f.root, "config", "branch.topic.merge"); got != "refs/heads/other" {
		t.Fatalf("change retargeted: merge %q", got)
	}
}

// The name and the tracking target are read when the change runs, so only the
// branch's own commit, which the prompt was opened at, can have gone stale.
func TestBranchUpstreamFlowRefusesChangedSourceAfterPrompt(t *testing.T) {
	for _, mutate := range []struct {
		name string
		fn   func(*testing.T, *branchSyncPushFixture)
	}{
		{"source tip", func(t *testing.T, f *branchSyncPushFixture) {
			t.Helper()
			branchSyncPushGit(t, f.root, "commit", "--allow-empty", "-m", "move topic")
			branchSyncPushGit(t, f.root, "branch", "-f", "topic", "HEAD")
		}},
	} {
		t.Run(mutate.name, func(t *testing.T) {
			f := newBranchSyncPushFixture(t)
			branchSyncPushGit(t, f.root, "update-ref", "refs/heads/other", f.sourceOID)
			branchUpstreamOpenSet(t, f)
			mutate.fn(t, f)
			if err := branchUpstreamSubmit(t, f, "refs/heads/other"); err == nil {
				t.Fatal("changed source was used")
			}
			if strings.Contains(branchUpstreamConfig(t, f), "branch.topic.merge") {
				t.Fatal("tracking config changed")
			}
		})
	}
}

func TestBranchUpstreamFlowAmbiguousConfigurationIsNotRepaired(t *testing.T) {
	const want = "The tracking branch of topic is set more than once, or outside this repository's own configuration, so lazygitk can't change it."
	for _, kind := range []string{"global", "include", "multiple-merge"} {
		for _, operation := range []string{"set", "unset"} {
			t.Run(kind+"/"+operation, func(t *testing.T) {
				globalConfig := filepath.Join(t.TempDir(), "global-config")
				if err := os.WriteFile(globalConfig, nil, 0o600); err != nil {
					t.Fatal(err)
				}
				t.Setenv("GIT_CONFIG_GLOBAL", globalConfig)
				f := newBranchSyncPushFixture(t)
				switch kind {
				case "global":
					branchSyncPushGit(t, f.root, "config", "--global", "branch.topic.remote", "origin")
					branchSyncPushGit(t, f.root, "config", "--global", "branch.topic.merge", "refs/heads/topic")
				case "include":
					included := filepath.Join(t.TempDir(), "included-config")
					if err := os.WriteFile(included, []byte("[branch \"topic\"]\n remote = origin\n merge = refs/heads/topic\n"), 0o600); err != nil {
						t.Fatal(err)
					}
					branchSyncPushGit(t, f.root, "config", "--local", "include.path", included)
				case "multiple-merge":
					branchSyncPushGit(t, f.root, "config", "branch.topic.remote", "origin")
					branchSyncPushGit(t, f.root, "config", "--add", "branch.topic.merge", "refs/heads/topic")
					branchSyncPushGit(t, f.root, "config", "--add", "branch.topic.merge", "refs/heads/other")
				}
				if kind != "multiple-merge" {
					branchSyncPushGit(t, f.root, "config", "--local", "branch.topic.remote", "origin")
					branchSyncPushGit(t, f.root, "config", "--local", "branch.topic.merge", "refs/heads/topic")
				}
				before, err := os.ReadFile(filepath.Join(f.root, ".git", "config"))
				if err != nil {
					t.Fatal(err)
				}
				var runErr error
				if operation == "unset" {
					runErr = runUnset(t, f)
				} else {
					branchUpstreamOpenSet(t, f)
					runErr = branchUpstreamSubmit(t, f, "refs/heads/main")
				}
				if runErr == nil || runErr.Error() != want {
					t.Fatalf("error %v, want %q", runErr, want)
				}
				after, err := os.ReadFile(filepath.Join(f.root, ".git", "config"))
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(before, after) {
					t.Fatal("ambiguous operation changed config bytes")
				}
			})
		}
	}
}

func TestBranchUpstreamFlowSetAcceptsDirectLocalTarget(t *testing.T) {
	f := newBranchSyncPushFixture(t)
	branchUpstreamOpenSet(t, f)
	if err := branchUpstreamSubmit(t, f, "refs/heads/main"); err != nil {
		t.Fatal(err)
	}
	if got := branchSyncPushGit(t, f.root, "config", "branch.topic.merge"); got != "refs/heads/main" {
		t.Fatalf("merge %q", got)
	}
	if want := []string{"topic now tracks main."}; strings.Join(f.ui.toasts, "\n") != strings.Join(want, "\n") {
		t.Fatalf("toasts %q, want %q", f.ui.toasts, want)
	}
}

func TestBranchUpstreamFlowPromptDoesNotShowPriorRemoteURL(t *testing.T) {
	f := newBranchSyncPushFixture(t)
	raw := "https://user:secret@example.com/r?token=secret#private"
	branchSyncPushGit(t, f.root, "config", "branch.topic.remote", raw)
	branchSyncPushGit(t, f.root, "config", "branch.topic.merge", "refs/heads/main")
	before, err := os.ReadFile(filepath.Join(f.root, ".git", "config"))
	if err != nil {
		t.Fatal(err)
	}
	branchUpstreamOpenSet(t, f)
	for _, secret := range []string{"secret", "token=", "private", "user:"} {
		if strings.Contains(f.ui.prompts[0].InitialContent, secret) {
			t.Fatalf("prompt exposed %q: %q", secret, f.ui.prompts[0].InitialContent)
		}
	}
	after, err := os.ReadFile(filepath.Join(f.root, ".git", "config"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("opening the prompt modified native config")
	}
}

func TestTrackRemoteBranchAsksOnceAndNamesThePreviousTrackingBranch(t *testing.T) {
	f := newBranchSyncPushFixture(t)
	branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/origin/other", f.sourceOID)
	branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/origin/dev", f.sourceOID)
	f.ui.model.Branches = []*models.Branch{{Name: "topic", Head: true}}
	remote := &models.RemoteBranch{Name: "other", RemoteName: "origin"}
	if err := trackRemoteBranch(f.sync.c, remote); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	if len(f.ui.confirms) != 1 || promptmark.Strip(f.ui.confirms[0].Prompt) != "Make topic track origin/other?" {
		t.Fatalf("question %+v", f.ui.confirms)
	}
	if err := f.ui.confirms[0].HandleConfirm(); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	if got := branchSyncPushGit(t, f.root, "config", "branch.topic.merge"); got != "refs/heads/other" {
		t.Fatalf("merge %q", got)
	}

	// Tracking the dev branch now replaces the other one, and the question says so.
	remote = &models.RemoteBranch{Name: "dev", RemoteName: "origin"}
	if err := trackRemoteBranch(f.sync.c, remote); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	if got := promptmark.Strip(f.ui.confirms[len(f.ui.confirms)-1].Prompt); got != "Make topic track origin/dev?\n\nIt tracks origin/other now." {
		t.Fatalf("question %q", got)
	}

	if err := f.ui.confirms[len(f.ui.confirms)-1].HandleConfirm(); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	if got := branchSyncPushGit(t, f.root, "config", "branch.topic.merge"); got != "refs/heads/dev" {
		t.Fatalf("merge %q", got)
	}

	// Tracking what it already tracks asks nothing.
	confirms := len(f.ui.confirms)
	if err := trackRemoteBranch(f.sync.c, remote); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := f.ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	if len(f.ui.confirms) != confirms {
		t.Fatal("tracking the same branch asked again")
	}
	if got := f.ui.toasts[len(f.ui.toasts)-1]; got != "topic already tracks origin/dev." {
		t.Fatalf("toast %q", got)
	}
}
