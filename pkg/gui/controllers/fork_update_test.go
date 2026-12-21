package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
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
