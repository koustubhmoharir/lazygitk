package filter_by_message

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var CombineWithPath = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A message filter combines with path and author, and a commit scope replaces all of them",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
	},
	SetupRepo: func(shell *Shell) {
		files := []struct {
			author, email, file, message string
		}{
			{"Ann", "ann@email.com", "src/a.go", "retry in a.go"},
			{"Ben", "ben@email.com", "src/a.go", "retry in a.go again"},
			{"Ann", "ann@email.com", "docs.md", "retry in docs"},
			{"Ann", "ann@email.com", "src/a.go", "other a.go change"},
		}
		for i, commit := range files {
			shell.SetAuthor(commit.author, commit.email)
			shell.CreateFileAndAdd(commit.file, fmt.Sprintf("version %d\n", i))
			shell.RunCommandWithEnv([]string{"git", "commit", "-m", commit.message}, []string{
				fmt.Sprintf("GIT_AUTHOR_DATE=2021-01-%02dT10:00:00", i+1),
				fmt.Sprintf("GIT_COMMITTER_DATE=2021-01-%02dT10:00:00", i+1),
			})
		}
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		commits := t.Views().Commits().Focus()

		commits.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"p"})
		t.ExpectPopup().Prompt().
			Title(Equals("File or directory to filter by:")).
			Clear().
			Type("src/a.go").
			Confirm()

		commits.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"u"})
		t.ExpectPopup().Prompt().
			Title(Equals("Author to filter by (part of the name or email):")).
			Clear().
			Type("Ann").
			SuggestionLines(Equals("Ann <ann@email.com>")).
			ConfirmFirstSuggestion()

		commits.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"m"})
		t.ExpectPopup().Prompt().
			Title(Equals("Text to find in commit messages:")).
			Clear().
			Type("RETRY").
			Confirm()

		commits.
			IsFocused().
			Lines(
				Contains("retry in a.go"),
			)

		t.Views().Information().Content(Contains("Message: RETRY · Path: src/a.go · Author: Ann <ann@email.com>"))

		// A commit scope replaces the message, the path and the author: the descendants of the
		// first commit are all four commits, and not only the one that matched.
		commits.
			NavigateToLine(Contains("retry in a.go")).
			Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"d"})

		commits.
			IsFocused().
			Lines(
				Contains("other a.go change"),
				Contains("retry in docs"),
				Contains("retry in a.go again"),
				Contains("retry in a.go"),
			)

		t.Views().Information().Content(DoesNotContain("Message:"))
	},
})
