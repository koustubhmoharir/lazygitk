package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ClickToFocus = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Click in the status side panel to activate it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    func(shell *Shell) {},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().Focus()
		t.Views().Main().Lines(
			Contains("No changed files"),
		)

		t.Views().Status().Click(0, 0)
		t.Views().Status().IsFocused()
		// Fork: the page about this fork, with the keys taken from the bindings.
		t.Views().Main().ContainsLines(
			Contains("lazygitk "),
			Equals("lazygitk is a fork of lazygit, the original program by Jesse Duffield: https://github.com/jesseduffield/lazygit"),
			Equals("Donate to Jesse Duffield: https://github.com/sponsors/jesseduffield"),
			Equals(""),
			Equals("Repositories   s r   recent repositories"),
			Equals("               s n   open a repository by path"),
			Equals("Find your way  ?     every command, with its keys"),
			Equals("               1-5   side panes, 0 for the main view"),
			Equals("               h l   previous, next tab of a side pane"),
			Equals("               Enter goes in, Escape goes back"),
			Equals("               = -   enlarge or shrink the pane"),
			Equals("               The mouse works too: click to select,"),
			Equals("               right-click for a menu, and click the"),
			Equals("               keys in the bottom bar to run them"),
			Equals("Everyday       f     fetch      u    update      p  push"),
			Equals("               c     commit (in Files)"),
			Equals("Compare        n d   directories"),
			Equals("               n f   files      n s  typed text"),
			Equals(""),
			Equals("Guide          https://github.com/koustubhmoharir/lazygitk/blob/master/docs-master/fork/Guide.md"),
		)
	},
})
