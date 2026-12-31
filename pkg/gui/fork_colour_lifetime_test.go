package gui

import (
	"bytes"
	"io"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/tasks"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

// commentSource is a commit that adds a file whose middle line has its colour only from the lines before it.
type commentSource struct{ *fakeCommitViewSource }

func (commentSource) ObjectContents(objects []string) (map[string]string, error) {
	contents := map[string]string{}
	for _, object := range objects {
		contents[object] = object[:1] + " /*\ninside := 1\n*/\n"
	}
	return contents, nil
}

// readCommitPage has a task read a page of one file to its end, while no file can be tokenised. It returns the
// page, the manager and what is told of the tokens that come.
func readCommitPage(t *testing.T) (*commitViewPage, *tasks.ViewBufferManager, chan struct{}) {
	t.Helper()
	read := make(chan struct{})
	manager := tasks.NewViewBufferManager(utils.NewDummyLog(), &bytes.Buffer{}, func() {}, func() {}, func() {}, func() {}, func() {}, func() {},
		func() gocui.Task { return gocui.NewFakeTask() }, func(f func()) error { f(); return nil })
	source := commentSource{&fakeCommitViewSource{header: testHeader(), files: []git_commands.ChangedFile{modified("a.go", 1, 1)}}}
	page := newTestCommitViewPage(source, 80)
	reservation := manager.ReserveTask()
	arrived := make(chan struct{}, 100)
	work := (&Gui{}).syntaxWork(renderSpec{isSuperseded: func() bool { return manager.IsSuperseded(reservation) }})
	work.arrived = func() { arrived <- struct{}{} }
	reader, onClose := page.output(work)
	start := func() (tasks.Cmd, io.Reader) { return reapedCmd{cmd: tasks.ExecCmd{Cmd: exec.Command("git")}}, reader }
	task := manager.NewCmdTask(start, nil, tasks.LinesToRead{Total: 1000, InitialRefreshAfter: -1}, func() {
		onClose()
		close(read)
	})
	assert.NoError(t, manager.NewReservedTask(reservation, task, "page"))
	select {
	case <-read:
	case <-time.After(10 * time.Second):
		t.Fatal("the page was not read to its end")
	}
	return page, manager, arrived
}

// A small page is read to its end at once, before its files are tokenised, and still gets their colours.
func TestACommitPageThatIsReadToItsEndGetsItsColours(t *testing.T) {
	release := holdSyntaxSlots()
	page, _, arrived := readCommitPage(t)
	release()
	select {
	case <-arrived:
	case <-time.After(10 * time.Second):
		t.Fatal("no colours came")
	}
	rows := page.diffs.rows[0]
	rows.wait(rows.count, nil)
	coloured := 0
	for i := range rows.count {
		// Only in the comment is the line one token.
		if line, _ := rows.fresh(i); strings.Contains(line, "inside := 1") {
			coloured++
		}
	}
	assert.Equal(t, 1, coloured)
}

// A page that the view has left is not tokenised, although it was read to its end.
func TestACommitPageThatWasLeftIsNotColoured(t *testing.T) {
	release := holdSyntaxSlots()
	page, manager, arrived := readCommitPage(t)
	manager.ReserveTask()
	release()
	rows := page.diffs.rows[0]
	rows.wait(rows.count, nil)
	assert.Empty(t, arrived)
}

// A blame that was left while it loaded is not shown, so its lines are not tokenised.
func TestABlameThatWasLeftWhileItLoadedIsNotTokenised(t *testing.T) {
	gui := newEmptyWorkspaceForTest(t)
	defer gui.g.Close()
	release := holdSyntaxSlots()
	defer release()
	_, review := renderBlame(blameTestResult(), "a.go", 80, indexedAppearance, blameTestFormats, blameTestNow, "not committed", func() {})
	gui.installBlameReview(gui.Views.Blame, review)
	assert.True(t, review.closed.Load())
}

// queuedUI is a gui whose workers and UI calls run when the test says so.
type queuedUI struct {
	types.IGuiCommon
	workers []func(gocui.Task) error
	ui      []func() error
}

func (q *queuedUI) OnWorker(f func(gocui.Task) error) { q.workers = append(q.workers, f) }
func (q *queuedUI) OnUIThread(f func() error)         { q.ui = append(q.ui, f) }

// The merge opens once it has loaded, unless the view shows something else by then: the merge of another file, or
// no merge.
func TestAMergeThatLoadsLateDoesNotTakeTheViewBack(t *testing.T) {
	gui := newEmptyWorkspaceForTest(t)
	defer gui.g.Close()
	ui := &queuedUI{IGuiCommon: gui.c.IGuiCommon}
	gui.c = &helpers.HelperCommon{Common: gui.c.Common, IGuiCommon: ui, IGetContexts: gui.c.IGetContexts}
	set := &mergegit.ReviewSet{}
	for _, tc := range []struct {
		name   string
		later  *mergeWorkspace
		opened bool
	}{
		{"the same preview", nil, true},
		{"another preview of the file", &mergeWorkspace{set: set, path: "a.go"}, true},
		{"a preview of another file", &mergeWorkspace{set: set, path: "b.go"}, false},
		{"no merge", nil, false},
	} {
		gui.merge = &mergeWorkspace{set: set, path: "a.go", loading: true}
		// The file can't be loaded here, which is told only if the merge would have opened.
		opened := false
		gui.openMergeFile(set, "a.go", true, func(error) error { opened = true; return nil })
		if tc.name != "the same preview" {
			gui.merge = tc.later
		}
		assert.NoError(t, ui.workers[len(ui.workers)-1](gocui.NewFakeTask()))
		assert.NoError(t, ui.ui[len(ui.ui)-1]())
		assert.Equal(t, tc.opened, opened, tc.name)
	}
}
