package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func assertExplicitActionDefaults(t *testing.T, config *UserConfig) {
	t.Helper()
	assert.False(t, config.Git.AutoFetch)
	assert.False(t, config.Git.AutoRefresh)
	assert.Equal(t, "none", config.Git.AutoForwardBranches)
	assert.False(t, config.Git.AutoStageResolvedConflicts)
	assert.True(t, config.Git.AutoDetectExternalChanges)
	assert.Positive(t, config.Refresher.ExternalChangeCheckInterval)
}

func TestForkDefaultsForPlatform(t *testing.T) {
	assertExplicitActionDefaults(t, GetDefaultConfig())
	for _, platform := range []string{"", "linux", "darwin", "windows"} {
		t.Run(platform, func(t *testing.T) {
			assertExplicitActionDefaults(t, GetDefaultConfigForPlatform(platform))
		})
	}
}

func TestForkDefaultsConfigLoading(t *testing.T) {
	mustSucceed := func(t *testing.T, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, platform := range []string{"linux", "darwin", "windows"} {
		t.Run(platform, func(t *testing.T) {
			t.Setenv("LAZYGIT_KEYBINDING_PLATFORM", platform)
			dir := t.TempDir()
			userPath := filepath.Join(dir, "user.yml")
			repoPath := filepath.Join(dir, "repo.yml")
			userContent := []byte("git:\n  autoFetch: true\n  autoRefresh: true\n  autoForwardBranches: allBranches\n  autoStageResolvedConflicts: true\n  autoDetectExternalChanges: false\n")
			mustSucceed(t, os.WriteFile(userPath, userContent, 0o600))
			files := make([]*ConfigFile, 1, 2)
			files[0] = &ConfigFile{Path: userPath, Policy: ConfigFilePolicyErrorIfMissing}

			// Explicit opt-ins survive both initial loading and GUI config reload.
			for _, initialized := range []bool{false, true} {
				loaded, err := loadUserConfigWithDefaults(files, initialized)
				mustSucceed(t, err)
				assert.True(t, loaded.Git.AutoFetch)
				assert.True(t, loaded.Git.AutoRefresh)
				assert.Equal(t, "allBranches", loaded.Git.AutoForwardBranches)
				assert.True(t, loaded.Git.AutoStageResolvedConflicts)
				assert.False(t, loaded.Git.AutoDetectExternalChanges)
			}

			// Repository configuration retains the last word, including false.
			repoContent := []byte("git:\n  autoFetch: false\n  autoRefresh: false\n  autoForwardBranches: none\n  autoStageResolvedConflicts: false\n  autoDetectExternalChanges: true\n")
			mustSucceed(t, os.WriteFile(repoPath, repoContent, 0o600))
			files = append(files, &ConfigFile{Path: repoPath, Policy: ConfigFilePolicyErrorIfMissing})
			loaded, err := loadUserConfigWithDefaults(files, false)
			mustSucceed(t, err)
			assertExplicitActionDefaults(t, loaded)
			for path, expected := range map[string][]byte{userPath: userContent, repoPath: repoContent} {
				actual, err := os.ReadFile(path)
				mustSucceed(t, err)
				assert.Equal(t, expected, actual)
			}

			// Removing overrides restores defaults rather than retaining old values.
			mustSucceed(t, os.WriteFile(userPath, []byte("{}\n"), 0o600))
			loaded, err = loadUserConfigWithDefaults(files[:1], true)
			mustSucceed(t, err)
			assertExplicitActionDefaults(t, loaded)
		})
	}
}

// The palette option was removed. A config file that still sets it must load.
func TestRetiredCommandPaletteOrderKeyIsIgnored(t *testing.T) {
	dir := t.TempDir()
	userPath := filepath.Join(dir, "user.yml")
	content := []byte("gui:\n  commandPaletteOrder: static\n  showIcons: true\n")
	if err := os.WriteFile(userPath, content, 0o600); err != nil {
		t.Fatal(err)
	}
	files := []*ConfigFile{{Path: userPath, Policy: ConfigFilePolicyErrorIfMissing}}

	loaded, err := loadUserConfigWithDefaults(files, false)
	if err != nil {
		t.Fatalf("loading a config with the retired key failed: %v", err)
	}
	assert.True(t, loaded.Gui.ShowIcons)
}

func TestForkTabAndBlockDefaultKeys(t *testing.T) {
	universal := GetDefaultConfig().Keybinding.Universal
	assert.Equal(t, Keybinding{"<backtab>"}, universal.PrevBlock)
	assert.Equal(t, Keybinding{"<tab>"}, universal.NextBlock)
	// The first key of each is the one the integration harness presses (keys.Universal.NextTab[0]).
	assert.Equal(t, Keybinding{"h", "<c-pgup>"}, universal.PrevTab)
	assert.Equal(t, Keybinding{"l", "<c-pgdown>"}, universal.NextTab)

	// Every default label parses to a key, and that key survives its own label.
	for _, labels := range []Keybinding{universal.PrevBlock, universal.NextBlock, universal.PrevTab, universal.NextTab} {
		for _, label := range labels {
			key, ok := KeyFromLabel(label)
			assert.True(t, ok, label)
			again, ok := KeyFromLabel(LabelForKey(key))
			assert.True(t, ok, label)
			assert.True(t, again.Equals(key), "%s does not round-trip", label)
		}
	}
}

// A config written before useLegacyConflictResolver was removed still loads,
// and its other settings still apply.
func TestRemovedLegacyConflictResolverKeyIsIgnored(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user.yml")
	content := []byte("git:\n  useLegacyConflictResolver: true\n  autoFetch: true\n")
	assert.NoError(t, os.WriteFile(path, content, 0o600))
	files := []*ConfigFile{{Path: path, Policy: ConfigFilePolicyErrorIfMissing}}
	loaded, err := loadUserConfigWithDefaults(files, false)
	assert.NoError(t, err)
	assert.True(t, loaded.Git.AutoFetch)
}
