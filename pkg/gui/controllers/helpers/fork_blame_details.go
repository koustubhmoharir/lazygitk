package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the details pane of the blame view shows the commit of the selected line: its message, and
// its diff of the file as the path had there, through the diff renderer, as a whole commit's diff is
// shown. A line not committed yet says so. The pane follows the cursor, and it is drawn again only
// when the commit or the path changes.

const blameUncommittedKey = "uncommitted"

// ShowDetails draws the details pane for the selected line, unless it already shows that line's commit.
func (self *BlameHelper) ShowDetails() {
	result := self.context().Result()
	if result == nil || len(result.Lines) == 0 {
		return
	}
	index := min(self.context().GetViewTrait().SelectedLineIdx(), len(result.Lines)-1)
	line := result.Lines[index]

	if line.CommitHash == "" {
		if self.detailsKey == blameUncommittedKey {
			return
		}
		self.detailsKey = blameUncommittedKey
		self.drawDetails(types.NewRenderStringTask(self.c.Tr.BlameUncommittedDetails))
		return
	}

	// A commit that renamed the file has the file's old path too, so that git shows the rename rather than
	// the whole file as added.
	paths := []string{line.Path}
	if previous, ok := result.Commits[line.CommitHash].Previous[line.Path]; ok && previous.Path != line.Path {
		paths = append(paths, previous.Path)
	}
	key := line.CommitHash + "\x00" + line.Path + "\x00" + paths[len(paths)-1]
	if key == self.detailsKey {
		return
	}
	self.detailsKey = key
	// The diff is shown as git renders a commit's diff: with the renderer the user chose, which is what
	// MainViewDiffMode gives the other diffs as well.
	mode := git_commands.DiffModeRendered
	cmd := self.c.Git().Commit.ShowCmdObj(line.CommitHash, paths, mode).GetCmd()
	self.drawDetails(types.NewMainViewDiffTask(cmd, mode))
}

// drawDetails sets the details pane's task, which is the normal secondary pane of the blame view.
func (self *BlameHelper) drawDetails(task types.UpdateTask) {
	self.c.RenderToMainViews(types.RefreshMainOpts{
		Pair:      self.c.MainViewPairs().Blame,
		KeepMain:  true,
		Secondary: self.detailsPane(task),
	})
}

func (self *BlameHelper) detailsPane(task types.UpdateTask) *types.ViewUpdateOpts {
	return &types.ViewUpdateOpts{Title: self.c.Tr.BlameDetailsTitle, Task: task}
}
