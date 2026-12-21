package git_commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestForkUpdateComparison(t *testing.T) {
	root, _ := branchSyncTestRepo(t)
	base, ahead, sibling := upstreamFFHistory(t, root)
	commands := branchSyncTestCommands(t, root)
	for _, tc := range []struct {
		name, current, tracking string
		ahead, behind           int
	}{
		{"equal", base, base, 0, 0}, {"behind", base, ahead, 0, 1}, {"ahead", ahead, base, 1, 0}, {"diverged", ahead, sibling, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := commands.InspectForkUpdateComparison(tc.current, tc.tracking)
			assert.NoError(t, err)
			assert.Equal(t, tc.ahead, got.Ahead)
			assert.Equal(t, tc.behind, got.Behind)
			assert.NotEmpty(t, got.CurrentSubject)
			assert.NotEmpty(t, got.TrackingSubject)
		})
	}
	_, err := commands.InspectForkUpdateComparison("HEAD", base)
	assert.Error(t, err)
}
