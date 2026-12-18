package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

// setForkLookPath makes delta appear on PATH or not for one test, and counts
// the lookups so that the caching can be checked.
func setForkLookPath(t *testing.T, deltaFound bool) *int {
	t.Helper()
	calls := 0
	original := forkLookPath
	forkLookPath = func(file string) (string, error) {
		calls++
		if file == "delta" && deltaFound {
			return "/usr/bin/delta", nil
		}
		return "", errors.New("not found")
	}
	t.Cleanup(func() { forkLookPath = original })
	return &calls
}

func newForkDiffRendererTestManager(config *UserConfig) *DiffRendererConfigManager {
	return NewDiffRendererConfigManager(func() *UserConfig { return config })
}

func loadForkDiffRendererConfig(t *testing.T, content string) *UserConfig {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadUserConfigWithDefaults([]*ConfigFile{{Path: path, Policy: ConfigFilePolicyErrorIfMissing}}, false)
	if err != nil {
		t.Fatal(err)
	}
	return loaded
}

func TestForkDefaultDiffRenderersWhenDeltaIsFound(t *testing.T) {
	setForkLookPath(t, true)
	config := GetDefaultConfig()
	manager := newForkDiffRendererTestManager(config)
	tr := &i18n.TranslationSet{DefaultDiffRendererName: "(default)", ForkTranslationSet: i18n.ForkTranslationSet{BuiltinDiffRendererName: "built-in"}}

	// The built-in view starts, and its command answers for folders and whole commits with delta.
	current, total := manager.CurrentDiffRendererIndex()
	assert.Equal(t, 0, current)
	assert.Equal(t, 3, total)
	assert.False(t, manager.DefaultDiffRendererFellBack())
	assert.True(t, manager.IsBuiltinSelected())
	assert.Equal(t, "built-in", manager.CurrentDiffRendererName(tr))
	assert.Equal(t, DiffRendererType_StdinFilter, manager.GetDiffRendererType())
	command, err := manager.GetStdinFilterCommand(DiffRendererValues{Width: 80, LightBackground: true})
	assert.NoError(t, err)
	assert.Equal(t, "delta --light --paging=never --tabs=4"+forkDeltaArgs(true, false), command)
	assert.Equal(t, "always", manager.GetColorArg())

	manager.CycleDiffRenderers()
	assert.Equal(t, DiffRendererType_StdinFilter, manager.GetDiffRendererType())
	assert.Equal(t, "delta", manager.CurrentDiffRendererName(tr))
	current, total = manager.CurrentDiffRendererIndex()
	assert.Equal(t, 1, current)
	assert.Equal(t, 3, total)

	manager.CycleDiffRenderers()
	assert.Equal(t, DiffRendererType_RawGit, manager.GetDiffRendererType())
	assert.Equal(t, "default", manager.CurrentDiffRendererName(tr))
	current, total = manager.CurrentDiffRendererIndex()
	assert.Equal(t, 2, current)
	assert.Equal(t, 3, total)
}

func TestForkDefaultDiffRenderersWhenDeltaIsNotFound(t *testing.T) {
	setForkLookPath(t, false)
	manager := newForkDiffRendererTestManager(GetDefaultConfig())
	tr := &i18n.TranslationSet{DefaultDiffRendererName: "(default)", ForkTranslationSet: i18n.ForkTranslationSet{BuiltinDiffRendererName: "built-in"}}

	current, total := manager.CurrentDiffRendererIndex()
	assert.Equal(t, 0, current)
	assert.Equal(t, 2, total)
	assert.True(t, manager.DefaultDiffRendererFellBack())
	assert.True(t, manager.IsBuiltinSelected())
	// Folders and whole commits are shown by git's own diff, which the notice says.
	assert.Equal(t, DiffRendererType_RawGit, manager.GetDiffRendererType())

	// Cycling reaches git's own diff, and wraps round to the built-in view.
	manager.CycleDiffRenderers()
	assert.Equal(t, "default", manager.CurrentDiffRendererName(tr))
	current, total = manager.CurrentDiffRendererIndex()
	assert.Equal(t, 1, current)
	assert.Equal(t, 2, total)
	manager.CycleDiffRenderers()
	assert.True(t, manager.IsBuiltinSelected())
	current, total = manager.CurrentDiffRendererIndex()
	assert.Equal(t, 0, current)
	assert.Equal(t, 2, total)
}

func TestForkDefaultDiffRendererLookPathIsCached(t *testing.T) {
	calls := setForkLookPath(t, false)
	manager := newForkDiffRendererTestManager(GetDefaultConfig())

	for range 5 {
		manager.CurrentDiffRendererIndex()
		manager.DefaultDiffRendererFellBack()
		manager.CycleDiffRenderers()
	}
	assert.Equal(t, 1, *calls)
}

func TestUserDiffRenderersAreNeverFiltered(t *testing.T) {
	setForkLookPath(t, false)
	loaded := loadForkDiffRendererConfig(t, `git:
  diffRenderers:
    - command: delta --paging=never
    - type: rawGit
      name: plain
`)
	manager := newForkDiffRendererTestManager(loaded)

	assert.Len(t, loaded.Git.DiffRenderers, 2)
	current, total := manager.CurrentDiffRendererIndex()
	assert.Equal(t, 0, current)
	assert.Equal(t, 2, total)
	assert.False(t, manager.DefaultDiffRendererFellBack())
	assert.Equal(t, DiffRendererType_StdinFilter, manager.GetDiffRendererType())
	assert.Equal(t, "delta", manager.CurrentDiffRendererName(&i18n.TranslationSet{}))
}

func TestUserDiffRenderersReplaceForkDefaultsWhenLoaded(t *testing.T) {
	setForkLookPath(t, true)
	loaded := loadForkDiffRendererConfig(t, `git:
  diffRenderers:
    - type: rawGit
`)
	assert.Len(t, loaded.Git.DiffRenderers, 1)
	manager := newForkDiffRendererTestManager(loaded)
	_, total := manager.CurrentDiffRendererIndex()
	assert.Equal(t, 1, total)
	assert.Equal(t, DiffRendererType_RawGit, manager.GetDiffRendererType())
}

func TestUnsetDiffRenderersGetTheForkDefault(t *testing.T) {
	setForkLookPath(t, true)
	loaded := loadForkDiffRendererConfig(t, "gui:\n  showRandomTip: false\n")
	assert.Empty(t, loaded.Git.DiffRenderers)
	manager := newForkDiffRendererTestManager(loaded)

	_, total := manager.CurrentDiffRendererIndex()
	assert.Equal(t, 3, total)
	assert.Equal(t, DiffRendererType_StdinFilter, manager.GetDiffRendererType())
}

func TestExplicitEmptyDiffRenderersBehaveLikeUnset(t *testing.T) {
	for _, deltaFound := range []bool{true, false} {
		setForkLookPath(t, deltaFound)
		unset := newForkDiffRendererTestManager(loadForkDiffRendererConfig(t, "gui:\n  showRandomTip: false\n"))
		explicit := newForkDiffRendererTestManager(loadForkDiffRendererConfig(t, "git:\n  diffRenderers: []\n"))
		tr := &i18n.TranslationSet{DefaultDiffRendererName: "(default)"}

		for _, manager := range []*DiffRendererConfigManager{unset, explicit} {
			assert.Equal(t, deltaFound, !manager.DefaultDiffRendererFellBack())
			assert.Equal(t, deltaFound, manager.GetDiffRendererType() == DiffRendererType_StdinFilter)
		}
		_, unsetTotal := unset.CurrentDiffRendererIndex()
		_, explicitTotal := explicit.CurrentDiffRendererIndex()
		assert.Equal(t, unsetTotal, explicitTotal)
		assert.Equal(t, unset.CurrentDiffRendererName(tr), explicit.CurrentDiffRendererName(tr))
	}
}

func TestDiffRendererCyclingNeverSeesAnEmptyList(t *testing.T) {
	setForkLookPath(t, false)
	manager := newForkDiffRendererTestManager(loadForkDiffRendererConfig(t, "git:\n  diffRenderers: []\n"))
	// Each of these would panic with a zero-length list.
	manager.CycleDiffRenderers()
	manager.CycleDiffRenderersBackward()
	assert.Equal(t, DiffRendererType_RawGit, manager.GetDiffRendererType())
	_, err := manager.GetStdinFilterCommand(DiffRendererValues{})
	assert.NoError(t, err)
}

// forkDeltaArgs is what the default delta command passes when the git config
// sets none of its settings.
func forkDeltaArgs(lightBackground bool, trueColor bool) string {
	args := ""
	if trueColor {
		args += ` --true-color="always"`
	}
	args += forkDeltaBlueArgs(lo.Ternary(lightBackground, "#1e66f5", "#89b4fa"))
	if trueColor && !lightBackground {
		args += ` --plus-style="syntax #0a300c"` +
			` --plus-emph-style="syntax #104a14"` +
			` --plus-empty-line-marker-style="normal #104a14"` +
			` --minus-style="normal #4a1218"` +
			` --minus-emph-style="normal #6e1e28"` +
			` --minus-empty-line-marker-style="normal #6e1e28"`
	}
	return args
}

func forkDeltaBlueArgs(blue string) string {
	return ` --file-style="` + blue + `"` +
		` --file-decoration-style="` + blue + ` ul"` +
		` --hunk-header-file-style="` + blue + `"` +
		` --hunk-header-line-number-style="` + blue + `"` +
		` --hunk-header-decoration-style="` + blue + ` box"` +
		` --line-numbers-left-style="` + blue + `"` +
		` --line-numbers-right-style="` + blue + `"`
}

func TestForkDeltaCommandFollowsThePalette(t *testing.T) {
	setForkLookPath(t, true)
	manager := newForkDiffRendererTestManager(GetDefaultConfig())

	for _, lightBackground := range []bool{false, true} {
		for _, trueColor := range []bool{false, true} {
			command, err := manager.GetStdinFilterCommand(DiffRendererValues{
				Width: 80, LightBackground: lightBackground, TrueColor: trueColor,
			})
			assert.NoError(t, err)
			assert.Equal(t, "delta --"+lo.Ternary(lightBackground, "light", "dark")+" --paging=never --tabs=4"+
				forkDeltaArgs(lightBackground, trueColor), command)
		}
	}
}

func TestForkDeltaCommandLeavesSettingsOfTheGitConfigToDelta(t *testing.T) {
	setForkLookPath(t, true)
	manager := newForkDiffRendererTestManager(GetDefaultConfig())
	// Keys of the main section and of a feature both count, in any case.
	manager.SetForkGitDeltaConfig(func() string {
		return "delta.side-by-side true\n" +
			"delta.true-color never\n" +
			"delta.file-style red\n" +
			"delta.mytheme.Hunk-Header-Decoration-Style green box\n" +
			"delta.line-numbers-left-style\n" +
			"delta.plus-style syntax #003800\n" +
			"delta.mytheme.minus-emph-style normal #901011"
	})

	command, err := manager.GetStdinFilterCommand(DiffRendererValues{Width: 80, TrueColor: true})
	assert.NoError(t, err)
	assert.Equal(t, "delta --dark --paging=never --tabs=4"+
		` --file-decoration-style="#89b4fa ul"`+
		` --hunk-header-file-style="#89b4fa"`+
		` --hunk-header-line-number-style="#89b4fa"`+
		` --line-numbers-right-style="#89b4fa"`+
		` --plus-emph-style="syntax #104a14"`+
		` --plus-empty-line-marker-style="normal #104a14"`+
		` --minus-style="normal #4a1218"`+
		` --minus-empty-line-marker-style="normal #6e1e28"`, command)
}

func TestBuiltinDiffRendererFallsBackToTheFirstOtherRenderer(t *testing.T) {
	setForkLookPath(t, true)
	manager := newForkDiffRendererTestManager(GetDefaultConfig())
	tr := &i18n.TranslationSet{DefaultDiffRendererName: "(default)", ForkTranslationSet: i18n.ForkTranslationSet{BuiltinDiffRendererName: "built-in"}}

	// The built-in view is the first of the three, and it is the one that starts.
	assert.True(t, manager.IsBuiltinSelected())
	current, total := manager.CurrentDiffRendererIndex()
	assert.Equal(t, 0, current)
	assert.Equal(t, 3, total)
	assert.Equal(t, "built-in", manager.CurrentDiffRendererName(tr))

	// Its command answers for the first entry that is not the built-in view.
	assert.Equal(t, DiffRendererType_StdinFilter, manager.GetDiffRendererType())
	command, err := manager.GetStdinFilterCommand(DiffRendererValues{Width: 80})
	assert.NoError(t, err)
	assert.Equal(t, "delta --dark --paging=never --tabs=4"+forkDeltaArgs(false, false), command)
}

func TestBuiltinDiffRendererFallsBackToGitsOwnDiffWhenNoOtherRendererIsLeft(t *testing.T) {
	loaded := loadForkDiffRendererConfig(t, `git:
  diffRenderers:
    - type: builtin
    - type: rawGit
      args: ["--stat"]
`)
	manager := newForkDiffRendererTestManager(loaded)
	tr := &i18n.TranslationSet{DefaultDiffRendererName: "(default)", ForkTranslationSet: i18n.ForkTranslationSet{BuiltinDiffRendererName: "built-in"}}

	assert.True(t, manager.IsBuiltinSelected())
	assert.Equal(t, "built-in", manager.CurrentDiffRendererName(tr))
	// The first entry is the built-in view, so its fallback is the git diff that follows it.
	assert.Equal(t, DiffRendererType_RawGit, manager.GetDiffRendererType())
	assert.Equal(t, []string{"--stat"}, manager.GetRawGitArgs())

	loaded = loadForkDiffRendererConfig(t, `git:
  diffRenderers:
    - type: builtin
`)
	manager = newForkDiffRendererTestManager(loaded)
	assert.Equal(t, DiffRendererType_RawGit, manager.GetDiffRendererType())
	assert.Empty(t, manager.GetRawGitArgs())
	assert.Equal(t, "built-in", manager.CurrentDiffRendererName(tr))
}

func TestBuiltinDiffRendererNameCanBeConfigured(t *testing.T) {
	loaded := loadForkDiffRendererConfig(t, `git:
  diffRenderers:
    - type: rawGit
    - type: builtin
      name: highlighted
`)
	manager := newForkDiffRendererTestManager(loaded)
	manager.CycleDiffRenderers()

	assert.Equal(t, "highlighted", manager.CurrentDiffRendererName(&i18n.TranslationSet{ForkTranslationSet: i18n.ForkTranslationSet{BuiltinDiffRendererName: "built-in"}}))
}

func TestWholeFileSwitchIsKeptForTheSession(t *testing.T) {
	setForkLookPath(t, false)
	manager := newForkDiffRendererTestManager(GetDefaultConfig())

	assert.False(t, manager.ShowsWholeFile())
	manager.ToggleWholeFile()
	assert.True(t, manager.ShowsWholeFile())

	// Cycling to another renderer and back to the built-in view keeps the choice.
	manager.CycleDiffRenderers()
	assert.False(t, manager.IsBuiltinSelected())
	assert.True(t, manager.ShowsWholeFile())
	manager.CycleDiffRenderers()
	assert.True(t, manager.IsBuiltinSelected())
	assert.True(t, manager.ShowsWholeFile())
}

func TestDiffLayoutCyclesThroughAutomaticSideBySideAndInline(t *testing.T) {
	setForkLookPath(t, false)
	manager := newForkDiffRendererTestManager(GetDefaultConfig())

	assert.Equal(t, DiffLayoutAutomatic, manager.Layout())
	manager.CycleLayout()
	assert.Equal(t, DiffLayoutSideBySide, manager.Layout())
	manager.CycleLayout()
	assert.Equal(t, DiffLayoutInline, manager.Layout())
	manager.CycleLayout()
	assert.Equal(t, DiffLayoutAutomatic, manager.Layout())

	// The layout is kept whichever renderer is current, as the whole-file choice is.
	manager.CycleLayout()
	manager.CycleDiffRenderers()
	manager.CycleDiffRenderers()
	assert.Equal(t, DiffLayoutSideBySide, manager.Layout())
}

func TestBuiltinDiffRendererValidation(t *testing.T) {
	for _, content := range []string{
		"git:\n  diffRenderers:\n    - type: builtin\n      command: cat\n",
		"git:\n  diffRenderers:\n    - type: builtin\n      args: [\"--stat\"]\n",
	} {
		path := filepath.Join(t.TempDir(), "config.yml")
		assert.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		_, err := loadUserConfigWithDefaults([]*ConfigFile{{Path: path, Policy: ConfigFilePolicyErrorIfMissing}}, false)
		assert.Error(t, err, content)
	}
	loaded := loadForkDiffRendererConfig(t, "git:\n  diffRenderers:\n    - type: builtin\n")
	assert.Equal(t, DiffRendererType_Builtin, loaded.Git.DiffRenderers[0].getType())
}
