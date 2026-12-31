package status

import (
	"strings"
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

var testStart = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// newTimedManager returns a manager whose clock is now, and whose commands are
// the given ones.
func newTimedManager(now *time.Time, commands ...oscommands.RunningCommand) *StatusManager {
	m := NewStatusManager(i18n.EnglishTranslationSet())
	m.runningTime.now = func() time.Time { return *now }
	m.SetRunningCommands(func() []oscommands.RunningCommand { return commands })
	return m
}

func command(id int, text string, started time.Duration) oscommands.RunningCommand {
	return oscommands.RunningCommand{Id: id, Text: text, StartTime: testStart.Add(started)}
}

func TestStatusTextBeforeTheDelayIsUnchanged(t *testing.T) {
	now := testStart.Add(2 * time.Second)
	m := newTimedManager(&now, command(1, "git fetch origin", time.Second))
	operation := appStatus{message: "Rebasing...", statusType: "waiting", since: testStart}

	assert.Equal(t, "Rebasing... *", m.statusText(operation, now, "*"))
}

func TestStatusTextShowsTimeAndCommandAfterTheDelay(t *testing.T) {
	now := testStart.Add(12 * time.Second)
	m := newTimedManager(&now, command(1, "git fetch origin", time.Second))
	operation := appStatus{message: "Rebasing", statusType: "waiting", since: testStart}

	assert.Equal(t, "Rebasing 12s · git fetch origin (esc to stop) *", m.statusText(operation, now, "*"))
}

func TestStatusTextTrimsEllipsisBeforeTheTime(t *testing.T) {
	for _, message := range []string{"Fetching…", "Fetching..."} {
		now := testStart.Add(5 * time.Second)
		m := newTimedManager(&now)
		operation := appStatus{message: message, statusType: "waiting", since: testStart}

		assert.Equal(t, "Fetching 5s *", m.statusText(operation, now, "*"), message)
	}
}

func TestFormatElapsed(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	assert.Equal(t, "3s", formatElapsed(tr, 3*time.Second))
	assert.Equal(t, "59s", formatElapsed(tr, 59*time.Second+900*time.Millisecond))
	assert.Equal(t, "1m 00s", formatElapsed(tr, time.Minute))
	assert.Equal(t, "1m 05s", formatElapsed(tr, 65*time.Second))
	assert.Equal(t, "12m 30s", formatElapsed(tr, 12*time.Minute+30*time.Second))
}

func TestStatusTextChoosesTheOldestCommandStartedAfterTheOperation(t *testing.T) {
	now := testStart.Add(10 * time.Second)
	operation := appStatus{message: "Fetching", statusType: "waiting", since: testStart.Add(2 * time.Second)}

	m := newTimedManager(&now,
		command(1, "git status", 0),
		command(2, "git fetch origin", 3*time.Second),
		command(3, "git fetch upstream", 4*time.Second),
	)
	assert.Equal(t, "Fetching 8s · git fetch origin (esc to stop) *", m.statusText(operation, now, "*"))

	m = newTimedManager(&now, command(1, "git status", 0))
	assert.Equal(t, "Fetching 8s *", m.statusText(operation, now, "*"), "without a command only the time is shown")
}

func TestStatusTextCutsTheCommandTo60Columns(t *testing.T) {
	now := testStart.Add(4 * time.Second)
	long := "git " + strings.Repeat("x", 80)
	m := newTimedManager(&now, command(1, long, 0))
	operation := appStatus{message: "Fetching", statusType: "waiting", since: testStart}

	text := m.statusText(operation, now, "*")
	shown := strings.TrimSuffix(strings.TrimPrefix(text, "Fetching 4s · "), " (esc to stop) *")
	assert.Equal(t, 60, utils.StringWidth(shown))
	assert.True(t, strings.HasSuffix(shown, "…"))
}

func TestStatusTextOnANarrowScreenKeepsHalfTheWidth(t *testing.T) {
	now := testStart.Add(12 * time.Second)
	m := newTimedManager(&now, command(1, "git rebase --interactive origin/main", time.Second))
	m.runningTime.screenWidth = 60
	operation := appStatus{message: "Rebasing", statusType: "waiting", since: testStart}

	text := m.statusText(operation, now, "*")
	assert.LessOrEqual(t, utils.StringWidth(text), 30)
	assert.Equal(t, "Rebasing 12s · git rebase -… *", text, "the hint goes before the command is cut")
}

func TestStatusTextLeavesOutACommandThatHasNoRoom(t *testing.T) {
	now := testStart.Add(12 * time.Second)
	m := newTimedManager(&now, command(1, "git fetch origin", time.Second))
	m.runningTime.screenWidth = 30
	operation := appStatus{message: "Rebasing", statusType: "waiting", since: testStart}

	assert.Equal(t, "Rebasing 12s *", m.statusText(operation, now, "*"))
}

func TestStatusTextShowsAStoppingCommand(t *testing.T) {
	now := testStart.Add(14 * time.Second)
	m := newTimedManager(&now, command(1, "git fetch origin", time.Second))
	m.MarkStopping(1)
	operation := appStatus{message: "Rebasing", statusType: "waiting", since: testStart}

	assert.Equal(t, "Rebasing 14s · stopping git fetch origin *", m.statusText(operation, now, "*"))
}

func TestStoppableCommand(t *testing.T) {
	now := testStart.Add(2 * time.Second)
	m := newTimedManager(&now, command(1, "git fetch origin", time.Second))
	m.addStatusSince("Fetching", "waiting", 0, testStart)

	_, ok := m.StoppableCommand()
	assert.False(t, ok, "a status younger than the delay has nothing to stop")

	now = testStart.Add(5 * time.Second)
	command, ok := m.StoppableCommand()
	assert.True(t, ok)
	assert.Equal(t, 1, command.Id)

	m.MarkStopping(1)
	_, ok = m.StoppableCommand()
	assert.False(t, ok, "a command being stopped is not stopped again")
}

func TestStoppableCommandNeedsACommand(t *testing.T) {
	now := testStart.Add(5 * time.Second)
	m := newTimedManager(&now, command(1, "git status", -time.Second))
	m.addStatusSince("Fetching", "waiting", 0, testStart)

	_, ok := m.StoppableCommand()
	assert.False(t, ok, "a command that started before the operation is not its own")
}

func TestStoppableCommandIsNotAToast(t *testing.T) {
	now := testStart.Add(5 * time.Second)
	m := newTimedManager(&now, command(1, "git fetch origin", 0))
	m.addStatusSince("Fetching", "waiting", 0, testStart)
	m.addStatusSince("Saved", "toast", 0, testStart)

	_, ok := m.StoppableCommand()
	assert.False(t, ok, "the status on top is the toast")
}

func TestInlineStatusShowsAfterTheDelay(t *testing.T) {
	now := testStart.Add(2 * time.Second)
	m := newTimedManager(&now, command(1, "git push", time.Second))
	m.AddInlineStatus("Pushing", testStart)

	assert.Equal(t, 1, m.OperationCount())
	_, ok := m.displayedStatus(now)
	assert.False(t, ok, "an inline status is not shown before the delay")

	now = testStart.Add(4 * time.Second)
	status, ok := m.displayedStatus(now)
	assert.True(t, ok)
	assert.Equal(t, "Pushing 4s · git push (esc to stop) *", m.statusText(status, now, "*"))
}

func TestOperationCountIsWaitingAndInlineStatuses(t *testing.T) {
	now := testStart
	m := newTimedManager(&now)
	m.addStatusSince("Fetching", "waiting", 0, testStart)
	m.AddInlineStatus("Pushing", testStart)
	m.addStatusSince("Saved", "toast", 0, testStart)

	assert.Equal(t, 2, m.OperationCount())
}
