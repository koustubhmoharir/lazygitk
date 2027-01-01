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
	// LeftRef and RightRef are the full names of the refs that the sides were
	// named by. They are shown in place of the commit's short hash.
	LeftRef, RightRef string
	// Caption, when set, is the title instead of the two sides.
	Caption string
}

const ComparisonIndex = ":index"

func (r RevisionComparison) Label() string {
	if r.Caption != "" {
		return r.Caption
	}
	return comparisonSideLabel(r.Left, r.LeftRef) + " vs " + comparisonSideLabel(r.Right, r.RightRef)
}

func comparisonSideLabel(rev, ref string) string {
	switch {
	case ref != "":
		return RefShortName(ref)
	case rev == ComparisonIndex:
		return "Stgd"
	case rev == "":
		return "Work"
	default:
		return fmt.Sprintf("%.8s", rev)
	}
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
	out, err := self.cmd.New(args).DontLog().RunForStdout()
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
