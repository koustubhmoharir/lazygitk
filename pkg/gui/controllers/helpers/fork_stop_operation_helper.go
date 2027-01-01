package helpers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gui/status"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// Fork: Escape stops the Git command that the status line names, once the
// operation has lasted for a while (see gui/status/fork_running_time.go). A
// command that only reads, a fetch or a push stops at once if it is the only
// operation running. Any other asks first, since it may stop halfway and leave a
// rebase or merge to finish by hand. Escape does this while input is blocked (see
// gocui's OnBlockedEscape) and, where it would do nothing else, while it is not.

// stopAction is what Escape does with the command it would stop.
type stopAction int

const (
	stopAtOnce stopAction = iota
	askFirst
)

// haltingSubcommands are the git commands whose question names them: they stop
// halfway and are continued or aborted.
var haltingSubcommands = []string{"rebase", "merge", "cherry-pick", "revert"}

// pollInterval is how often the end of a stopped command, and of the question
// about it, is checked.
const pollInterval = 100 * time.Millisecond

// lockWaitInterval is how long to wait before asking about an index.lock again,
// while another popup is open.
const lockWaitInterval = 500 * time.Millisecond

// stopEndWait is how long to wait for a stopped command to end. It ends after
// its grace period, so the wait only guards against a command that never ends.
const stopEndWait = time.Minute

type StopOperationHelper struct {
	c         *HelperCommon
	statusMgr func() *status.StatusManager
	input     blockedInputLet
	// asking is set from the Escape until the question it opens is shown. UI thread only.
	asking bool
}

func NewStopOperationHelper(c *HelperCommon, statusMgr func() *status.StatusManager) *StopOperationHelper {
	return &StopOperationHelper{c: c, statusMgr: statusMgr, input: newBlockedInputLet(c)}
}

// Escape stops the command that the status line names, or asks whether to. It
// reports whether it took the Escape. A popup that is open is not asked over.
func (self *StopOperationHelper) Escape() bool {
	command, action, ok := self.target()
	if !ok {
		return false
	}
	if action == stopAtOnce {
		self.stop(command)
		return true
	}
	if self.popupOpen() {
		return false
	}
	if !self.asking {
		self.asking = true
		self.ask(command)
	}
	return true
}

// EscapeEnabled and EscapeDescription say what Escape does here, for the
// quit actions and the options bar.
func (self *StopOperationHelper) EscapeEnabled() bool {
	_, action, ok := self.target()
	return ok && (action == stopAtOnce || !self.popupOpen())
}

func (self *StopOperationHelper) EscapeDescription() string {
	return self.c.Tr.StopRunningCommand
}

// target returns the command that Escape would stop, and what it does.
func (self *StopOperationHelper) target() (oscommands.RunningCommand, stopAction, bool) {
	command, ok := self.statusMgr().StoppableCommand()
	if !ok {
		return oscommands.RunningCommand{}, askFirst, false
	}
	return command, stopActionFor(command.Args, self.statusMgr().OperationCount()), true
}

// stopActionFor is stopAtOnce for a command that only reads, a fetch or a push
// when no other operation runs; anything else asks first.
func stopActionFor(args []string, operations int) stopAction {
	if oscommands.StopsWithoutAsking(args) && operations <= 1 {
		return stopAtOnce
	}
	return askFirst
}

// stopQuestion is the prompt that asks whether to stop a command. Several
// operations running are said where the command may be another one's.
func stopQuestion(tr *i18n.TranslationSet, command oscommands.RunningCommand, operations int) string {
	var consequences []string
	if !oscommands.StopsWithoutAsking(command.Args) {
		consequences = append(consequences, promptmark.Warn(stopConsequence(tr, command.Args)))
	}
	if operations > 1 {
		consequences = append(consequences, tr.StopSeveralOperations)
	}
	return fmt.Sprintf(tr.StopCommandPrompt, command.Name(), strings.Join(consequences, " "))
}

// stopConsequence says what stopping the command may do.
func stopConsequence(tr *i18n.TranslationSet, args []string) string {
	subcommand := oscommands.Subcommand(args)
	if lo.Contains(haltingSubcommands, subcommand) {
		return fmt.Sprintf(tr.StopMayStopHalfwayContinue, subcommand)
	}
	return tr.StopMayStopHalfway
}

// stop stops the command. Stop runs ps and may block, so it runs off the UI
// thread, and what follows the command's end is done after it.
func (self *StopOperationHelper) stop(command oscommands.RunningCommand) {
	self.statusMgr().MarkStopping(command.Id)
	gitDir := ""
	if git := self.c.Git(); git != nil {
		gitDir = git.RepoPaths.WorktreeGitDirPath()
	}
	lockPath := commandLockPath(command.Args, gitDir)
	go utils.Safe(func() {
		self.c.OS().RunningCommands().Stop(command.Id)
		self.afterStop(command, lockPath)
	})
}

// commandLockPath is the index.lock of the open repository, which a stopped command may have
// left, or "" when there is none to ask about. A clone writes a new repository, so a lock in
// the open one is never its doing: that lock is left alone, whatever the clone touched.
func commandLockPath(args []string, gitDir string) string {
	if gitDir == "" || oscommands.Subcommand(args) == "clone" {
		return ""
	}
	return filepath.Join(gitDir, "index.lock")
}

// afterStop runs when a stopped command has ended: a command that wrote may have
// left a lock file.
func (self *StopOperationHelper) afterStop(command oscommands.RunningCommand, lockPath string) {
	self.waitUntilEnded(command.Id)

	if lockPath == "" || oscommands.ReadsOnly(command.Args) {
		return
	}
	if lock, ok := lockLeftBy(lockPath, command.StartTime, oscommands.GitProcessRunning, lockWaitInterval); ok {
		self.c.OnUIThread(func() error {
			self.askAboutLock(lock)
			return nil
		})
	}
}

// ask asks whether to stop the command. The question is open while the command
// runs: it closes by itself when the command ends.
func (self *StopOperationHelper) ask(command oscommands.RunningCommand) {
	operations := self.statusMgr().OperationCount()
	self.showQuestion(self.c.Tr.StopCommandTitle, stopQuestion(self.c.Tr, command, operations),
		func() error {
			// The command may have ended while the question was open.
			if self.isRunning(command.Id) {
				self.stop(command)
			}
			return nil
		},
		func(ours *types.CreatePopupPanelOpts) {
			self.asking = false
			if ours != nil {
				self.closeWhenEnded(command.Id, ours)
			}
		})
}

// askAboutLock asks whether to delete the lock file that a stopped command left.
// It waits while another popup is open, so that it is not dropped.
func (self *StopOperationHelper) askAboutLock(lock indexLock) {
	if self.popupOpen() {
		go utils.Safe(func() {
			time.Sleep(lockWaitInterval)
			self.c.OnUIThread(func() error {
				self.askAboutLock(lock)
				return nil
			})
		})
		return
	}
	self.showQuestion(self.c.Tr.LockFileTitle, self.c.Tr.LockFilePrompt,
		func() error { return self.deleteLock(lock) }, nil)
}

// deleteLock deletes the lock file, if it is still the one that was found.
func (self *StopOperationHelper) deleteLock(lock indexLock) error {
	if !lock.unchanged() {
		self.c.ErrorToast(self.c.Tr.LockFileChangedToast)
		return nil
	}
	return os.Remove(lock.path)
}

// showQuestion shows a question on the UI thread. Input is let through while it is
// open, since the blocked operation may be waiting for it; onConfirm runs when the
// question is confirmed. onOpen, if set, runs once the popup is shown, with the
// popup, or with nil if another popup kept it from being shown.
func (self *StopOperationHelper) showQuestion(title string, prompt string, onConfirm func() error, onOpen func(*types.CreatePopupPanelOpts)) {
	self.c.OnUIThread(func() error {
		unblock, reblock := self.input.letInputThrough(title)
		self.c.Confirm(types.ConfirmOpts{
			Title:  title,
			Prompt: prompt,
			HandleConfirm: func() error {
				reblock()
				return onConfirm()
			},
			HandleClose: func() error {
				reblock()
				return nil
			},
		})
		// Queued behind the popup's creation, which is queued too.
		self.c.OnUIThread(func() error {
			unblock()
			if onOpen != nil {
				ours := self.input.popup()
				if ours != nil && ours.Title != title {
					ours = nil
				}
				onOpen(ours)
			}
			return nil
		})
		return nil
	})
}

// closeWhenEnded closes the question when the command ends while it is still the
// popup that is shown. Closing it answers it with Cancel, which lets the input
// block again.
func (self *StopOperationHelper) closeWhenEnded(commandId int, ours *types.CreatePopupPanelOpts) {
	go utils.Safe(func() {
		for {
			ended := !self.isRunning(commandId)
			done := false
			// Background, so that a question waiting for an answer keeps lazygit from being busy.
			err := self.c.GocuiGui().OnUIThreadAndWaitBackground(func() {
				if self.input.popup() != ours {
					done = true
					return
				}
				if ended {
					self.c.Contexts().Confirmation.State.OnClose()
					done = true
				}
			})
			if done || err != nil {
				return
			}
			time.Sleep(pollInterval)
		}
	})
}

func (self *StopOperationHelper) popupOpen() bool {
	return self.input.popup() != nil
}

func (self *StopOperationHelper) isRunning(commandId int) bool {
	return lo.ContainsBy(self.c.OS().RunningCommands().List(), func(command oscommands.RunningCommand) bool {
		return command.Id == commandId
	})
}

// waitUntilEnded waits for the command to end, or for stopEndWait.
func (self *StopOperationHelper) waitUntilEnded(commandId int) {
	for waited := time.Duration(0); waited < stopEndWait && self.isRunning(commandId); waited += pollInterval {
		time.Sleep(pollInterval)
	}
}
