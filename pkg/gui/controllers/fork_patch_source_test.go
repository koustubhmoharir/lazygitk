package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

// patchSourceRefusal is the refusal for a source that is not in the checked-out branch's history.
func patchSourceRefusal(oid string) string {
	return "Not in the checked-out branch's history, so this can't change them: " + utils.ShortHash(oid)
}

// patchSourceFixture returns the patch menu action for a patch built from ids[1], which is HEAD,
// or from ids[2], a commit on another branch that HEAD does not reach. The Commits list is not
// consulted, so it does not matter what it holds.
func patchSourceFixture(t *testing.T, sourceInHistory bool) (*CustomPatchOptionsMenuAction, *selectedRebaseFlowUI, []string) {
	t.Helper()
	basic, ui, _, ids := selectedRebaseFlowFixture(t)
	ui.model.Commits = []*models.Commit{historicalTestCommit(ids[1]), historicalTestCommit(ids[0])}
	source := ids[2]
	if sourceInHistory {
		source = ids[1]
	}
	ui.git.Patch.PatchBuilder.To = source
	ui.git.Patch.PatchBuilder.CanRebase = true
	return &CustomPatchOptionsMenuAction{c: basic.c}, ui, ids
}

// Each source-editing action refuses, before it queues any work, when Git says the patch's
// source is not in the checked-out branch's history, so the rebase it would make cannot reach it.
func TestPatchSourceEditingRefusesSourceOutsideHistory(t *testing.T) {
	actions := map[string]func(*CustomPatchOptionsMenuAction) error{
		"remove from source": (*CustomPatchOptionsMenuAction).handleDeletePatchFromCommit,
		"move to index":      (*CustomPatchOptionsMenuAction).handleMovePatchIntoWorkingTree,
		"move to new commit": (*CustomPatchOptionsMenuAction).handlePullPatchIntoNewCommit,
		"move to new before": (*CustomPatchOptionsMenuAction).handlePullPatchIntoNewCommitBefore,
		"move to selected": func(self *CustomPatchOptionsMenuAction) error {
			return self.handleMovePatchToSelectedCommit(historicalTestCommit("0123456789abcdef0123456789abcdef01234567"))
		},
	}
	for name, action := range actions {
		t.Run(name, func(t *testing.T) {
			controller, ui, ids := patchSourceFixture(t, false)
			err := action(controller)
			if assert.Error(t, err) {
				assert.Equal(t, patchSourceRefusal(ids[2]), err.Error())
			}
			assert.Empty(t, ui.workers, "no rebase may be started")
		})
	}
}

func TestPatchSourceDisabledReasonOnlyWhenSourceIsOutsideHistory(t *testing.T) {
	controller, _, ids := patchSourceFixture(t, false)
	reason := controller.patchSourceDisabledReason()
	if assert.NotNil(t, reason) {
		assert.Equal(t, patchSourceRefusal(ids[2]), reason.Text)
	}

	controller, _, _ = patchSourceFixture(t, true)
	assert.Nil(t, controller.patchSourceDisabledReason())
}
