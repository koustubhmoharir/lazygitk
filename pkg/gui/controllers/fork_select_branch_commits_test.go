package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	guicontext "github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/stretchr/testify/assert"
)

// The list of a collapsed row's commits is only a part of a branch.
func TestSelectBranchCommitsIsUnavailableInARowsCommits(t *testing.T) {
	controller, _ := collapsedRowFixture(t)
	view := &guicontext.SubCommitsContext{SubCommitsViewModel: &guicontext.SubCommitsViewModel{
		ListViewModel: guicontext.NewListViewModel(func() []*models.Commit { return nil }),
	}}
	basic := &BasicCommitsController{c: controller.c, context: view}
	branch := &models.Branch{Name: "main"}

	view.SetRange(branch, "0123")
	assert.Equal(t, common.NewDummyCommon().Tr.SelectBranchCommitsNotInRow, basic.canSelectCommitsOfCurrentBranch().Text)
	view.SetRange(branch, "")
	assert.Nil(t, basic.canSelectCommitsOfCurrentBranch())
}
