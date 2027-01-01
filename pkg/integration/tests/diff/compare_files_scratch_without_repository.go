package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CompareFilesScratchWithoutRepository = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "n s works from the empty workspace: leaving asks about typed text and saves it under a name relative to the launch directory",
	ExtraCmdArgs: []string{},
	// Test directories are inside lazygitk's own checkout, which git must not find.
	ExtraEnvVars: map[string]string{"GIT_CEILING_DIRECTORIES": "{{actualPath}}"},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		setupCompareFilesConfig(cfg)
		cfg.GetUserConfig().NotARepository = "skip"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("../plain")
		shell.Chdir("../plain")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Main().Content(Contains("Compare typed text"))
		openScratch(t)
		typeInEditor(t, "typed")
		t.Views().DiffEditor().PressEscape()
		t.Views().Main().IsFocused().PressEscape()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to Untitled right?")).
			Select(Contains("→ Save")).
			Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Save Untitled right as")).Type("typed.txt").Confirm()
		t.Views().Status().IsFocused().IsVisible()
		t.Views().Main().Content(Contains("Compare typed text"))
		t.FileSystem().FileContent("../plain/typed.txt", Equals("typed"))

		openScratch(t)
		t.Views().DiffEditor().Content(DoesNotContain("typed")).PressEscape()
		t.Views().Main().IsFocused().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of Untitled left with Untitled right.")).Confirm()
		t.Views().Status().IsFocused()
	},
})
