package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func TestBranchScopeDisabledReason(t *testing.T) {
	tr := common.NewDummyCommon().Tr

	reason := branchScopeDisabledReason(tr, &models.Branch{Name: "abc1234", DetachedHead: true})
	if assert.NotNil(t, reason) {
		assert.Equal(t, "HEAD is detached, so there is no branch to show.", reason.Text)
		assert.Equal(t, tr.RefScopeDetachedHead, reason.Text)
	}
	assert.Nil(t, branchScopeDisabledReason(tr, &models.Branch{Name: "main"}))
}
