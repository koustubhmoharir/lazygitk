package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func TestNoPullRequestTextNamesTheBranchWhenKnown(t *testing.T) {
	host := NewHostHelper(&HelperCommon{Common: common.NewDummyCommon()})

	assert.Equal(t, "No pull request was found for feature.", host.NoPullRequestText("feature"))
	assert.Equal(t, "No pull request was found for this branch.", host.NoPullRequestText(""))
}
