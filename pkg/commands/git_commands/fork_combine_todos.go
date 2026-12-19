package git_commands

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stefanhaller/git-todo-parser/todo"
)

// Fork: combining the commits that a paused rebase has still to replay. The combine edits
// the todo list only. The message is kept in a new commit object, made with the oldest
// selected commit's tree, parents and author, so that no exec todo is needed and nothing
// runs when the rebase continues. The todo file is read here from Git, both when the combine
// is reviewed and again just before it is written; the rows of the Commits view are never
// used as facts.

// ErrCombineTodosChanged reports that the todo list or the stop of the paused rebase changed
// between the review and the write. Nothing is written.
var ErrCombineTodosChanged = errors.New("the rebase todo list changed since the combine was reviewed")

// ErrCombineStoppedOnConflict reports that the selection includes the commit the rebase
// stopped on with conflicts. Its conflicts must be solved first.
var ErrCombineStoppedOnConflict = errors.New("the commit the rebase stopped on has conflicts")

// CombineTodosPlan is a combine of pending todos, captured for review: the rows it combines
// and the state of the rebase they were read from.
type CombineTodosPlan struct {
	owner       *GitCommon
	todoContent []byte
	headOID     string
	stoppedSHA  string
	combine     utils.TodoCombine
	summary     string
	description string
	// messages are the full messages of the combined commits, oldest first.
	messages []string
	// authors are the author name, email and date of the oldest combined commit, in the form
	// git log shows them to GIT_AUTHOR_* variables.
	authorName  string
	authorEmail string
	authorDate  string
	parents     []string
	tree        string
}

// Oldest is the full ID of the commit that the combined commit replaces.
func (plan CombineTodosPlan) Oldest() string { return plan.combine.Hashes[0] }

// Hashes are the full IDs of the combined commits, oldest first.
func (plan CombineTodosPlan) Hashes() []string { return append([]string(nil), plan.combine.Hashes...) }

// UpdateRefs are the refs of the update-ref todos that will point at the combined commit.
func (plan CombineTodosPlan) UpdateRefs() []string {
	return append([]string(nil), plan.combine.UpdateRefs...)
}

// Summary is the first line of the oldest combined message.
func (plan CombineTodosPlan) Summary() string { return plan.summary }

// Description is every combined message, oldest first.
func (plan CombineTodosPlan) Description() string { return plan.description }

// Messages are the full messages of the combined commits, oldest first.
func (plan CombineTodosPlan) Messages() []string { return append([]string(nil), plan.messages...) }

// PrepareCombineTodos reads the todo list of the paused rebase and plans a combine of the
// given commits. It refuses what cannot combine, and writes nothing.
func (self *RebaseCommands) PrepareCombineTodos(hashes []string) (CombineTodosPlan, error) {
	if len(hashes) == 0 {
		return CombineTodosPlan{}, errors.New("select at least two commits to combine")
	}
	normalized := make([]string, 0, len(hashes))
	for _, hash := range hashes {
		normalized = append(normalized, strings.ToLower(hash))
	}
	todoContent, err := self.readCombineTodoFile()
	if err != nil {
		return CombineTodosPlan{}, err
	}
	headOID, err := self.combineHeadOID()
	if err != nil {
		return CombineTodosPlan{}, err
	}
	stoppedSHA := self.readCombineStoppedSHA()
	if stoppedSHA != "" && self.combineStoppedOnConflict() {
		for _, hash := range normalized {
			if strings.HasPrefix(stoppedSHA, hash) || strings.HasPrefix(hash, stoppedSHA) {
				return CombineTodosPlan{}, ErrCombineStoppedOnConflict
			}
		}
	}
	rows, err := parseCombineTodos(todoContent, self.config.GetCoreCommentChar())
	if err != nil {
		return CombineTodosPlan{}, err
	}
	combine, err := utils.PlanCombineTodos(rows, normalized)
	if err != nil {
		return CombineTodosPlan{}, err
	}
	plan := CombineTodosPlan{
		owner:       self.GitCommon,
		todoContent: todoContent,
		headOID:     headOID,
		stoppedSHA:  stoppedSHA,
		combine:     combine,
	}
	for _, hash := range combine.Hashes {
		commit, err := self.readCombineCommit(hash)
		if err != nil {
			return CombineTodosPlan{}, err
		}
		plan.messages = append(plan.messages, commit.Message)
		if hash == combine.Hashes[0] {
			plan.parents = commit.Parents
			if err := self.readCombineCommitIdentity(hash, &plan); err != nil {
				return CombineTodosPlan{}, err
			}
		}
	}
	subject, _, _ := strings.Cut(plan.messages[0], "\n")
	plan.summary = subject
	plan.description = strings.Join(plan.messages, "\n\n")
	return plan, nil
}

// combineTodosMissingCheckSetting is the one setting that the combine's todo edit passes to
// git. The combined commit replaces the oldest todo's hash, which git's missing-commits check
// reads as a dropped commit; see ApplyCombineTodos. Tests write the todo list with it too.
const combineTodosMissingCheckSetting = "rebase.missingCommitsCheck=ignore"

// ApplyCombineTodos writes the combine. It creates the combined commit with the message, then
// rewrites the todo list so that the oldest combined todo is a pick of that commit and the
// others follow as fixups. It refuses, and writes nothing, when the todo list or the stop of
// the rebase is not the one reviewed. It returns the ID of the combined commit.
//
// The todo edit ignores git's missing-commits check for that one write: the rebase
// continues with the replaced hash, and the user's rebase.missingCommitsCheck applies to
// every later write and to git rebase --continue, which both pass (see the integration tests).
func (self *RebaseCommands) ApplyCombineTodos(plan CombineTodosPlan, message string) (string, error) {
	newOID, content, err := self.combineTodoContent(plan, message)
	if err != nil {
		return "", err
	}
	if err := self.gitRebaseEditTodo(content, combineTodosMissingCheckSetting); err != nil {
		return "", err
	}
	return newOID, nil
}

// combineTodoContent creates the combined commit and returns the todo list that replaces the
// reviewed one, after checking that the reviewed todo list and rebase stop are still current.
// It writes the combined commit, but not the todo list.
func (self *RebaseCommands) combineTodoContent(plan CombineTodosPlan, message string) (string, []byte, error) {
	if plan.owner != self.GitCommon || len(plan.combine.Hashes) == 0 {
		return "", nil, ErrCombineTodosChanged
	}
	if strings.ContainsRune(message, '\x00') || strings.TrimSpace(message) == "" {
		return "", nil, errors.New("the combined commit needs a nonempty message without NUL bytes")
	}
	current, err := self.readCombineTodoFile()
	if err != nil {
		return "", nil, err
	}
	headOID, err := self.combineHeadOID()
	if err != nil {
		return "", nil, err
	}
	if !bytes.Equal(current, plan.todoContent) || headOID != plan.headOID || self.readCombineStoppedSHA() != plan.stoppedSHA {
		return "", nil, ErrCombineTodosChanged
	}
	newOID, err := self.makeCombinedCommit(plan, message)
	if err != nil {
		return "", nil, err
	}
	rows, err := parseCombineTodos(current, self.config.GetCoreCommentChar())
	if err != nil {
		return "", nil, err
	}
	subject, _, _ := strings.Cut(message, "\n")
	updated := utils.ApplyCombineTodos(rows, plan.combine, newOID, subject)
	content, err := todoContentBytes(updated, self.config.GetCoreCommentChar())
	if err != nil {
		return "", nil, err
	}
	return newOID, content, nil
}

// makeCombinedCommit writes a commit with the tree, parents and author of the oldest combined
// commit and the given message. Git writes the message as UTF-8 without cleanup, so comment
// characters and empty description lines are kept as the user wrote them.
func (self *RebaseCommands) makeCombinedCommit(plan CombineTodosPlan, message string) (string, error) {
	cmd := NewGitCmd("commit-tree").Arg(plan.tree)
	for _, parent := range plan.parents {
		cmd = cmd.Arg("-p", parent)
	}
	cmd = cmd.Arg("-F", "-")
	out, diagnostic, err := self.cmd.New(cmd.ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).
		SetStdin(message).
		AddEnvVars(
			"GIT_AUTHOR_NAME="+plan.authorName,
			"GIT_AUTHOR_EMAIL="+plan.authorEmail,
			// The raw form, "<unix time> <zone>", needs the @ prefix, or git can misread a small time.
			"GIT_AUTHOR_DATE=@"+plan.authorDate,
		).
		DontLog().
		RunWithOutputs()
	if err != nil {
		return "", fmt.Errorf("write the combined commit: %w: %s", err, strings.TrimSpace(diagnostic))
	}
	return strings.ToLower(strings.TrimSpace(out)), nil
}

func (self *RebaseCommands) readCombineTodoFile() ([]byte, error) {
	path := self.combineTodoPath()
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the rebase todo list: %w", err)
	}
	return content, nil
}

func (self *RebaseCommands) combineTodoPath() string {
	return filepath.Join(self.repoPaths.WorktreeGitDirPath(), "rebase-merge", "git-rebase-todo")
}

func (self *RebaseCommands) readCombineStoppedSHA() string {
	content, err := os.ReadFile(filepath.Join(self.repoPaths.WorktreeGitDirPath(), "rebase-merge", "stopped-sha"))
	if err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(string(content)))
}

// combineStoppedOnConflict reports whether the index has unmerged paths, which is how a
// rebase stopped on a conflict shows.
func (self *RebaseCommands) combineStoppedOnConflict() bool {
	out, err := self.combineGitOutput(NewGitCmd("ls-files").Arg("--unmerged").ToArgv())
	return err == nil && len(bytes.TrimSpace(out)) > 0
}

func (self *RebaseCommands) combineHeadOID() (string, error) {
	out, err := self.cmd.New(NewGitCmd("rev-parse").Arg("--verify", "HEAD").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DontLog().RunWithOutput()
	if err != nil {
		return "", fmt.Errorf("read HEAD: %w", err)
	}
	return strings.ToLower(strings.TrimSpace(out)), nil
}

// readCombineCommitIdentity fills in the tree and the author that the combined commit takes
// from the oldest combined commit.
func (self *RebaseCommands) readCombineCommitIdentity(oid string, plan *CombineTodosPlan) error {
	out, err := self.combineGitOutput(NewGitCmd("log").Arg("-1", "--format=%T%x1f%an%x1f%ae%x1f%ad", "--date=raw", oid, "--").ToArgv())
	if err != nil {
		return fmt.Errorf("read the author of %s: %w", oid, err)
	}
	fields := strings.Split(strings.TrimSpace(string(out)), "\x1f")
	if len(fields) != 4 {
		return fmt.Errorf("read the author of %s: unexpected output", oid)
	}
	plan.tree, plan.authorName, plan.authorEmail, plan.authorDate = fields[0], fields[1], fields[2], fields[3]
	return nil
}

func parseCombineTodos(content []byte, commentChar byte) ([]todo.Todo, error) {
	rows, err := todo.Parse(bytes.NewReader(content), commentChar)
	if err != nil {
		return nil, fmt.Errorf("parse the rebase todo list: %w", err)
	}
	return rows, nil
}

func todoContentBytes(rows []todo.Todo, commentChar byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := todo.Write(&buf, rows, commentChar); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
