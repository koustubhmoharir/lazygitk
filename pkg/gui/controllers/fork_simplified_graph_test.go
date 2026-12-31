package controllers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/config"
	guicontext "github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

type collapsedRowUI struct {
	*rewordFailureUI
}

func (ui *collapsedRowUI) KeybindingsOpts() types.KeybindingsOpts {
	return types.KeybindingsOpts{
		Config:  common.NewDummyCommon().UserConfig().Keybinding,
		GetKeys: config.GetValidatedKeyBindingKeys,
	}
}

// collapsedRowFixture is a Commits list in the simplified graph over a history of four
// commits, of which the newest is HEAD and the other three share a row.
func collapsedRowFixture(t *testing.T) (*LocalCommitsController, *collapsedRowUI) {
	t.Helper()
	controller, rewordUI, root := rewordFailureFixture(t)
	if err := os.Remove(filepath.Join(root, ".git", "hooks", "pre-commit")); err != nil {
		t.Fatal(err)
	}
	selectedRebaseFlowGit(t, root, "commit", "-qm", "fourth", "--allow-empty")

	pool := &utils.StringPool{}
	ids := []string{}
	for _, rev := range []string{"HEAD", "HEAD~1", "HEAD~2", "HEAD~3"} {
		ids = append(ids, selectedRebaseFlowGit(t, root, "rev-parse", rev))
	}
	commits := []*models.Commit{}
	for i, id := range ids {
		parents := []string{}
		if i+1 < len(ids) {
			parents = []string{ids[i+1]}
		}
		commits = append(commits, models.NewCommit(pool, models.NewCommitOpts{Hash: id, Parents: parents}))
	}

	ui := &collapsedRowUI{rewordFailureUI: rewordUI}
	ui.model.Commits = commits
	ui.model.HeadCommitHash = ids[0]
	view := guicontext.NewLocalCommitsViewModel(
		func() []*models.Commit { return ui.model.Commits },
		&guicontext.ContextCommon{Common: common.NewDummyCommon(), IGuiCommon: ui},
	)
	view.ToggleSimplifiedGraph()
	view.SetSimplifiedGraphLoad(true, nil)
	context := &guicontext.LocalCommitsContext{LocalCommitsViewModel: view}
	ui.tree.LocalCommits = context
	controller.c.IGuiCommon = ui
	controller.c.HelperCommon.IGuiCommon = ui
	controller.c.IGetHelpers = selectedRebaseFlowHelpers{value: &helpers.Helpers{Suggestions: helpers.NewSuggestionsHelper(controller.c.HelperCommon)}}
	controller.ListControllerTrait = NewListControllerTrait[*models.Commit](
		controller.c, context, view.GetSelected, view.GetSelectedItems)
	return controller, ui
}

func TestCollapsedRowQuestionsSayHowManyCommits(t *testing.T) {
	controller, ui := collapsedRowFixture(t)
	view := controller.context()
	// The row below HEAD, without the root, which can't be rewritten here
	view.SetSelection(1)
	commits, start, end := view.GetSelectedItems()
	assert.Len(t, commits, 2, "the root has no parent, so it has a row of its own")

	assert.NoError(t, controller.drop(commits, start, end))
	assert.NoError(t, controller.revert(commits, start, end))
	assert.Equal(t, "Drop 2 commits?\n\nThe commit after them will be rebased.", promptmark.Strip(ui.confirmations[0].Prompt))
	assert.Equal(t, "Drop commits", ui.confirmations[0].Title)
	assert.Equal(t, "Are you sure you want to revert the 2 selected commits?", ui.confirmations[1].Prompt)

	assert.NoError(t, controller.amendAttribute(commits, start, end))
	assert.Equal(t, "Amend commit attribute (2 commits)", ui.menus[0].Title)

	// Without hidden commits the questions are as before
	view.SetSelection(0)
	commits, start, end = view.GetSelectedItems()
	assert.NoError(t, controller.drop(commits, start, end))
	assert.True(t, strings.HasPrefix(promptmark.Strip(ui.confirmations[2].Prompt), "Drop "+utils.ShortHash(commits[0].Hash())+" "), "one commit is named: %q", ui.confirmations[2].Prompt)
	assert.NoError(t, controller.amendAttribute(commits, start, end))
	assert.Equal(t, "Amend commit attribute", ui.menus[1].Title)
}

func TestCollapsedRowIsNotOneCommit(t *testing.T) {
	controller, _ := collapsedRowFixture(t)
	view := controller.context()
	basic := &BasicCommitsController{c: controller.c, context: view}

	view.SetSelection(0)
	assert.Nil(t, basic.cursorShowsOneCommit())

	view.SetSelection(1)
	assert.Equal(t, controller.c.Tr.RangeSelectNotSupported, basic.cursorShowsOneCommit().Text)
}
