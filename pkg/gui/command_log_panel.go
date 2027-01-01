package gui

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/theme"
)

// our UI command log looks like this:
// Stage File:
// git add -- 'filename'
// Unstage File:
// git reset HEAD 'filename'
//
// The 'Stage File' and 'Unstage File' lines are actions i.e they group up a set
// of command logs (typically there's only one command under an action but there may be more).
// So we call logAction to log the 'Stage File' part and then we call logCommand to log the command itself.
// We pass logCommand to our OSCommand struct so that it can handle logging commands
// for us.
func (gui *Gui) LogAction(action string) {
	if gui.Views.Extras == nil {
		return
	}

	// LogAction and LogCommand are called both from the UI thread and from git
	// worker goroutines, so bounce the writes onto the UI thread: they touch the
	// view's autoscroll flag and the GuiLog slice, which the layout/draw code
	// reads. Ordering between successive log calls is preserved by the FIFO the
	// bounce enqueues onto. It's a background bounce because writing the command
	// log is incidental display work that must not count towards lazygit being
	// busy (otherwise it could block a repo switch).
	gui.onUIThreadBackground(func() error {
		gui.Views.Extras.Autoscroll = true

		gui.GuiLog = append(gui.GuiLog, action)
		fmt.Fprint(gui.Views.Extras, "\n"+style.FgYellow.Sprint(action))
		return nil
	})
}

func (gui *Gui) LogCommand(cmdStr string, commandLine bool) {
	if gui.Views.Extras == nil {
		return
	}

	textStyle := theme.DefaultTextColor
	if !commandLine {
		// if we're not dealing with a direct command that could be run on the command line,
		// we style it differently to communicate that
		textStyle = style.FgMagenta
	}
	indentedCmdStr := "  " + strings.ReplaceAll(cmdStr, "\n", "\n  ")

	// See the comment in LogAction: bounce onto the UI thread since we may be
	// called from a git worker, in the background so it can't block a repo switch.
	gui.onUIThreadBackground(func() error {
		gui.Views.Extras.Autoscroll = true

		gui.GuiLog = append(gui.GuiLog, cmdStr)
		fmt.Fprint(gui.Views.Extras, "\n"+textStyle.Sprint(indentedCmdStr))
		return nil
	})
}

func (gui *Gui) printCommandLogHeader() {
	introStr := fmt.Sprintf(
		gui.c.Tr.CommandLogHeader,
		// Fork: the options menu is reached through its command path, not the legacy key field.
		gui.c.CommandKeyLabel("command-log.options-menu", ""),
	)
	fmt.Fprintln(gui.Views.Extras, style.FgCyan.Sprint(introStr))

	if gui.c.UserConfig().Gui.ShowRandomTip {
		fmt.Fprintf(
			gui.Views.Extras,
			"%s: %s",
			style.FgYellow.Sprint(gui.c.Tr.RandomTip),
			style.FgGreen.Sprint(gui.getRandomTip()),
		)
	}
}

// Fork: tips name effective key labels through keyTip (fork_command_hints.go), which
// drops a tip whose key has no label. Upstream's tips that don't hold here are left out: comparing two
// commits with the Diffing mode, pressing Escape repeatedly, and the links to upstream's issues and examples
// of custom commands, whose keys are ignored.
func (gui *Gui) getRandomTip() string {
	tips := []string{
		// keybindings and lazygitk-specific advice
		gui.keyTip(
			"If the remote branch has commits that your branch lacks, for example after a rebase, press '%s' and choose 'Force push (with lease)'",
			commandRoute{"branch.push-current", ""},
		),
		gui.keyTip(
			"To show only the commits that changed a path, press '%s'",
			commandRoute{"filter.by-path", ""},
		),
		gui.keyTip(
			"To start an interactive rebase, press '%s' in Commits. To abort it while it is paused, press '%s'",
			commandRoute{"commit.rebase-interactive", "commits"},
			commandRoute{"branch.merge-rebase-menu", ""},
		),
		gui.keyTip(
			"To switch between a tree and a flat list in Files, press '%s'. The flat list shows conflicted files first",
			commandRoute{"ui.file-tree.toggle", "files"},
		),
		gui.keyTip(
			"To reset the current branch to the remote branch it tracks, press '%s' in Files",
			commandRoute{"branch.reset-upstream-menu", "files"},
		),
		gui.keyTip(
			"To push a tag, select it in Tags and press '%s'",
			commandRoute{"tag.push", "tags"},
		),
		gui.keyTip(
			"To see the files of a stash entry, press '%s' on it",
			commandRoute{"navigation.open-diff-files", "stash"},
		),
		gui.keyTip(
			"To drop a commit, press '%s' on it",
			commandRoute{"commit.drop", "commits"},
		),
		gui.keyTip(
			"To revert a commit, press '%s' on it",
			commandRoute{"commit.revert", "commits"},
		),
		gui.keyTip(
			"To move through a list by a page, press '%s' or '%s'",
			commandRoute{"navigation.page.previous", "commits"},
			commandRoute{"navigation.page.next", "commits"},
		),
		gui.keyTip(
			"To go to the start or the end of a list, press '%s' or '%s'",
			commandRoute{"navigation.list.first", "commits"},
			commandRoute{"navigation.list.last", "commits"},
		),
		gui.keyTip(
			"To collapse or expand a folder in Files, press '%s' or '%s'",
			commandRoute{"navigation.tree.collapse", "files"},
			commandRoute{"navigation.tree.expand", "files"},
		),
		gui.keyTip(
			"To add the staged changes to an older commit, press '%s' on that commit",
			commandRoute{"commit.amend-selected", "commits"},
		),
		gui.keyTip(
			"To add the staged changes to the last commit, press '%s' in Files",
			commandRoute{"commit.amend-head", "files"},
		),
		gui.keyTip(
			"To go to the next or the previous side pane, press '%s' or '%s'",
			commandRoute{"navigation.panel.next", "files"},
			commandRoute{"navigation.panel.previous", "files"},
		),

		"To open a bare repository with a separate working tree, pass --git-dir and --work-tree, as you would to git",
		"Alt+click a line in a diff to open it in your editor. If your terminal doesn't report Alt+click, use Shift+click",

		// general advice
		"Commit before you start an ambitious change, so that you can always return to that state",
		"Try to separate commits that refactor code from commits that add new functionality. If they're squashed into one commit, it can be hard to spot what's new.",
		"To try something out, create a branch off the current one. You can delete it afterwards",
		"Read through the diff of your changes before you ask somebody to review them",
		"If something goes wrong, Reflog still lists the commits that HEAD pointed to. You can check one out or reset to it",
		"The stash is a good place to keep snippets of code that you often add while debugging",
	}

	// Tips that name a key with no effective label are dropped.
	available := make([]string, 0, len(tips))
	for _, tip := range tips {
		if tip != "" {
			available = append(available, tip)
		}
	}

	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	randomIndex := rnd.Intn(len(available))
	return available[randomIndex]
}
