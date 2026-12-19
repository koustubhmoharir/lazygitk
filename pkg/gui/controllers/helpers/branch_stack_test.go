package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// The members come from Git (see git_commands.InspectBranchStack), which decides which
// branches are stacked. The helper only keeps the members that are loaded, in Git's order.
func TestBranchesBelowInStack(t *testing.T) {
	member := func(name string) git_commands.BranchStackMember {
		return git_commands.BranchStackMember{Name: name}
	}
	branch := func(name string) *models.Branch {
		return &models.Branch{Name: name}
	}

	scenarios := []struct {
		testName string
		members  []git_commands.BranchStackMember
		branches []*models.Branch
		expected []string
	}{
		{
			testName: "members keep Git's order, closest to the current branch first",
			members:  []git_commands.BranchStackMember{member("second"), member("first")},
			branches: []*models.Branch{branch("current"), branch("first"), branch("second")},
			expected: []string{"second", "first"},
		},
		{
			testName: "members that are not loaded are left out",
			members:  []git_commands.BranchStackMember{member("first"), member("unloaded")},
			branches: []*models.Branch{branch("current"), branch("first")},
			expected: []string{"first"},
		},
		{
			testName: "no members",
			members:  nil,
			branches: []*models.Branch{branch("current"), branch("first")},
			expected: []string{},
		},
	}

	for _, s := range scenarios {
		t.Run(s.testName, func(t *testing.T) {
			result := BranchesBelowInStack(s.members, s.branches)
			names := lo.Map(result, func(b *models.Branch, _ int) string { return b.Name })
			assert.Equal(t, s.expected, names)
		})
	}
}
