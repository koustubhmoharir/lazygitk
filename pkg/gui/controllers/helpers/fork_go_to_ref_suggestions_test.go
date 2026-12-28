package helpers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func goToRefFixture(t *testing.T, branches []*models.Branch, remotes []*models.Remote, tags []*models.Tag) *SuggestionsHelper {
	t.Helper()
	ui := &namedCheckoutFakeIGuiCommon{}
	ui.model.Branches = branches
	ui.model.Remotes = remotes
	ui.model.Tags = tags
	c := &HelperCommon{Common: common.NewDummyCommon(), IGuiCommon: ui}
	return NewSuggestionsHelper(c)
}

func TestGoToRefSuggestionsListLocalBranchesThenRemoteBranchesThenTags(t *testing.T) {
	helper := goToRefFixture(t,
		[]*models.Branch{
			{Name: "main", CommitHash: forkTestTipOID},
			{Name: "detached-entry", CommitHash: forkTestTipOID, DetachedHead: true},
			{Name: "feature-a", CommitHash: forkTestOtherOID},
		},
		[]*models.Remote{
			{Name: "origin", Branches: []*models.RemoteBranch{
				{Name: "main", RemoteName: "origin"},
				{Name: "topic", RemoteName: "origin"},
			}},
		},
		[]*models.Tag{{Name: "v1"}},
	)

	values := forkSuggestionValues(helper.GetGoToRefSuggestionsFunc()(""))

	assert.Equal(t, []string{"main", "feature-a", "origin/main", "origin/topic", "v1"}, values)
}

func TestGoToRefSuggestionsListLocalBranchAndRemoteBranchWithSameName(t *testing.T) {
	// The local branch wins the short name, so the remote branch is listed by its full ref.
	helper := goToRefFixture(t,
		[]*models.Branch{{Name: "origin/main", CommitHash: forkTestOtherOID}},
		[]*models.Remote{
			{Name: "origin", Branches: []*models.RemoteBranch{{Name: "main", RemoteName: "origin"}}},
		},
		nil,
	)

	values := forkSuggestionValues(helper.GetGoToRefSuggestionsFunc()(""))

	assert.Equal(t, []string{"origin/main", "refs/remotes/origin/main"}, values)
}

func TestGoToRefSuggestionsListTagAndLocalBranchWithSameName(t *testing.T) {
	// The local branch wins the short name, so the tag is listed by its full ref.
	helper := goToRefFixture(t,
		[]*models.Branch{{Name: "v1", CommitHash: forkTestOtherOID}},
		nil,
		[]*models.Tag{{Name: "v1"}},
	)

	values := forkSuggestionValues(helper.GetGoToRefSuggestionsFunc()(""))

	assert.Equal(t, []string{"v1", "refs/tags/v1"}, values)
}

func TestGoToRefSuggestionsListRemoteBranchAndTagWithSameName(t *testing.T) {
	// Typing origin/topic would be ambiguous between the remote branch and the tag, so
	// both are listed by their full refs.
	helper := goToRefFixture(t,
		nil,
		[]*models.Remote{
			{Name: "origin", Branches: []*models.RemoteBranch{{Name: "topic", RemoteName: "origin"}}},
		},
		[]*models.Tag{{Name: "origin/topic"}},
	)

	values := forkSuggestionValues(helper.GetGoToRefSuggestionsFunc()(""))

	assert.Equal(t, []string{"refs/remotes/origin/topic", "refs/tags/origin/topic"}, values)
}

func TestGoToRefSuggestionsFilterAsTyped(t *testing.T) {
	helper := goToRefFixture(t,
		[]*models.Branch{
			{Name: "main", CommitHash: forkTestTipOID},
			{Name: "feature-a", CommitHash: forkTestOtherOID},
		},
		[]*models.Remote{
			{Name: "origin", Branches: []*models.RemoteBranch{{Name: "topic", RemoteName: "origin"}}},
		},
		[]*models.Tag{{Name: "v1"}},
	)

	values := forkSuggestionValues(helper.GetGoToRefSuggestionsFunc()("topic"))

	assert.Equal(t, []string{"origin/topic"}, values)
}

func TestGoToRefSuggestionsFilterFuzzilyAfterLiteralMatches(t *testing.T) {
	helper := goToRefFixture(t,
		[]*models.Branch{
			{Name: "main", CommitHash: forkTestTipOID},
			{Name: "tpc-literal", CommitHash: forkTestOtherOID},
		},
		[]*models.Remote{
			{Name: "origin", Branches: []*models.RemoteBranch{{Name: "topic", RemoteName: "origin"}}},
		},
		nil,
	)

	values := forkSuggestionValues(helper.GetGoToRefSuggestionsFunc()("tpc"))

	assert.Equal(t, []string{"tpc-literal", "origin/topic"}, values)
}
