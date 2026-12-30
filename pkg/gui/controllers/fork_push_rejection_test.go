package controllers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The outputs are Git's stderr for each case, as git 2.51 writes it.
const (
	pushRejectedDiverged = `error: failed to push some refs to '../remote.git'
hint: Updates were rejected because the tip of your current branch is behind
hint: its remote counterpart. If you want to integrate the remote changes,
hint: use 'git pull' before pushing again.
hint: See the 'Note about fast-forwards' in 'git push --help' for details.
`
	pushRejectedUnfetched = `error: failed to push some refs to '../remote.git'
hint: Updates were rejected because the remote contains work that you do not
hint: have locally. This is usually caused by another repository pushing to
hint: the same ref. If you want to integrate the remote changes, use
hint: 'git pull' before pushing again.
hint: See the 'Note about fast-forwards' in 'git push --help' for details.
`
	pushRejectedLease = `error: failed to push some refs to '../remote.git'
`
)

func TestClassifyBranchSyncPushRejection(t *testing.T) {
	for _, tc := range []struct {
		name   string
		forced bool
		output string
		want   branchSyncPushRejection
	}{
		{"plain diverged from fetched tracking", false, pushRejectedDiverged, branchSyncPushRejectionBehind},
		{"plain with the remote ahead and no tracking", false, pushRejectedUnfetched, branchSyncPushRejectionUnfetched},
		{"forced with the remote ahead", true, pushRejectedUnfetched, branchSyncPushRejectionUnfetched},
		{"forced with a stale lease", true, pushRejectedLease, branchSyncPushRejectionLease},
		{"forced with a stale lease and a behind hint", true, pushRejectedDiverged, branchSyncPushRejectionLease},
		{"plain without a hint", false, pushRejectedLease, branchSyncPushRejectionNone},
		{"plain tip behind wording of other Git versions", false, "error: failed to push some refs\nhint: branch tip is behind its remote\n", branchSyncPushRejectionBehind},
		{"unrelated failure", false, "remote: Permission to repo denied\nfatal: unable to access\n", branchSyncPushRejectionNone},
		{"unrelated failure when forced", true, "fatal: unable to access\n", branchSyncPushRejectionNone},
		{"empty output", false, "", branchSyncPushRejectionNone},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, classifyBranchSyncPushRejection(tc.forced, tc.output))
		})
	}
}
