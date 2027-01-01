package git_commands

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func requireTrackingTargetKind(t *testing.T, err error, kind TrackingTargetKind) *TrackingTargetError {
	t.Helper()
	var trackingErr *TrackingTargetError
	if !assert.ErrorAs(t, err, &trackingErr) {
		return nil
	}
	assert.Equal(t, kind, trackingErr.Kind)
	return trackingErr
}

func TestResolveTrackingTargetNames(t *testing.T) {
	h := branchPushTestHistory(t)
	commands := branchSyncTestCommands(t, h.root)

	// A short remote name, a short local name and a full ref each resolve to one ref.
	ref, err := commands.ResolveTrackingTarget("master", "origin/selected")
	branchPushRequireNoError(t, err)
	assert.Equal(t, "refs/remotes/origin/selected", ref)
	ref, err = commands.ResolveTrackingTarget("master", "selected")
	branchPushRequireNoError(t, err)
	assert.Equal(t, "refs/heads/selected", ref)
	ref, err = commands.ResolveTrackingTarget("master", "refs/remotes/origin/selected")
	branchPushRequireNoError(t, err)
	assert.Equal(t, "refs/remotes/origin/selected", ref)

	// A name that is both a local and a remote branch is refused, not chosen.
	gitTest(t, h.root, "update-ref", "refs/remotes/selected", h.base)
	_, err = commands.ResolveTrackingTarget("master", "selected")
	requireTrackingTargetKind(t, err, TrackingTargetBoth)
	gitTest(t, h.root, "update-ref", "-d", "refs/remotes/selected")

	// The branch itself, by its short or full name, is refused.
	_, err = commands.ResolveTrackingTarget("master", "master")
	requireTrackingTargetKind(t, err, TrackingTargetItself)
	_, err = commands.ResolveTrackingTarget("master", "refs/heads/master")
	requireTrackingTargetKind(t, err, TrackingTargetItself)

	// Missing names and refs are not found, whatever their form.
	for _, input := range []string{"origin/gone", "gone", "refs/heads/gone", "refs/remotes/origin/gone", "refs/heads/bad..name"} {
		_, err = commands.ResolveTrackingTarget("master", input)
		requireTrackingTargetKind(t, err, TrackingTargetNotFound)
	}

	// origin/HEAD-style aliases are refused, with the alias as the name typed.
	gitTest(t, h.root, "symbolic-ref", "refs/remotes/origin/alias", "refs/remotes/origin/selected")
	_, err = commands.ResolveTrackingTarget("master", "origin/alias")
	trackingErr := requireTrackingTargetKind(t, err, TrackingTargetSymbolic)
	if trackingErr != nil {
		assert.Equal(t, "origin/alias", trackingErr.Name)
	}
	// The same refusal comes from the preparation of a full alias ref.
	_, err = commands.PrepareBranchUpstream("master", h.mastertip, BranchUpstreamOptions{TrackingRef: "refs/remotes/origin/alias"})
	requireTrackingTargetKind(t, err, TrackingTargetSymbolic)
}

func TestTrackingTargetErrorsCarryCauseAndKind(t *testing.T) {
	cause := errors.New("git said no")
	err := errTrackingNotCommit("refs/remotes/origin/main", cause)
	trackingErr := requireTrackingTargetKind(t, err, TrackingTargetNotCommit)
	if trackingErr != nil {
		assert.Equal(t, "refs/remotes/origin/main", trackingErr.Ref)
	}
	assert.ErrorIs(t, err, cause)
}
