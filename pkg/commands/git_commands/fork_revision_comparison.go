package git_commands

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
)

// RevisionComparison is captured at invocation. Refs are resolved commit
// IDs, except for the index on the left and the working tree on the right.
type RevisionComparison struct {
	Left, Right string
	Paths       []string
	Single      bool
}

const ComparisonIndex = ":index"

func (r RevisionComparison) Label() string {
	left, right := r.Left, r.Right
	if left == ComparisonIndex {
		left = "Stgd"
	}
	if right == "" {
		right = "Work"
	}
	return fmt.Sprintf("%.8s vs %.8s", left, right)
}

func (r RevisionComparison) revisions() []string {
	if r.Left == ComparisonIndex {
		return nil
	}
	if r.Right == "" {
		return []string{r.Left}
	}
	return []string{r.Left, r.Right}
}

func (self *WorkingTreeCommands) RevisionDiff(r RevisionComparison, paths []string, mode DiffMode) *oscommands.CmdObj {
	return self.comparisonDiffCmdObj(mode, r.revisions(), paths).AddEnvVars(literalPathspecsEnv)
}

// Detect renames before restricting the list. A directory can contain
// just one end of a rename. A single-file comparison can also be unchanged.
func (self *CommitFileLoader) ComparisonFiles(r RevisionComparison) ([]*models.CommitFile, error) {
	args := NewGitCmd("diff").ParseableDiffPrefixes().Arg("--no-ext-diff", "--name-status", "-z", fmt.Sprintf("--find-renames=%d%%", self.UserConfig().Git.RenameSimilarityThreshold)).Arg(r.revisions()...).Arg("--").ToArgv()
	out, err := self.cmd.New(args).DontLog().RunWithOutput()
	if err != nil {
		return nil, err
	}
	files := getCommitFilesFromFilenames(out)
	if r.Single {
		for _, file := range files {
			if file.Path == r.Paths[0] || file.PreviousPath == r.Paths[0] {
				return []*models.CommitFile{file}, nil
			}
		}
		return []*models.CommitFile{{Path: r.Paths[0]}}, nil
	}
	scoped := files[:0]
	for _, file := range files {
		for _, path := range r.Paths {
			if path == "." || file.Path == path || file.PreviousPath == path || strings.HasPrefix(file.Path, path+"/") || strings.HasPrefix(file.PreviousPath, path+"/") {
				scoped = append(scoped, file)
				break
			}
		}
	}
	return scoped, nil
}
