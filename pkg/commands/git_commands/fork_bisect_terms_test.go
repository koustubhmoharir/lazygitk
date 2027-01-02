package git_commands

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/stretchr/testify/assert"
)

// TestBisectTermChecksAgreeWithGit runs git bisect start for each pair of terms, and checks
// that the refusals named before it runs are the ones Git makes.
func TestBisectTermChecksAgreeWithGit(t *testing.T) {
	root := bisectTermsRepo(t)
	osCommand := oscommands.NewDummyOSCommand()
	bisect := NewBisectCommands(NewGitCommon(nil, nil, osCommand.Cmd, osCommand, MockRepoPaths(root), nil))

	cases := []struct {
		oldTerm string
		newTerm string
		refusal string // Git's refusal, or "" when Git accepts the terms
	}{
		{"broken", "fixed", ""},
		{"old", "new", ""},
		{"term", "bisect", ""},
		{"HEAD", "x", ""},
		{"x", "bad", ""},
		{"x", "new", ""},
		{"x", "old", "can't change the meaning of the term 'old'"},
		{"x", "good", "can't change the meaning of the term 'good'"},
		{"bad", "x", "can't change the meaning of the term 'bad'"},
		{"new", "bad", "can't change the meaning of the term 'new'"},
		{"good", "good", "please use two different terms"},
		{"help", "bad", "can't use the builtin command 'help' as a term"},
		{"x", "skip", "can't use the builtin command 'skip' as a term"},
		{"terms", "x", "can't use the builtin command 'terms' as a term"},
		{"a b", "x", "'a b' is not a valid term"},
		{"x", "a..b", "'a..b' is not a valid term"},
		{"x", "", "'' is not a valid term"},
	}
	for _, c := range cases {
		t.Run(c.oldTerm+" and "+c.newTerm, func(t *testing.T) {
			err := bisect.CheckTerms(c.oldTerm, c.newTerm)
			if c.refusal == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, c.refusal)
			}

			output, startErr := exec.Command("git", "-C", root, "bisect", "start",
				"--term-old="+c.oldTerm, "--term-new="+c.newTerm).CombinedOutput()
			// Git writes BISECT_START before it checks the terms, so a refused start is reset.
			_, _ = exec.Command("git", "-C", root, "bisect", "reset").CombinedOutput()
			if c.refusal == "" {
				assert.NoError(t, startErr, string(output))
			} else {
				assert.Error(t, startErr)
				assert.True(t, strings.Contains(string(output), c.refusal), string(output))
			}
		})
	}
}

func TestBisectOldTermCheckAgreesWithGit(t *testing.T) {
	root := bisectTermsRepo(t)
	osCommand := oscommands.NewDummyOSCommand()
	bisect := NewBisectCommands(NewGitCommon(nil, nil, osCommand.Cmd, osCommand, MockRepoPaths(root), nil))

	assert.EqualError(t, bisect.CheckOldTerm("bad"), "can't change the meaning of the term 'bad'")
	assert.EqualError(t, bisect.CheckOldTerm("new"), "can't change the meaning of the term 'new'")
	assert.EqualError(t, bisect.CheckOldTerm("start"), "can't use the builtin command 'start' as a term")
	assert.EqualError(t, bisect.CheckOldTerm("a b"), "'a b' is not a valid term")
	assert.NoError(t, bisect.CheckOldTerm("old"))
	assert.NoError(t, bisect.CheckOldTerm("good"))
}

// bisectTermsRepo is a repository with one commit, for git bisect start to run in.
func bisectTermsRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "--allow-empty", "-m", "initial"},
	} {
		output, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput()
		assert.NoError(t, err, string(output))
	}
	return root
}
