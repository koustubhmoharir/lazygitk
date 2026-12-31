package commands

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

type runnerResult struct {
	output string
	err    error
}

// scriptedRunner is an ICmdObjRunner stub that returns a preconfigured result
// for each successive call, letting us drive the retry loop deterministically.
// It counts calls so tests can assert whether a command was retried.
type scriptedRunner struct {
	results []runnerResult
	calls   int
}

type scriptedOutputsRunner struct {
	stdout string
	stderr string
	err    error
	calls  int
}

func (self *scriptedOutputsRunner) Run(*oscommands.CmdObj) error {
	panic("not implemented")
}

func (self *scriptedOutputsRunner) RunWithOutput(*oscommands.CmdObj) (string, error) {
	panic("not implemented")
}

func (self *scriptedOutputsRunner) RunWithOutputs(*oscommands.CmdObj) (string, string, error) {
	self.calls++
	return self.stdout, self.stderr, self.err
}

func (self *scriptedOutputsRunner) RunAndProcessLines(*oscommands.CmdObj, func(string) (bool, error)) error {
	panic("not implemented")
}

func (self *scriptedRunner) next() (string, error) {
	result := self.results[self.calls]
	self.calls++
	return result.output, result.err
}

func (self *scriptedRunner) Run(*oscommands.CmdObj) error {
	_, err := self.next()
	return err
}

func (self *scriptedRunner) RunWithOutput(*oscommands.CmdObj) (string, error) {
	return self.next()
}

func (self *scriptedRunner) RunWithOutputs(*oscommands.CmdObj) (string, string, error) {
	output, err := self.next()
	return output, "", err
}

func (self *scriptedRunner) RunAndProcessLines(*oscommands.CmdObj, func(string) (bool, error)) error {
	panic("not implemented")
}

func newTestRunner(inner *scriptedRunner) *gitCmdObjRunner {
	return &gitCmdObjRunner{
		log:         utils.NewDummyLog(),
		innerRunner: inner,
		// don't actually sleep between retries
		initialRetryDelay: 0,
	}
}

// dummyCmdObj returns a throwaway command; only its clonability matters, since
// the scriptedRunner ignores it and returns preconfigured results.
func dummyCmdObj() *oscommands.CmdObj {
	return oscommands.NewDummyCmdObjBuilder(nil).New([]string{"git", "status"})
}

func TestRunWithOutputReturnsSuccessWithoutRetrying(t *testing.T) {
	inner := &scriptedRunner{results: []runnerResult{{output: "done", err: nil}}}

	output, err := newTestRunner(inner).RunWithOutput(dummyCmdObj())

	assert.NoError(t, err)
	assert.Equal(t, "done", output)
	assert.Equal(t, 1, inner.calls)
}

func TestRunWithOutputDoesNotRetryNonLockError(t *testing.T) {
	inner := &scriptedRunner{results: []runnerResult{{output: "boom", err: errors.New("boom")}}}

	_, err := newTestRunner(inner).RunWithOutput(dummyCmdObj())

	assert.Error(t, err)
	assert.Equal(t, 1, inner.calls)
}

func TestRunWithOutputRetriesWhenLockErrorIsInOutput(t *testing.T) {
	inner := &scriptedRunner{results: []runnerResult{
		{output: "fatal: Unable to create '/repo/.git/index.lock': File exists.", err: errors.New("exit status 128")},
		{output: "done", err: nil},
	}}

	output, err := newTestRunner(inner).RunWithOutput(dummyCmdObj())

	assert.NoError(t, err)
	assert.Equal(t, "done", output)
	assert.Equal(t, 2, inner.calls)
}

func TestRunWithOutputRetriesWhenLockErrorIsOnlyInError(t *testing.T) {
	// A streamed command (e.g. an amend run through the gpg helper) doesn't
	// capture its output, so a lock failure surfaces only in the returned error
	// with an empty output string. The retry logic must still recognize it.
	inner := &scriptedRunner{results: []runnerResult{
		{output: "", err: errors.New("fatal: Unable to create '/repo/.git/index.lock': File exists.")},
		{output: "", err: nil},
	}}

	_, err := newTestRunner(inner).RunWithOutput(dummyCmdObj())

	assert.NoError(t, err)
	assert.Equal(t, 2, inner.calls)
}

func TestRunWithOutputGivesUpAfterMaxRetries(t *testing.T) {
	results := make([]runnerResult, maxRetries)
	for i := range results {
		results[i] = runnerResult{err: errors.New("fatal: Unable to create '/repo/.git/index.lock': File exists.")}
	}
	inner := &scriptedRunner{results: results}

	_, err := newTestRunner(inner).RunWithOutput(dummyCmdObj())

	assert.Error(t, err)
	assert.Equal(t, maxRetries, inner.calls)
}

func TestRunWithOutputRetriesLockErrorInLinkedWorktree(t *testing.T) {
	// In a linked worktree the lock lives at .git/worktrees/<name>/index.lock
	// rather than .git/index.lock, so only matching the bare "index.lock"
	// fragment lets the retry fire there too.
	inner := &scriptedRunner{results: []runnerResult{
		{output: "", err: errors.New("fatal: Unable to create '/repo/.git/worktrees/feature/index.lock': File exists.")},
		{output: "", err: nil},
	}}

	_, err := newTestRunner(inner).RunWithOutput(dummyCmdObj())

	assert.NoError(t, err)
	assert.Equal(t, 2, inner.calls)
}

func TestRunWithOutputWithLockRetriesDisabledPreservesLockFailure(t *testing.T) {
	wantErr := errors.New("fatal: checkout hook reported .git/index.lock; operation may have changed the worktree")
	inner := &scriptedRunner{results: []runnerResult{{output: "hook output", err: wantErr}}}

	output, err := newTestRunner(inner).RunWithOutput(dummyCmdObj().DisableLockRetries())

	assert.Equal(t, "hook output", output)
	assert.Same(t, wantErr, err)
	assert.Equal(t, 1, inner.calls)
}

func TestRunWithOutputWithLockRetriesDisabledDoesNotRetryLockTextInOutput(t *testing.T) {
	inner := &scriptedRunner{results: []runnerResult{{
		output: "fatal: Unable to create '/repo/.git/index.lock': File exists.",
		err:    errors.New("exit status 128"),
	}}}

	output, err := newTestRunner(inner).RunWithOutput(dummyCmdObj().DisableLockRetries())

	assert.Equal(t, "fatal: Unable to create '/repo/.git/index.lock': File exists.", output)
	assert.EqualError(t, err, "exit status 128")
	assert.Equal(t, 1, inner.calls)
}

func TestRunWithOutputsWithLockRetriesDisabledPreservesResults(t *testing.T) {
	wantErr := errors.New("fatal: cannot lock ref after checkout hook")
	inner := &scriptedOutputsRunner{stdout: "stdout", stderr: "hook stderr", err: wantErr}
	runner := &gitCmdObjRunner{log: utils.NewDummyLog(), innerRunner: inner, initialRetryDelay: 0}

	stdout, stderr, err := runner.RunWithOutputs(dummyCmdObj().DisableLockRetries())

	assert.Equal(t, "stdout", stdout)
	assert.Equal(t, "hook stderr", stderr)
	assert.Same(t, wantErr, err)
	assert.Equal(t, 1, inner.calls)
}

func TestRunWithOutputWithLockRetriesDisabledDoesNotChangeSuccessOrNonLockBehavior(t *testing.T) {
	for _, result := range []runnerResult{
		{output: "success", err: nil},
		{output: "ordinary failure", err: errors.New("ordinary failure")},
	} {
		inner := &scriptedRunner{results: []runnerResult{result}}
		output, err := newTestRunner(inner).RunWithOutput(dummyCmdObj().DisableLockRetries())
		assert.Equal(t, result.output, output)
		assert.Equal(t, result.err, err)
		assert.Equal(t, 1, inner.calls)
	}
}

func TestRunWithOutputUsesLockRetryOptOut(t *testing.T) {
	wantErr := errors.New("fatal: cannot lock ref")
	inner := &scriptedRunner{results: []runnerResult{{output: "partial checkout", err: wantErr}}}
	cmd := dummyCmdObj().DisableLockRetries()
	err := newTestRunner(inner).Run(cmd)

	assert.Same(t, wantErr, err)
	assert.Equal(t, 1, inner.calls)
}

func TestRunWithOutputDoesNotRetryStoppedCommandEvenWithLockError(t *testing.T) {
	stopped := fmt.Errorf("stopped: %w", oscommands.ErrCommandStopped)
	inner := &scriptedRunner{results: []runnerResult{
		{output: "fatal: Unable to create '/repo/.git/index.lock': File exists.", err: stopped},
		{output: "done", err: nil},
	}}

	_, err := newTestRunner(inner).RunWithOutput(dummyCmdObj())

	assert.ErrorIs(t, err, oscommands.ErrCommandStopped)
	assert.Equal(t, 1, inner.calls)
}
