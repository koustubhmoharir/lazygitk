package tasks

import (
	"io"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

// partedLineReader is a BlockingLineReader whose lines are one part.
type partedLineReader struct {
	*BlockingLineReader
	endsPart func(line int) bool
}

func (r partedLineReader) EndsPart(line int) bool { return r.endsPart(line) }

func newPartedTestManager(swaps, resets *atomic.Int32, refreshed chan struct{}) *ViewBufferManager {
	return NewViewBufferManager(
		utils.NewDummyLog(),
		io.Discard,
		func() {}, // beforeStart
		func() {
			select {
			case refreshed <- struct{}{}:
			default:
			}
		},
		func() {}, // onEndOfInput
		func() { resets.Add(1) },
		func() {}, // beginRender
		func() { swaps.Add(1) },
		func() gocui.Task { return gocui.NewFakeTask() },
		func(f func()) error { f(); return nil },
	)
}

// newBlockingLineReader yields a part of two lines and then blocks.
func newBlockingLineReader() *BlockingLineReader {
	return &BlockingLineReader{linesToYield: 2, blocked: make(chan struct{}), unblock: make(chan struct{})}
}

// runUntilBlocked runs a task over reader, which has not reached its end when this returns.
func runUntilBlocked(manager *ViewBufferManager, reader io.Reader, blocking *BlockingLineReader) chan struct{} {
	done := make(chan struct{})
	start := func() (Cmd, io.Reader) { return ExecCmd{Cmd: exec.Command("blah")}, reader }
	_ = manager.NewTask(manager.NewCmdTask(start, nil, LinesToRead{Total: 100, InitialRefreshAfter: 30}, func() { close(done) }), "cmd")
	<-blocking.blocked
	return done
}

func TestPartedReaderIsPaintedAtTheEndOfAPart(t *testing.T) {
	var swaps, resets atomic.Int32
	refreshed := make(chan struct{}, 1)
	manager := newPartedTestManager(&swaps, &resets, refreshed)
	endsPart := func(line int) bool { return line == 2 }

	blocking := newBlockingLineReader()
	done := runUntilBlocked(manager, partedLineReader{blocking, endsPart}, blocking)
	<-refreshed
	assert.EqualValues(t, 1, swaps.Load(), "the part is shown though it is shorter than the view")
	assert.EqualValues(t, 1, resets.Load(), "new content is shown from the top")
	close(blocking.unblock)
	<-done

	// Rendering the same content again is left to the usual paint, which keeps the position.
	swaps.Store(0)
	blocking = newBlockingLineReader()
	done = runUntilBlocked(manager, partedLineReader{blocking, endsPart}, blocking)
	time.Sleep(50 * time.Millisecond)
	assert.EqualValues(t, 0, swaps.Load())
	close(blocking.unblock)
	<-done
	assert.EqualValues(t, 1, resets.Load())
}

func TestReaderWithoutPartsIsPaintedOnceItFillsTheView(t *testing.T) {
	var swaps, resets atomic.Int32
	manager := newPartedTestManager(&swaps, &resets, make(chan struct{}, 1))

	blocking := newBlockingLineReader()
	done := runUntilBlocked(manager, blocking, blocking)
	time.Sleep(50 * time.Millisecond)
	assert.EqualValues(t, 0, swaps.Load())
	close(blocking.unblock)
	<-done
	assert.EqualValues(t, 1, swaps.Load())
}

func TestSupersededTaskDoesNotPaintItsPart(t *testing.T) {
	var swaps, resets atomic.Int32
	manager := newPartedTestManager(&swaps, &resets, make(chan struct{}, 1))

	stop := make(chan struct{})
	reader := partedLineReader{newBlockingLineReader(), func(line int) bool {
		if line != 2 {
			return false
		}
		// The task is stopped just as its part is complete.
		close(stop)
		return true
	}}
	defer close(reader.unblock)
	start := func() (Cmd, io.Reader) { return ExecCmd{Cmd: exec.Command("blah")}, reader }
	task := manager.NewCmdTask(start, nil, LinesToRead{Total: 100, InitialRefreshAfter: 30}, nil)
	manager.newContentPending.Store(true)
	_ = task(TaskOpts{Stop: stop, InitialContentLoaded: func() {}})

	assert.EqualValues(t, 0, swaps.Load())
	assert.EqualValues(t, 0, resets.Load())
}
