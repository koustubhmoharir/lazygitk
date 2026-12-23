package config

// applyForkDefaults keeps fork policy separate from upstream's default table.
// It must run before loading user or repository config, never after: these
// defaults make mutations explicit, but are not enforced prohibitions.
func applyForkDefaults(config *UserConfig) *UserConfig {
	config.Git.AutoFetch = false
	config.Git.AutoRefresh = false
	config.Git.AutoForwardBranches = "none"
	config.Git.AutoStageResolvedConflicts = false
	// Stash apply and pop keep the user in the Stash pane; users may still set these to true.
	config.Gui.SwitchToFilesAfterStashPop = false
	config.Gui.SwitchToFilesAfterStashApply = false
	// Include all refs in the history by default, while preserving config overrides.
	config.Git.Log.ShowWholeGraph = true
	applyForkEditorDefaults(config)
	// Search result navigation must not consume normal pane command letters.
	config.Keybinding.Universal.NextMatch = Keybinding{"<f3>"}
	config.Keybinding.Universal.PrevMatch = Keybinding{"<shift+f3>"}
	// Tab and Shift+Tab move between the side panes; h and l move between their tabs (Guide.md).
	config.Keybinding.Universal.PrevBlock = Keybinding{"<backtab>"}
	config.Keybinding.Universal.NextBlock = Keybinding{"<tab>"}
	config.Keybinding.Universal.PrevBlockAlt = nil
	config.Keybinding.Universal.NextBlockAlt = nil
	config.Keybinding.Universal.PrevBlockAlt2 = nil
	config.Keybinding.Universal.NextBlockAlt2 = nil
	// The first key of each is the one the integration harness presses (keys.Universal.NextTab[0]).
	config.Keybinding.Universal.PrevTab = Keybinding{"h", "<c-pgup>"}
	config.Keybinding.Universal.NextTab = Keybinding{"l", "<c-pgdown>"}
	// Legacy single-key comparison fields remain available for explicit config
	// compatibility. Normal defaults are compiled from semantic command paths.
	config.Keybinding.Universal.DiffWithWorkingTree = Keybinding{"w", "W"}
	config.Keybinding.Universal.DiffWithPreviousCommit = Keybinding{"v", "V"}
	config.Keybinding.Universal.DiffWithWorkingFile = nil
	config.Keybinding.Universal.NewWorktree = nil
	config.Keybinding.Universal.DiffingMenu = nil
	config.Keybinding.Universal.DiffingMenuAlt = nil
	config.Keybinding.Universal.ToggleRangeSelect = nil
	config.Keybinding.Files.CommitChangesWithoutHook = nil
	config.Keybinding.Commits.PasteCommits = nil
	// The Catppuccin palette in fork_theme_palette.go supplies these fields' defaults
	// per background, so gui.theme must leave them empty for it to apply.
	config.Gui.Theme.ActiveBorderColor = nil
	config.Gui.Theme.InactiveBorderColor = nil
	config.Gui.Theme.OptionsTextColor = nil
	config.Gui.Theme.CherryPickedCommitBgColor = nil
	config.Gui.Theme.CherryPickedCommitFgColor = nil
	config.Gui.Theme.MarkedBaseCommitBgColor = nil
	config.Gui.Theme.MarkedBaseCommitFgColor = nil
	config.Gui.Theme.UnstagedChangesColor = nil
	config.Gui.Theme.DefaultFgColor = nil
	config.Gui.Theme.SelectedLineBgColor = nil
	return config
}
