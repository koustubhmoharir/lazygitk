package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateMessages(t *testing.T) {
	scenarios := []struct {
		name     string
		change   func(*UserConfig)
		expected string
	}{
		{
			name:     "enum",
			change:   func(c *UserConfig) { c.Gui.StatusPanelView = "bogus" },
			expected: "gui.statusPanelView is bogus. It must be one of: dashboard, allBranchesLog.",
		},
		{
			name:     "side panel without tabs",
			change:   func(c *UserConfig) { c.Gui.SidePanels = []SidePanel{{"files"}, {"branches"}, {"commits"}, {}} },
			expected: "gui.sidePanels has a panel without tabs.",
		},
		{
			name:     "unknown side panel",
			change:   func(c *UserConfig) { c.Gui.SidePanels = []SidePanel{{"files"}, {"branches"}, {"commits"}, {"bogus"}} },
			expected: "gui.sidePanels has an unknown panel bogus. It must be one of: " + strings.Join(ValidSidePanelTabs, ", ") + ".",
		},
		{
			name:     "side panel repeated",
			change:   func(c *UserConfig) { c.Gui.SidePanels = []SidePanel{{"files", "files"}, {"branches"}, {"commits"}} },
			expected: "gui.sidePanels lists files more than once.",
		},
		{
			name:     "no side panels",
			change:   func(c *UserConfig) { c.Gui.SidePanels = []SidePanel{} },
			expected: "gui.sidePanels is empty.",
		},
		{
			name:     "required side panel missing",
			change:   func(c *UserConfig) { c.Gui.SidePanels = []SidePanel{{"branches"}, {"commits"}} },
			expected: "gui.sidePanels must include files.",
		},
		{
			name:     "no spinner frames",
			change:   func(c *UserConfig) { c.Gui.Spinner.Frames = nil },
			expected: "gui.spinner.frames is empty.",
		},
		{
			name:     "spinner frames of different widths",
			change:   func(c *UserConfig) { c.Gui.Spinner.Frames = []string{"a", "bb"} },
			expected: "The frames in gui.spinner.frames must all have the same width.",
		},
		{
			name: "commandMenu with other fields",
			change: func(c *UserConfig) {
				c.CustomCommands = []CustomCommand{{Description: "Fetch all", CommandMenu: []CustomCommand{{Command: "git fetch"}}, Context: "global"}}
			},
			expected: "The custom command Fetch all has commandMenu, so it can only have id, key and description besides.",
		},
		{
			name: "unknown context of a custom command",
			change: func(c *UserConfig) {
				c.CustomCommands = []CustomCommand{{Command: "git fetch", Context: "files, bogus"}}
			},
			expected: "The custom command git fetch has an unknown context bogus. It must be one of: " + strings.Join(ValidCustomCommandContexts, ", ") + ".",
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			config := GetDefaultConfig()
			s.change(config)
			assert.EqualError(t, config.Validate(), s.expected)
		})
	}
}

func TestCustomCommandName(t *testing.T) {
	assert.Equal(t, "Fetch all", CustomCommandName(CustomCommand{Description: "Fetch all", Command: "git fetch --all"}))
	assert.Equal(t, "git fetch --all", CustomCommandName(CustomCommand{Command: "git  fetch\n--all"}))
	assert.Equal(t, "<c-f>", CustomCommandName(CustomCommand{Key: Keybinding{"<c-f>"}}))
	assert.Equal(t, "(unnamed)", CustomCommandName(CustomCommand{}))
	long := strings.Repeat("x", 100)
	assert.Equal(t, 60, len([]rune(CustomCommandName(CustomCommand{Command: long}))))
}

func TestMigrationMessages(t *testing.T) {
	// A file that can't be parsed is reported as a configuration that can't be read.
	_, _, err := computeMigratedConfig("config.yml", []byte("gui: [\n"), NewChangesSet())
	if !assert.Error(t, err) {
		return
	}
	assert.True(t, strings.HasPrefix(err.Error(), "Can't read the configuration config.yml: "), err.Error())

	// A write that fails names the file and the reason, then lists the changes.
	dir := t.TempDir()
	content := []byte("gui:\n  skipUnstageLineWarning: true\n")
	path := filepath.Join(dir, "missing", "config.yml")
	_, err = migrateUserConfig(path, content, true)
	if !assert.Error(t, err) {
		return
	}
	assert.True(t, strings.HasPrefix(err.Error(), path+" must be updated for this version, but it can't be written: "), err.Error())
	assert.True(t, strings.HasSuffix(err.Error(), "\n\n- Renamed 'gui.skipUnstageLineWarning' to 'skipDiscardChangeWarning'\n"), err.Error())

	// Nothing is written when the write fails.
	_, statErr := os.Stat(path)
	assert.True(t, os.IsNotExist(statErr))
}
