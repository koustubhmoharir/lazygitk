package helpers

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/blame"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: the blame view shows, for each line of a version of a file, the commit that last changed it.
// The stack of blames it shows is in the blame context (see pkg/gui/blame); this helper opens, draws
// and steps back through them. The blame is read by the render (see fork_blame_task.go), and its
// details pane shows the commit of the selected line (see fork_blame_details.go).

// BlameHelper opens and draws the blame view.
type BlameHelper struct {
	c *HelperCommon
	// detailsKey is the commit and path that the details pane shows, so that moving the cursor
	// within one commit's lines does not draw it again.
	detailsKey string
	// key is the blame that the context holds: the one on top of the stack, once it has been asked for.
	// A result of another blame is not kept, nor drawn.
	key string
	// titles holds the commit titles of the blames drawn, so that a redraw does not run git for them.
	titles map[string]string
	// painted is the key of the blame whose text the view holds, "" when the view holds none that is
	// valid, as while a blame loads.
	painted string
}

func NewBlameHelper(c *HelperCommon) *BlameHelper {
	return &BlameHelper{c: c}
}

func (self *BlameHelper) context() *context.BlameContext {
	return self.c.Contexts().Blame
}

// blameKey tells one blame from another: the version and the options it is read with.
func blameKey(version blame.Version, options git_commands.BlameOptions) string {
	return fmt.Sprintf("blame\x00%d\x00%s\x00%s\x00%t\x00%t", version.Kind, version.Commit, version.Path, options.IgnoreWhitespace, options.DetectMoves)
}

// Open shows the blame of a version as the first blame in the stack, at the given line counted from
// 1, and focuses it. The focus moves from the pane the blame was opened in, which Escape returns to.
func (self *BlameHelper) Open(version blame.Version, line int) {
	self.context().Stack().Clear()
	self.context().SetOriginStack(self.c.Context().Stack())
	self.key = ""
	self.painted = ""
	// The origin is set when the blame is drawn, from the view's height, to centre the line.
	self.context().Stack().Push(blame.Frame{Version: version, Cursor: max(line-1, 0), Origin: -1})
	self.c.Context().Push(self.context(), types.OnFocusOpts{})
}

// Show draws the blame on top of the stack, as the view's content and its details pane. It reads the
// blame from git, as it is when the blame gets the focus.
func (self *BlameHelper) Show() {
	self.show(true)
}

// Refresh draws the blame on top again, read from git again, as after F5 or a change of its options. The
// line it is at stays selected.
func (self *BlameHelper) Refresh() {
	self.show(true)
}

// Redraw draws the blame on top again from the result it already has, when only the view changed, as
// after a resize or a change of the main view. Git is not run again.
func (self *BlameHelper) Redraw() {
	self.show(false)
}

// RefreshIfFocused draws the blame again when the blame view has the focus. A reload of the repository
// may have changed the file it is of.
func (self *BlameHelper) RefreshIfFocused() {
	if self.c.Context().Current().GetKey() == context.BLAME_CONTEXT_KEY {
		self.Refresh()
	}
}

// show draws the blame on top. When it is a different blame from the one held, the blame loads, and the
// view shows the loading text meanwhile. A reload of the blame the view holds keeps the line it is at.
// A blame that is not fresh and is held uses its result without running git.
func (self *BlameHelper) show(fresh bool) {
	frame, ok := self.context().Stack().Top()
	if !ok {
		return
	}
	options := self.options()
	key := blameKey(frame.Version, options)
	self.detailsKey = ""
	reload := key == self.painted

	var cached *git_commands.BlameResult
	if key != self.key {
		self.key = key
		self.context().SetResult(nil)
	} else if !fresh {
		cached = self.context().Result()
	}
	loading := ""
	if !reload {
		self.painted = ""
		loading = self.c.Tr.BlameLoading
	}

	self.c.RenderToMainViews(types.RefreshMainOpts{
		Pair: self.c.MainViewPairs().Blame,
		Main: &types.ViewUpdateOpts{
			Title: self.title(frame.Version),
			Task:  self.task(frame, key, options, cached, loading, reload),
		},
		// Reserve both panes while Git loads. Removing the details pane would
		// change the blame width, triggering another resize as soon as it returns.
		Secondary: self.detailsPane(types.NewRenderStringTask("")),
	})
}

// ResizeTask reflows only the lines already shown. Running the full show path
// here would clear the details and restart their Git command on every resize.
func (self *BlameHelper) ResizeTask() *types.BlameTask {
	frame, ok := self.context().Stack().Top()
	result := self.context().Result()
	if !ok || result == nil {
		return nil
	}
	options := self.options()
	key := blameKey(frame.Version, options)
	if key != self.painted || key != self.key {
		return nil
	}
	return self.task(frame, key, options, result, "", true)
}

// SaveTop records the line and scroll position of the view in the blame on top, so that a blame
// stepped back to is put where it was left. It does nothing unless the view holds the top's text.
func (self *BlameHelper) SaveTop() {
	top, ok := self.context().Stack().Top()
	if !ok || self.painted != blameKey(top.Version, self.options()) {
		return
	}
	view := self.c.Views().Blame
	self.context().Stack().SetTop(self.context().GetViewTrait().SelectedLineIdx(), view.OriginY())
}

// StepBack returns to the blame before the one shown, at the line it was left at. When the blame
// shown is the first, it leaves the blame: the pane the blame was opened from is focused again, with
// what it showed.
func (self *BlameHelper) StepBack() {
	self.SaveTop()
	if _, ok := self.context().Stack().StepBack(); ok {
		self.Show()
		return
	}
	self.Exit()
}

// Exit leaves the blame for the pane it was opened from, which is focused again with what it showed. The
// context stack is put back as the blame found it: a side pane entered from the blame has replaced it.
func (self *BlameHelper) Exit() {
	stack := self.context().OriginStack()
	self.Leave()
	if len(stack) == 0 {
		self.c.Context().Pop()
		return
	}
	for _, c := range stack {
		self.c.Context().Push(c, types.OnFocusOpts{})
	}
	origin := stack[len(stack)-1]
	// The main view showed what the blame of a line led to, so the pane's own content is drawn again.
	if origin.GetKind() == types.MAIN_CONTEXT {
		origin.HandleRenderToMain()
	}
}

// Leave forgets the blames, since the focus has moved to a pane that is not part of them. The commit
// files list is put back as it was before the blame entered it.
func (self *BlameHelper) Leave() {
	self.restoreCommitFiles()
	self.context().Stack().Clear()
	self.context().SetOriginStack(nil)
	self.context().SetResult(nil)
	self.key = ""
	self.painted = ""
	self.detailsKey = ""
	self.titles = nil
}

// restoreCommitFiles puts back the commit files list that the blame entered for a commit, if it did.
func (self *BlameHelper) restoreCommitFiles() {
	state := self.context().SavedCommitFiles()
	if state == nil {
		return
	}
	self.context().SetSavedCommitFiles(nil)
	self.c.Contexts().CommitFiles.Restore(*state)
	self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.COMMIT_FILES}})
}

// task returns the render of a frame's blame. A held blame is not read again when cached is given, but
// is drawn again, as after a resize.
func (self *BlameHelper) task(frame blame.Frame, key string, options git_commands.BlameOptions, cached *git_commands.BlameResult, loading string, reload bool) *types.BlameTask {
	version := frame.Version
	return &types.BlameTask{
		Key:          key,
		Path:         version.Path,
		NotCommitted: self.c.Tr.BlameNotCommitted,
		Binary:       self.c.Tr.BlameBinaryFile,
		Loading:      loading,
		Load: func() (git_commands.BlameResult, error) {
			if cached != nil {
				return *cached, nil
			}
			return self.load(version, options)
		},
		Shown: func(result git_commands.BlameResult, err error, previous types.BlamePosition) {
			self.shown(frame, key, reload, previous, result, err)
		},
	}
}

// shown runs on the UI thread once the blame of a frame is drawn. A blame that is no longer the one
// held is superseded, and is not kept. A reload keeps the position the view was at when it was drawn;
// a new blame is at the frame's line, centred when the frame asks for it.
func (self *BlameHelper) shown(frame blame.Frame, key string, reload bool, previous types.BlamePosition, result git_commands.BlameResult, err error) {
	if !blame.Current(key, self.key) {
		return
	}
	if err != nil {
		// Nothing is drawn for the details of a blame that failed, so an earlier commit's are not kept.
		self.context().SetResult(nil)
		self.painted = ""
		self.detailsKey = ""
		self.drawDetails(types.NewRenderStringTask(""))
		return
	}
	self.context().SetResult(&result)
	self.painted = key

	view := self.c.Views().Blame
	cursor, origin := blame.DrawnPosition(reload, frame.Cursor, frame.Origin, previous.Cursor, previous.Origin,
		len(result.Lines), view.InnerHeight())
	view.SetOriginY(origin)
	view.SetCursorY(cursor - origin)
	self.context().Stack().SetTop(cursor, origin)
	self.ShowDetails()
}

// options returns the options the blame is read with. Ignoring whitespace is the option the diffs
// share; detecting moved lines is the blame's own, and stays for the session.
func (self *BlameHelper) options() git_commands.BlameOptions {
	return git_commands.BlameOptions{
		IgnoreWhitespace: self.c.UserConfig().Git.IgnoreWhitespaceInDiffView,
		DetectMoves:      self.context().DetectMoves(),
	}
}

// load reads the blame of a version. A binary file is not blamed: its text is not lines, so the view
// says so instead. The index's version is blamed as text, since it is not a commit.
func (self *BlameHelper) load(version blame.Version, options git_commands.BlameOptions) (git_commands.BlameResult, error) {
	text, err := self.versionText(version)
	if err != nil {
		return git_commands.BlameResult{}, err
	}
	if utils.LooksBinary(text) {
		return git_commands.BlameResult{}, types.ErrBlameBinary
	}
	blameCommands := self.c.Git().Blame
	switch version.Kind {
	case blame.KindCommit:
		return blameCommands.BlameAtCommit(version.Path, version.Commit, options)
	case blame.KindWorking:
		return blameCommands.BlameWorkingFile(version.Path, options)
	default:
		return blameCommands.BlameText(version.Path, text, options)
	}
}

// indexText returns the index's version of a path, with the line endings of the working tree (as
// autocrlf would check it out). A path the index has no entry for is empty.
func (self *BlameHelper) indexText(path string) (string, error) {
	entry, err := self.c.Git().WorkingTree.IndexEntry(path)
	if err != nil || entry.Path == "" {
		return "", err
	}
	return self.c.Git().WorkingTree.FilteredBlob(entry.Object, path)
}

// versionText returns the text of a version. A commit's version is the file as the commit has it, from
// git; the working file is read from disk; and the index's version is the index's blob, in working-tree
// form.
func (self *BlameHelper) versionText(version blame.Version) (string, error) {
	switch version.Kind {
	case blame.KindCommit:
		return self.c.Git().Commit.ShowFileContentCmdObj(version.Commit, version.Path).RunWithOutput()
	case blame.KindWorking:
		content, err := os.ReadFile(filepath.Join(self.c.Git().RepoPaths.WorktreePath(), version.Path))
		return string(content), err
	default:
		return self.indexText(version.Path)
	}
}

// title returns the view's title for a version: the path and the version, which is the working file,
// the index, or a commit's short hash and subject.
func (self *BlameHelper) title(version blame.Version) string {
	var name string
	switch version.Kind {
	case blame.KindWorking:
		name = self.c.Tr.BlameWorkingFile
	case blame.KindStaged:
		name = self.c.Tr.BlameStagedFile
	default:
		name = self.commitTitle(version.Commit)
	}
	return fmt.Sprintf(self.c.Tr.BlameTitle, version.Path, name)
}

// commitTitle names a commit by its short hash and its subject. The title is kept until the blame is left,
// so that a redraw does not read the subject again.
func (self *BlameHelper) commitTitle(hash string) string {
	if title, ok := self.titles[hash]; ok {
		return title
	}
	title := hash
	if subject, err := self.c.Git().Commit.GetCommitSubject(hash); err == nil {
		title = fmt.Sprintf("%s %s", utils.ShortHash(hash), subject)
	}
	if self.titles == nil {
		self.titles = map[string]string{}
	}
	self.titles[hash] = title
	return title
}
