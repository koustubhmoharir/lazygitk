package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SyntaxLanguageWithoutRepository = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "t d l in a comparison of two files outside a repository colours them as the language chosen, and writes no file",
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
		shell.CreateFile("left.qzx", "old\n")
		shell.CreateFile("right.qzx", syntaxGroovySource)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openFilePrompts(t)
		t.ExpectPopup().Prompt().Title(Equals("Left file path:")).Type("left.qzx").Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Right file path:")).Type("right.qzx").Confirm()
		t.Views().DiffEditor().IsFocused().PressEscape()

		t.Views().Main().IsFocused().DoesNotContainColoredText(syntaxKeyword, "return")
		pressEditPath(t, t.Views().Main(), "t", "d", "l")
		t.ExpectPopup().Menu().
			Title(Equals("Language for .qzx files (now plain text)")).
			Filter("Groovy").
			Confirm()
		t.ExpectToast(Equals(".qzx files are now coloured as Groovy."))
		t.Views().Main().IsFocused().ContainsColoredText(syntaxKeyword, "return")

		t.FileSystem().PathNotPresent("../plain/LAZYGITK_SYNTAX_LANGUAGES")
	},
})
