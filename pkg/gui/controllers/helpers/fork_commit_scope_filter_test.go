package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/modes/filtering"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

// scopeLabelGui gives the mode helper the modes and the model that a scope label reads.
type scopeLabelGui struct {
	types.IGuiCommon
	modes types.Modes
	model types.Model
}

func (self *scopeLabelGui) Modes() *types.Modes { return &self.modes }
func (self *scopeLabelGui) Model() *types.Model { return &self.model }

func TestCommitScopeDescriptionCounts(t *testing.T) {
	gui := &scopeLabelGui{}
	helper := &ModeHelper{c: &HelperCommon{Common: common.NewDummyCommon(), IGuiCommon: gui}}

	tests := []struct {
		name     string
		scope    filtering.CommitScope
		expected string
	}{
		{"one commit and its ancestors", filtering.CommitScope{Hashes: []string{"aaa"}}, "Showing 1 commit and its ancestors"},
		{"two commits and their ancestors", filtering.CommitScope{Hashes: []string{"aaa", "bbb"}}, "Showing 2 commits and their ancestors"},
		{"one commit and its descendants", filtering.CommitScope{Hashes: []string{"aaa"}, Descendants: true}, "Showing 1 commit and its descendants"},
		{"two commits and their descendants", filtering.CommitScope{Hashes: []string{"aaa", "bbb"}, Descendants: true}, "Showing 2 commits and their descendants"},
		{"a local branch with no tracking branch", filtering.CommitScope{Ref: "refs/heads/main"}, "Showing main, without a tracking branch"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gui.modes.Filtering = filtering.New("", "")
			gui.modes.Filtering.SetCommitScope(tt.scope)
			assert.Equal(t, tt.expected, helper.commitScopeDescription(false))
		})
	}
}

func TestHeadDetached(t *testing.T) {
	assert.False(t, headDetached([]*models.Branch{{Name: "main", Head: true}}))
	assert.True(t, headDetached([]*models.Branch{{Name: "abc1234", Head: true, DetachedHead: true}}))
}
