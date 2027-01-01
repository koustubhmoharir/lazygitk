package controllers

import (
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/constants"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func statusPageTestOptions() forkStatusPageOptions {
	keys := map[string]string{
		"repo.switch-menu/status":               "s r",
		"repo.open-path/status":                 "s n",
		"app.command-palette/":                  "?",
		"navigation.focus-panel.status/":        "1",
		"navigation.focus-panel.stash/":         "5",
		"navigation.focus-main/files":           "0",
		"navigation.panel.previous-tab/files":   "h",
		"navigation.panel.next-tab/files":       "l",
		"navigation.open-commits/localBranches": "<enter>",
		"app.cancel/":                           "<esc>",
		"ui.screen.next-mode/":                  "+",
		"ui.screen.previous-mode/":              "-",
		"repo.fetch/":                           "f",
		"branch.update-current/":                "u",
		"branch.push-current/":                  "p",
		"file.commit-or-continue/files":         "c",
		"diff.compare-directories/status":       "n d",
		"diff.compare-files/status":             "n f",
		"diff.scratch/status":                   "n s",
	}
	return forkStatusPageOptions{
		version:     "1.2.3",
		mouse:       true,
		sideWindows: []string{"status", "files", "stash"},
		keyLabel:    func(commandID, view string) string { return keys[commandID+"/"+view] },
	}
}

func renderStatusPage(opts forkStatusPageOptions) string {
	return utils.Decolorise(forkStatusPage(i18n.EnglishTranslationSet(), opts))
}

func TestForkStatusPage(t *testing.T) {
	page := renderStatusPage(statusPageTestOptions())
	assert.Contains(t, page, `
Repositories   s r   recent repositories
               s n   open a repository by path
Find your way  ?     every command, with its keys
               1-5   side panes, 0 for the main view
               h l   previous, next tab of a side pane
               Enter goes in, Escape goes back
               + -   enlarge or shrink the pane
               The mouse works too: click to select,
               right-click for a menu, and click the
               keys in the bottom bar to run them
Everyday       f     fetch      u    update      p  push
               c     commit (in Files)
Compare        n d   directories
               n f   files      n s  typed text

Guide          `)
	lines := strings.Split(page, "\n")
	assert.Equal(t, "lazygitk 1.2.3", lines[0])
	assert.True(t, strings.HasPrefix(lines[1], "lazygitk is a fork of lazygit, the original program by Jesse Duffield: "))
	assert.Contains(t, lines[1], constants.ForkLinks.Upstream)
	assert.True(t, strings.HasPrefix(lines[2], "Donate to Jesse Duffield: "))
	assert.Contains(t, lines[2], constants.Links.Donate)
}

func TestForkStatusPageKeysComeFromBindings(t *testing.T) {
	opts := statusPageTestOptions()
	original := opts.keyLabel
	opts.keyLabel = func(commandID, view string) string {
		switch commandID {
		case "repo.open-path":
			return "<f7>"
		case "branch.update-current", "navigation.panel.next-tab", "app.cancel", "navigation.focus-main":
			return ""
		}
		return original(commandID, view)
	}
	page := renderStatusPage(opts)
	assert.Contains(t, page, "<f7>  open a repository by path\n")
	assert.Contains(t, page, "f     fetch      p    push\n")
	assert.Contains(t, page, "               Enter goes in\n")
	assert.Contains(t, page, "1-5   side panes\n")
	assert.NotContains(t, page, "tab of a side pane")
}

func TestForkStatusPageGroupNameMovesToTheFirstEntryShown(t *testing.T) {
	opts := statusPageTestOptions()
	original := opts.keyLabel
	opts.keyLabel = func(commandID, view string) string {
		if commandID == "repo.switch-menu" || strings.HasPrefix(commandID, "diff.") {
			return ""
		}
		return original(commandID, view)
	}
	page := renderStatusPage(opts)
	assert.Contains(t, page, "Repositories   s n   open")
	assert.NotContains(t, page, "Compare")
}

func TestForkStatusPageWithoutMouse(t *testing.T) {
	opts := statusPageTestOptions()
	opts.mouse = false
	page := renderStatusPage(opts)
	assert.NotContains(t, page, "mouse")
	assert.NotContains(t, page, "click")
}
