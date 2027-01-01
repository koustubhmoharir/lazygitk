package tasks

import (
	"io"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// contentReads asks a manager for content by name, and keeps the names of what was read.
type contentReads struct {
	manager *ViewBufferManager
	mutex   sync.Mutex
	names   []string
}

func newContentReads() *contentReads {
	var swaps, resets atomic.Int32
	return &contentReads{manager: newPartedTestManager(&swaps, &resets, make(chan struct{}, 1))}
}

// ask asks for the content, and returns a channel that is closed when it has been read to its end.
func (r *contentReads) ask(name string) chan struct{} {
	done := make(chan struct{})
	start := func() (Cmd, io.Reader) {
		r.mutex.Lock()
		defer r.mutex.Unlock()
		r.names = append(r.names, name)
		return ExecCmd{Cmd: exec.Command("blah")}, strings.NewReader(name + "\n")
	}
	_ = r.manager.NewTask(r.manager.NewCmdTask(start, nil, LinesToRead{Total: 100, InitialRefreshAfter: 30}, func() { close(done) }), name)
	return done
}

// moveTo is ask for the item that the cursor of a list moved to.
func (r *contentReads) moveTo(name string) chan struct{} {
	var done chan struct{}
	r.manager.SettleNextTasks(func() { done = r.ask(name) })
	return done
}

func (r *contentReads) read() []string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return append([]string(nil), r.names...)
}

func TestContentIsReadAtOnceWhenTheCursorDidNotMove(t *testing.T) {
	reads := newContentReads()
	begin := time.Now()
	<-reads.ask("a")
	assert.Less(t, time.Since(begin), SettleTime)
	assert.Equal(t, []string{"a"}, reads.read())
}

func TestASingleMoveWaits(t *testing.T) {
	reads := newContentReads()
	begin := time.Now()
	<-reads.moveTo("a")
	assert.GreaterOrEqual(t, time.Since(begin), SettleTime)
	assert.Equal(t, []string{"a"}, reads.read())
}

func TestOnlyTheLastOfSeveralMovesIsRead(t *testing.T) {
	reads := newContentReads()
	for _, name := range []string{"a", "b", "c", "d"} {
		reads.moveTo(name)
		time.Sleep(SettleTime / 4)
	}
	<-reads.moveTo("e")
	assert.Equal(t, []string{"e"}, reads.read())
}

func TestAnotherRequestDoesNotWaitForAMoveToSettle(t *testing.T) {
	reads := newContentReads()
	reads.moveTo("a")
	begin := time.Now()
	<-reads.ask("b")
	assert.Less(t, time.Since(begin), SettleTime)
	assert.Equal(t, []string{"b"}, reads.read())
}

func TestAMoveToTheShownContentDoesNotWait(t *testing.T) {
	reads := newContentReads()
	<-reads.ask("a")
	begin := time.Now()
	<-reads.moveTo("a")
	assert.Less(t, time.Since(begin), SettleTime)
}
