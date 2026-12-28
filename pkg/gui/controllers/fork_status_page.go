package controllers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/constants"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// The widths of the page's columns: the group names, then each key and its text for
// up to three entries on a line.
const statusPageGroupWidth = 15

var (
	statusPageKeyWidths  = []int{6, 5, 3}
	statusPageTextWidths = []int{11, 12, 0}
)

type forkStatusPageOptions struct {
	version     string
	mouse       bool
	sideWindows []string
	// keyLabel is CommandKeyLabel: "" when the command has no key in the view.
	keyLabel func(commandID, view string) string
}

type statusPageEntry struct{ key, text string }

// forkStatusPage is what Status shows in the main view: what this program is, the keys
// to start with and where the guide is. Keys come from the bindings, and an entry whose
// key has no label is left out.
func forkStatusPage(tr *i18n.TranslationSet, opts forkStatusPageOptions) string {
	label := opts.keyLabel
	entry := func(commandID, view, text string) statusPageEntry {
		return statusPageEntry{label(commandID, view), text}
	}
	// A line with one entry for two keys, shown only when both have a label.
	pair := func(first, second, text string) statusPageEntry {
		if first == "" || second == "" {
			return statusPageEntry{}
		}
		return statusPageEntry{first + " " + second, text}
	}

	var page strings.Builder
	fmt.Fprintf(&page, "%s %s\n", style.AttrBold.Sprint("lazygitk"), opts.version)
	fmt.Fprintf(&page, tr.StatusPageForkOf+"\n", style.PrintSimpleHyperlink(constants.ForkLinks.Upstream))

	// group writes the lines that are not empty, the first one after the group's name.
	group := func(name string, lines ...string) {
		for _, line := range lines {
			if line == "" {
				continue
			}
			padding := statusPageGroupWidth
			if name != "" {
				page.WriteString(theme.ResolvePromptMarks(promptmark.Label(name)))
				padding = max(1, padding-utils.StringWidth(name))
				name = ""
			}
			page.WriteString(strings.Repeat(" ", padding) + line + "\n")
		}
	}

	page.WriteString("\n")
	group(tr.StatusPageRepositories,
		statusPageLine(entry("repo.switch-menu", "status", tr.StatusPageRecentRepositories)),
		statusPageLine(entry("repo.open-path", "status", tr.StatusPageOpenByPath)),
	)

	find := []string{
		statusPageLine(entry("app.command-palette", "", tr.StatusPageEveryCommand)),
		statusPageLine(statusPagePanes(tr, opts)),
		statusPageLine(pair(
			label("navigation.panel.previous-tab", "files"),
			label("navigation.panel.next-tab", "files"),
			tr.StatusPageSideTabs)),
		statusPageEnterAndEscape(tr, label),
		statusPageLine(pair(
			label("ui.screen.next-mode", ""),
			label("ui.screen.previous-mode", ""),
			tr.StatusPageScreenModes)),
	}
	if opts.mouse {
		find = append(find, strings.Split(tr.StatusPageMouse, "\n")...)
	}
	group(tr.StatusPageFindYourWay, find...)

	group(tr.StatusPageEveryday,
		statusPageLine(
			entry("repo.fetch", "", tr.StatusPageFetch),
			entry("branch.update-current", "", tr.StatusPageUpdate),
			entry("branch.push-current", "", tr.StatusPagePush),
		),
		statusPageLine(entry("file.commit-or-continue", "files", tr.StatusPageCommit)),
		statusPageLine(
			entry("branch.reflog-undo", "", tr.StatusPageUndo),
			entry("branch.reflog-redo", "", tr.StatusPageRedo),
		),
	)

	group(tr.StatusPageCompare,
		statusPageLine(entry("diff.compare-directories", "status", tr.StatusPageDirectories)),
		statusPageLine(
			entry("diff.compare-files", "status", tr.StatusPageFiles),
			entry("diff.scratch", "status", tr.StatusPageTypedText),
		),
	)

	page.WriteString("\n")
	group(tr.StatusPageGuide, style.PrintSimpleHyperlink(constants.ForkLinks.Guide))

	return page.String()
}

// statusPageLine lays out the entries that have a key in columns. It returns "" when
// none has one.
func statusPageLine(entries ...statusPageEntry) string {
	var line strings.Builder
	column, padding := 0, 0
	for _, entry := range entries {
		if entry.key == "" {
			continue
		}
		line.WriteString(strings.Repeat(" ", padding))
		line.WriteString(theme.ResolvePromptMarks(promptmark.Key(entry.key)))
		line.WriteString(strings.Repeat(" ", max(1, statusPageKeyWidths[column]-utils.StringWidth(entry.key))))
		line.WriteString(entry.text)
		padding = max(1, statusPageTextWidths[column]-utils.StringWidth(entry.text))
		column++
	}
	return line.String()
}

// statusPagePanes names the range of the keys that focus the side panes, and the key of
// the main view.
func statusPagePanes(tr *i18n.TranslationSet, opts forkStatusPageOptions) statusPageEntry {
	var keys []string
	for _, window := range opts.sideWindows {
		if key := opts.keyLabel("navigation.focus-panel."+window, ""); key != "" {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		return statusPageEntry{}
	}
	key := keys[0]
	if len(keys) > 1 {
		key += "-" + keys[len(keys)-1]
	}
	text := tr.StatusPageSidePanes
	if main := opts.keyLabel("navigation.focus-main", "files"); main != "" {
		text += fmt.Sprintf(tr.StatusPageMainView, theme.ResolvePromptMarks(promptmark.Key(main)))
	}
	return statusPageEntry{key, text}
}

// statusPageEnterAndEscape says what goes into an item and what goes back, naming the
// keys as words.
func statusPageEnterAndEscape(tr *i18n.TranslationSet, label func(string, string) string) string {
	var parts []string
	add := func(key, format string) {
		if key == "" {
			return
		}
		switch key {
		case "<enter>":
			key = "Enter"
		case "<esc>":
			key = "Escape"
		}
		parts = append(parts, fmt.Sprintf(format, theme.ResolvePromptMarks(promptmark.Key(key))))
	}
	add(label("navigation.open-commits", "localBranches"), tr.StatusPageGoesIn)
	add(label("app.cancel", ""), tr.StatusPageGoesBack)
	return strings.Join(parts, ", ")
}
