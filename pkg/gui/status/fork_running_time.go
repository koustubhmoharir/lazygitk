package status

import (
	"fmt"
	"strings"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

// Fork: after a waiting or inline status has lasted for commandDelay, the status
// line also shows how long the operation has run and the Git command it is
// running, and Escape can stop that command (see
// gui/controllers/helpers/fork_stop_operation_helper.go).

const (
	// defaultCommandDelay is how long an operation runs before its time and
	// command are shown. The field of runningTimeState is set from it, so that
	// tests can shorten it.
	defaultCommandDelay = 3 * time.Second
	// maxCommandWidth is the most columns the command takes in the status line.
	maxCommandWidth = 60
	// minCommandWidth is the least a command is cut to. A shorter one would
	// show nothing but an ellipsis, so the command is left out instead.
	minCommandWidth = 4
)

// runningTimeState is the fork's state of a StatusManager. Its fields are
// guarded by the StatusManager's mutex, except for the fields set once when the
// manager is made.
type runningTimeState struct {
	tr *i18n.TranslationSet
	// commandDelay is how long an operation runs before its time and command
	// are shown.
	commandDelay time.Duration
	now          func() time.Time
	// commands lists the running commands, oldest first.
	commands func() []oscommands.RunningCommand
	// stopping holds the ids of the commands that Escape has asked to stop.
	stopping map[int]bool
	// screenWidth is the width of the screen, or 0 while it is not known.
	screenWidth int
}

func newRunningTimeState(tr *i18n.TranslationSet) runningTimeState {
	return runningTimeState{
		tr:           tr,
		commandDelay: defaultCommandDelay,
		now:          time.Now,
		commands:     func() []oscommands.RunningCommand { return nil },
		stopping:     map[int]bool{},
	}
}

// SetRunningCommands sets what lists the running commands.
func (self *StatusManager) SetRunningCommands(commands func() []oscommands.RunningCommand) {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	self.runningTime.commands = commands
}

// SetScreenWidth sets the width of the screen, which limits the status line. It
// is called on the UI thread when the layout changes.
func (self *StatusManager) SetScreenWidth(width int) {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	self.runningTime.screenWidth = width
}

// AddInlineStatus shows an inline status of a list item in the status line, once
// it has lasted for the command delay. since is when the operation began.
func (self *StatusManager) AddInlineStatus(message string, since time.Time) int {
	return self.addStatusSince(message, "inline", types.ToastKindStatus, since)
}

// OperationCount is the number of waiting and inline statuses.
func (self *StatusManager) OperationCount() int {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	return len(lo.Filter(self.statuses, func(status appStatus, _ int) bool {
		return status.statusType == "waiting" || status.statusType == "inline"
	}))
}

// StoppableCommand returns the command that Escape stops: the one named in the
// status line, if that status is an operation that has lasted for the command
// delay, and its command is not already being stopped.
func (self *StatusManager) StoppableCommand() (oscommands.RunningCommand, bool) {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	now := self.runningTime.now()
	top, ok := self.displayedStatus(now)
	if !ok || (top.statusType != "waiting" && top.statusType != "inline") || now.Sub(top.since) < self.runningTime.commandDelay {
		return oscommands.RunningCommand{}, false
	}
	command, ok := chooseCommand(self.runningTime.commands(), top.since)
	if !ok || self.runningTime.stopping[command.Id] {
		return oscommands.RunningCommand{}, false
	}
	return command, true
}

// MarkStopping records that the command with the given id is being stopped, so
// that the status line says so and Escape does nothing more for it.
func (self *StatusManager) MarkStopping(commandId int) {
	self.mutex.Lock()
	defer self.mutex.Unlock()

	self.runningTime.stopping[commandId] = true
}

// RemoveStatus removes a status that AddInlineStatus or WithWaitingStatus added.
func (self *StatusManager) RemoveStatus(id int) {
	self.removeStatus(id)
}

// displayedStatus returns the status that the status line shows: the newest,
// except for an inline status that has not lasted for the command delay yet.
// Callers hold the mutex.
func (self *StatusManager) displayedStatus(now time.Time) (appStatus, bool) {
	for _, status := range self.statuses {
		if status.statusType == "inline" && now.Sub(status.since) < self.runningTime.commandDelay {
			continue
		}
		return status, true
	}
	return appStatus{}, false
}

// statusText is what the status line shows for an operation: its message and,
// once it has lasted for the command delay, its time and command, then the
// spinner. Callers hold the mutex.
func (self *StatusManager) statusText(status appStatus, now time.Time, spinner string) string {
	elapsed := now.Sub(status.since)
	if elapsed < self.runningTime.commandDelay {
		return status.message + " " + spinner
	}

	tr := self.runningTime.tr
	message := strings.TrimSuffix(strings.TrimSuffix(status.message, "…"), "...")
	base := message + " " + formatElapsed(tr, elapsed)

	command, ok := chooseCommand(self.runningTime.commands(), status.since)
	if !ok {
		return base + " " + spinner
	}
	stopping := self.runningTime.stopping[command.Id]

	// The text before the command, and after it: the hint that Escape stops
	// the command, unless it is being stopped already.
	verb := ""
	hint := " " + tr.StatusEscToStop
	if stopping {
		verb = tr.StatusStopping + " "
		hint = ""
	}
	before := base + tr.StatusCommandSeparator + verb
	after := hint + " " + spinner
	commandText := utils.TruncateWithEllipsis(command.Line(), maxCommandWidth)

	if self.runningTime.screenWidth > 0 {
		// The status takes at most half of the screen, so that the key hints
		// keep room on a narrow one. The hint goes before the command does.
		maxWidth := self.runningTime.screenWidth / 2
		room := maxWidth - utils.StringWidth(before+after)
		if room < minCommandWidth && hint != "" {
			after = " " + spinner
			room = maxWidth - utils.StringWidth(before+after)
		}
		if room < minCommandWidth {
			return base + " " + spinner
		}
		commandText = utils.TruncateWithEllipsis(commandText, room)
	}
	return before + commandText + after
}

// formatElapsed shows a duration in seconds, or in minutes and seconds from a
// minute on.
func formatElapsed(tr *i18n.TranslationSet, elapsed time.Duration) string {
	seconds := int(elapsed / time.Second)
	if seconds < 60 {
		return fmt.Sprintf(tr.StatusElapsedSeconds, seconds)
	}
	return fmt.Sprintf(tr.StatusElapsedMinutes, seconds/60, seconds%60)
}

// chooseCommand returns the oldest command that started after the operation
// began. Commands are oldest first.
func chooseCommand(commands []oscommands.RunningCommand, since time.Time) (oscommands.RunningCommand, bool) {
	for _, command := range commands {
		if !command.StartTime.Before(since) {
			return command, true
		}
	}
	return oscommands.RunningCommand{}, false
}

// forgetStoppedCommands drops the stopping marks of commands that have ended.
// Callers hold the mutex.
func (self *StatusManager) forgetStoppedCommands() {
	running := self.runningTime.commands()
	for id := range self.runningTime.stopping {
		if !lo.ContainsBy(running, func(command oscommands.RunningCommand) bool { return command.Id == id }) {
			delete(self.runningTime.stopping, id)
		}
	}
}
