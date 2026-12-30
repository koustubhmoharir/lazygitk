package utils

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBugErrorNamesTheCallerLine(t *testing.T) {
	_, _, line, _ := runtime.Caller(0)
	err := BugError("the push plan was not prepared by this repository (branch %q)", "main")
	assert.Equal(t, fmt.Sprintf(`Bug in lazygitk: the push plan was not prepared by this repository (branch "main") (fork_bug_error_test.go:%d)`, line+1), err.Error())
}

func TestBugErrorInAHelperNamesTheHelpersCaller(t *testing.T) {
	line, err := bugErrorInHelper()
	assert.Equal(t, fmt.Sprintf("Bug in lazygitk: helper state (fork_bug_error_test.go:%d)", line), err.Error())
}

func bugErrorInHelper() (int, error) {
	_, _, line, _ := runtime.Caller(0)
	return line + 1, BugError("helper state")
}
