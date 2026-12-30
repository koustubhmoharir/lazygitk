package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

// The refspec review lists the refspecs and says what the fetch does to local
// branches. A refspec with a leading + is stated separately, because it may
// overwrite local commits.
func TestForkFetchRefspecPromptVariants(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	plain := git_commands.FetchRefspecRisk{Remote: "origin", Refspec: "refs/heads/*:refs/heads/*"}
	forced := git_commands.FetchRefspecRisk{Remote: "upstream", Refspec: "+refs/heads/*:refs/heads/*"}
	const intro = "Fetching will also change your local branches, because these remotes have refspecs that write to them:"
	for _, tc := range []struct {
		name  string
		risks []git_commands.FetchRefspecRisk
		want  string
	}{
		{
			"fast-forward only",
			[]git_commands.FetchRefspecRisk{plain},
			intro + "\n\n- origin: refs/heads/*:refs/heads/*\n\n" +
				"Git will fast-forward these local branches to the remote branches.\n\nFetch anyway?",
		},
		{
			"forced only",
			[]git_commands.FetchRefspecRisk{forced},
			intro + "\n\n- upstream: +refs/heads/*:refs/heads/*\n\n" +
				"Git will set each of these local branches to the commit of the remote branch. Local commits that are not on the remote will be removed from the branch, but can still be found in the reflog.\n\nFetch anyway?",
		},
		{
			"both",
			[]git_commands.FetchRefspecRisk{plain, forced},
			intro + "\n\n- origin: refs/heads/*:refs/heads/*\n- upstream: +refs/heads/*:refs/heads/*\n\n" +
				"Git will fast-forward these local branches to the remote branches. Where the refspec starts with +, it will set the branch to the commit of the remote branch even if that is no fast-forward: local commits that are not on the remote will be removed from the branch, but can still be found in the reflog.\n\nFetch anyway?",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, promptmark.Strip(forkFetchRefspecPrompt(tr, tc.risks)))
		})
	}
}
