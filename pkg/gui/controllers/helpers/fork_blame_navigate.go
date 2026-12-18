package helpers

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/blame"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: the two ways the blame view goes on from a line: to the commit it comes from, and to the
// version of the file before that commit, where the line is blamed again.

// SelectedLine returns the blame's line that the cursor is on, and false when there is no blame.
func (self *BlameHelper) SelectedLine() (int, git_commands.BlameLine, bool) {
	result := self.context().Result()
	if result == nil || len(result.Lines) == 0 {
		return 0, git_commands.BlameLine{}, false
	}
	index := min(self.context().GetViewTrait().SelectedLineIdx(), len(result.Lines)-1)
	return index, result.Lines[index], true
}

// PreviousVersion returns the version that the line at index had before the commit that last changed it,
// and the index of the line there. An uncommitted line's previous version is the one git gives it, which is
// HEAD's version of the file under the path it had there; the line is matched against the blamed lines, at
// its own index. A committed line is matched against the file as its commit has it, at the line's number
// there, since the blame may hold the line from another file or at another place. Line endings are not
// compared.
func (self *BlameHelper) PreviousVersion(index int) (blame.Version, int, error) {
	result := self.context().Result()
	line := result.Lines[index]

	var previous git_commands.BlamePrevious
	var newer []string
	newerIndex := index
	if line.CommitHash == "" {
		if line.Previous == nil {
			return blame.Version{}, 0, errors.New(self.c.Tr.BlameNoHeadReason)
		}
		previous = *line.Previous
		newer = make([]string, len(result.Lines))
		for i, blamed := range result.Lines {
			newer[i] = blamed.Text
		}
	} else {
		previous = result.Commits[line.CommitHash].Previous[line.Path]
		text, err := self.versionText(blame.Version{Kind: blame.KindCommit, Commit: line.CommitHash, Path: line.Path})
		if err != nil {
			return blame.Version{}, 0, err
		}
		newer = strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
		newerIndex = line.Number - 1
	}
	version := blame.Version{Kind: blame.KindCommit, Commit: previous.Hash, Path: previous.Path}
	older, err := self.versionText(version)
	if err != nil {
		return blame.Version{}, 0, err
	}
	previousIndex, _ := blame.PreviousIndex(older, newer, newerIndex)
	return version, previousIndex, nil
}

// commitOf returns the loaded commit with the hash, so that the list shows its subject; a commit that is
// not loaded is given by its hash alone.
func (self *BlameHelper) commitOf(hash string) models.Ref {
	for _, commit := range self.c.Model().Commits {
		if commit.Hash() == hash {
			return commit
		}
	}
	return models.NewCommit(&utils.StringPool{}, models.NewCommitOpts{Hash: hash})
}

// originTitlePrefix returns the title prefix of the pane the blame was opened from.
func (self *BlameHelper) originTitlePrefix() string {
	if origin := self.context().Origin(); origin != nil && origin.GetView() != nil {
		return origin.GetView().TitlePrefix
	}
	return ""
}

// ShowPrevious draws the version of the file from before the line's commit, with the line selected,
// as a blame of its own on top of the stack. Escape returns to the blame of the line.
func (self *BlameHelper) ShowPrevious(index int) error {
	version, line, err := self.PreviousVersion(index)
	if err != nil {
		return err
	}
	self.SaveTop()
	self.context().Stack().Push(blame.Frame{Version: version, Cursor: line, Origin: -1})
	self.Show()
	return nil
}

// OpenCommitFiles lists the files that the line's commit changed, with the blamed file selected. The
// list is entered from the blame, so that Escape there returns to the blame at the same line.
func (self *BlameHelper) OpenCommitFiles(line git_commands.BlameLine) {
	commitFiles := self.c.Contexts().CommitFiles
	// The list as it is now is put back when the blame is left, since the blame enters it for another commit.
	if self.context().SavedCommitFiles() == nil && commitFiles.HasCommit() {
		state := commitFiles.State()
		self.context().SetSavedCommitFiles(&state)
	}
	commitFiles.Enter(context.CommitFilesEntry{
		Ref:         self.commitOf(line.CommitHash),
		FullListing: false,
		CanRebase:   false,
		Parent:      self.context(),
		WindowName:  "commits",
		TitlePrefix: self.originTitlePrefix(),
	})

	self.c.Refresh(types.RefreshOptions{
		Scope: []types.RefreshableView{types.COMMIT_FILES},
		Then: func() error {
			showRootItem := self.c.UserConfig().Gui.ShowRootItemInFileTree
			commitFiles.CommitFileTreeViewModel.SelectPath(filepath.ToSlash(line.Path), showRootItem)
			self.c.Context().Push(commitFiles, types.OnFocusOpts{})
			return nil
		},
	})
}
