package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/tasks"
)

// Fork: the built-in view shows a working file as one of three comparisons, named by the tabs of
// the main view: Committed and Working (the default), Committed and Staged, and Staged and
// Working. Each comparison is a diff of two of the file's three versions (see workingFileSides).
// Its fallback is git's own diff of the same comparison. The Files panel renders it, and it is
// the only pane: the other pane is not shown for a working file in this view.

// renderBuiltinWorkingDiff renders the selected working file in the built-in view, and reports
// whether it did. It reports false for anything else, which Git's own diff keeps.
func (self *FilesController) renderBuiltinWorkingDiff(node *filetree.FileNode) bool {
	return renderWorkingFolderPage(self.c, node) || renderWorkingFileComparison(self.c, node)
}

// renderWorkingFileComparison draws the comparison of the selected file in the built-in view, from
// the file's editing session. It reports false when the built-in view doesn't show the selected file,
// which other content keeps. Other content would replace the edits, so it is asked about first; the
// node may be nil, when nothing is selected in Files.
func renderWorkingFileComparison(c *ControllerCommon, node *filetree.FileNode) bool {
	files := c.Contexts().Files
	if node == nil || !files.ShowsBuiltinDiff() {
		if session := files.EditSession(); session != nil && session.AnyModified() {
			files.GuardLeaving(func() { files.HandleRenderToMain() })
			return true
		}
		return false
	}
	session := files.EditSession()
	if session == nil || session.Path() != node.File.Path || session.Comparison() != files.Comparison() {
		if session != nil && session.AnyModified() {
			files.GuardLeaving(func() { renderWorkingFileComparison(c, node) })
			return true
		}
		session = filediff.NewEditSession(node.File.Path, files.Comparison())
		files.SetEditSession(session)
	}
	drawWorkingFile(c, session, node.File, pathsForDiffOf(c, node), nil, nil)
	return true
}

// viewPlace is where the main view was, put back over a redraw of the same content.
type viewPlace struct {
	origin, cursor int
}

// drawWorkingFile draws the comparison of a working file in the main view, from the session: the rows
// come from the session's edits, where a side has any, and from what the render reads of the others.
// The session takes what the render read, and the rows it drew, when the rows are on screen (see
// showWorkingFile). done, when set, is called then, so that the keys that changed the rows can wait
// for them; place, when set, puts the view back where it was.
func drawWorkingFile(c *ControllerCommon, session *filediff.EditSession, file *models.File, paths []string, done func(), place *viewPlace) {
	drawWorkingFileThen(c, session, file, paths, done, place, nil)
}

// drawWorkingFileThen is drawWorkingFile, with afterPaint, when set, called with the main view once the rows are
// on screen, after the session has taken what the render read.
func drawWorkingFileThen(c *ControllerCommon, session *filediff.EditSession, file *models.File, paths []string, done func(), place *viewPlace, afterPaint func(view *gocui.View)) {
	// Two files have no file of the repository, and nothing of git's but their own diff.
	if session.OfFiles() {
		drawFileComparison(c, session, done, place, afterPaint)
		return
	}
	tr := c.Tr
	comparison := session.Comparison()
	headUnborn := headIsUnbornToDraw(c)
	oldSide, newSide, staged := workingFileSides(file, comparison, headUnborn)

	// Explicit comparisons keep the pinned base through edits and reloads.
	r := c.Contexts().CommitFiles.Comparison
	if r != nil && r.Right == "" && c.Context().CurrentSide() == c.Contexts().CommitFiles {
		oldSide, newSide = comparisonSides(r, &models.CommitFile{Path: file.Path, PreviousPath: file.PreviousPath})
		staged = nil
	} else {
		r = nil
	}
	session.SetTitlePath(titlePathOf(oldSide, newSide))
	options := builtinDiffOptions(c)
	oldName, newName := comparisonSideNames(tr, comparison)
	options.NoChangesNote = fmt.Sprintf(tr.WorkingComparisonNoChanges, oldName, newName)
	if staged != nil {
		options.HiddenStagedNote = fmt.Sprintf(tr.WorkingComparisonHiddenStaged, comparisonLabel(tr, git_commands.ComparisonCommittedStaged))
	}
	options.Subtitle = newWorkingFileEditor(c).subtitle(session, options.Subtitle)
	if session.BothSidesEditable() {
		// The side the editing keys act on is drawn with its numbers in the text colour, in a side-by-side layout.
		active := session.Active()
		options.ActiveSide = &active
	}

	cmdObj := c.Git().WorkingTree.ComparisonDiffCmdObj(file, comparison, headUnborn, git_commands.DiffModeRaw, paths)
	title := comparisonLabel(tr, comparison)
	if r != nil {
		title = r.Label()
		if session.AnyModified() {
			title += "*"
		}
		cmdObj = c.Git().WorkingTree.RevisionDiff(r.RevisionComparison, paths, git_commands.DiffModeRaw)
		options.NoChangesNote = "No differences"
	}
	matcher := filediff.LineMatcher{IgnoreWhitespace: options.IgnoreWhitespace}
	version := session.Version()
	// What the render read is set on the UI thread, before the rows are drawn (the render reads them
	// before it writes any line), and is taken into the session at the paint that shows the rows.
	var load *types.FileDiffLoad
	var resolvedHead string
	var workerHead string
	task := &types.FileDiffTask{
		Key: fmt.Sprintf("working\x00%d\x00%s\x00%s\x00%d\x00%t",
			comparison, oldSide.Key(), newSide.Key(), options.Context, options.IgnoreWhitespace),
		Path:       newSide.Path,
		Old:        oldSide,
		New:        newSide,
		Staged:     staged,
		Reader:     newFileSideReader(c),
		Fallback:   cmdObj.GetCmd(),
		Options:    options,
		Working:    true,
		Tabs:       workingDiffHeader(c, session),
		HeaderPath: session.TitlePath(),
		TabIndex:   int(comparison),
		Edits:      editedSides(session),
		Prepare: func(task *types.FileDiffTask) error {
			if r != nil {
				workerHead = r.Left
				return nil
			}
			if headUnborn {
				workerHead = "Empty"
				return nil
			}
			hash, err := c.Git().Commit.ResolveRefCommitHash("HEAD")
			if err != nil {
				return err
			}
			workerHead = hash
			if task.Old.Source == types.FileInHead {
				task.Old.Source = types.FileInCommit
				task.Old.Rev = hash
			}
			return nil
		},
		Loaded: func(read types.FileDiffLoad) {
			head := workerHead
			c.OnUIThreadBackground(func() error {
				resolvedHead = head
				load = &read
				return nil
			})
		},
	}

	render := sessionRender{
		task:  task,
		title: title,
		shown: func(view *gocui.View) {
			session.SetHeadHash(resolvedHead)
			view.Tabs = workingDiffHeader(c, session)
			showWorkingFile(c, session, version, matcher, load)
		},
	}
	if r != nil {
		render.reviewed = func(reading *types.FileDiffLoad) {
			session.SetHeadHash(r.Left)
			showWorkingFile(c, session, version, matcher, reading)
		}
	}
	renderSession(c, render, done, place, afterPaint)
}

// sessionRender is one render of a session's sides.
type sessionRender struct {
	task  *types.FileDiffTask
	title string
	// shown is called at the paint that shows the rows, for the session to take what was read.
	shown func(view *gocui.View)
	// reviewed, when set, takes the reading in shown's place where the render may replace one
	// that another side panel has pending.
	reviewed func(*types.FileDiffLoad)
}

// renderSession draws a session's sides in the focused diff, or in the diff editor's pair while that
// has the focus.
func renderSession(c *ControllerCommon, render sessionRender, done func(), place *viewPlace, afterPaint func(view *gocui.View)) {
	task := render.task
	// Fork: while the diff editor has the focus, the render is of its pair. Its rows are read here, and the
	// editor draws its own lines once they are read (see the paint hook below), so the text the render
	// writes is only what the view holds for the moment.
	pair := c.MainViewPairs().Normal
	editing := c.Context().CurrentStatic().GetKey() == context.DIFF_EDITOR_CONTEXT_KEY
	if editing {
		pair = c.MainViewPairs().Editing
	}
	view := pair.Main.GetView()
	manager := c.GetOrCreateViewBufferManagerForView(view)
	// The hook is for this render's key only: when the render ends without its paint, the hook is
	// dropped, which adopts nothing and only releases the wait.
	release := func() {
		if done != nil {
			done()
		}
	}
	// A comparison can replace a pending render from another side panel.
	// Adopt the reading at the same paint as its review, after the old
	// panel's pending hooks have been discarded. Synchronous edit redraws
	// still need the release hook even if their task never paints.
	if render.reviewed != nil && !editing && done == nil && afterPaint == nil {
		task.Loaded = nil
		task.ReviewPaint = render.reviewed
	} else {
		manager.AddPaintHookForNextTask(task.Key, func() {
			render.shown(view)
			if editing {
				c.Contexts().DiffEditor.Redraw()
			}
			if afterPaint != nil {
				afterPaint(view)
			}
			release()
		}, release)
	}
	if place != nil && !editing && !manager.HasRestoreForNextTask() {
		manager.SetRestoreForNextTask(placeRestore(view, *place))
	}

	c.RenderToMainViews(types.RefreshMainOpts{
		Pair: pair,
		Main: &types.ViewUpdateOpts{
			Title:    render.title,
			SubTitle: task.Options.Subtitle,
			Task:     task,
		},
	})
}

// placeRestore puts the main view back where it was once the same content is drawn again. It waits
// for the lines that reach that place, as a render restore does.
func placeRestore(view *gocui.View, place viewPlace) *tasks.RenderRestore {
	height := view.InnerHeight()
	return &tasks.RenderRestore{
		FirstPaintReady: func() bool {
			return view.OffscreenLineCount() >= place.origin+height
		},
		Apply: func(swapIn func()) {
			swapIn()
			view.SetOrigin(view.OriginX(), place.origin)
			view.SetCursor(0, place.cursor)
		},
	}
}

// showWorkingFile shows the rows of a render of the session, on the UI thread at the paint that
// reveals them. The session takes what was read only when the rows were drawn from the edits it
// holds; a render of older edits leaves it alone, since the render of the newer edits follows it.
func showWorkingFile(c *ControllerCommon, session *filediff.EditSession, version uint64, matcher filediff.LineMatcher, load *types.FileDiffLoad) {
	if c.Contexts().Files.EditSession() != session {
		return
	}
	switch {
	case load == nil:
		session.HideRows()
	case load.Fallback:
		session.ShowUnavailable(version)
	default:
		session.Show(version, readingOfLoad(session, *load), matcher)
	}
}

// pathsForDiffOf returns the pathspec of a node's diff, as the Files panel makes it.
func pathsForDiffOf(c *ControllerCommon, node *filetree.FileNode) []string {
	files := c.Contexts().Files
	return diffPathsForNode(node.Raw(), files.GetRoot().Raw(), c.Model().Files, files.IsPathFiltered())
}

// editedSides returns the sides that have edits, as the render draws them in place of the file.
func editedSides(session *filediff.EditSession) [2]*filediff.Document {
	var edits [2]*filediff.Document
	for _, side := range []filediff.Side{filediff.SideOld, filediff.SideNew} {
		if session.Modified(side) {
			doc := session.Document(side)
			edits[side] = &doc
		}
	}
	return edits
}

// readingOfLoad maps what a render read of the two sides onto the session's index and working
// states. The index is the side that is the index's version, and the working file the other.
func readingOfLoad(session *filediff.EditSession, load types.FileDiffLoad) filediff.Reading {
	reading := filediff.Reading{Old: load.Old.Doc, New: load.New.Doc, Differ: load.Differ}
	for _, side := range []filediff.Side{filediff.SideOld, filediff.SideNew} {
		file := load.Old
		if side == filediff.SideNew {
			file = load.New
		}
		if file.Stat.Exists {
			reading.Modes[side] = file.Stat.Mode
		}
		if session.OfFiles() {
			reading.Files[side] = git_commands.SideContent{Exists: file.Stat.Exists, Text: file.Text}
		}
		if session.IsIndexSide(side) {
			reading.Index = indexEntryOf(session.Path(), file.Stat)
		}
		if session.IsWorkingSide(side) {
			reading.Working = git_commands.SideContent{Exists: file.Stat.Exists, Text: file.Text}
		}
	}
	return reading
}

// indexEntryOf returns the index's entry that a stat describes, or the zero entry when there is none.
func indexEntryOf(path string, stat types.FileStat) git_commands.TreeEntry {
	if !stat.Exists {
		return git_commands.TreeEntry{}
	}
	return git_commands.TreeEntry{Path: path, Mode: stat.Mode, Type: "blob", Object: stat.Object, Size: stat.Size}
}

// workingFileSides returns the two versions the comparison compares, and the index's version when
// the comparison is Committed and Working, which may hide the staged changes. The committed version
// is the file's previous path when a staged rename moved it, and it is absent while HEAD has no commit.
func workingFileSides(file *models.File, comparison git_commands.WorkingFileComparison, headUnborn bool) (
	oldSide types.FileRevision, newSide types.FileRevision, staged *types.FileRevision,
) {
	committed := types.FileRevision{Source: types.FileInHead, Path: file.Path}
	if file.PreviousPath != "" {
		committed.Path = file.PreviousPath
	}
	if headUnborn {
		committed.Source = types.FileAbsent
	}
	index := types.FileRevision{Source: types.FileInIndex, Path: file.Path}
	working := types.FileRevision{Source: types.FileInWorkingTree, Path: file.Path}

	switch comparison {
	case git_commands.ComparisonCommittedStaged:
		return committed, index, nil
	case git_commands.ComparisonStagedWorking:
		return index, working, nil
	default:
		return committed, working, &index
	}
}

// headIsUnborn reports whether the current branch has no commit yet, so that HEAD has no
// committed version of any file.
func headIsUnborn(c *ControllerCommon) bool {
	for _, branch := range c.Model().Branches {
		// A detached HEAD is a branch with no commit hash of its own, which is not an unborn one.
		if branch.Head {
			return branch.CommitHash == "" && !branch.DetachedHead
		}
	}
	return false
}

// headIsUnbornToDraw is headIsUnborn for what stays on screen. The branches may not be loaded yet, as when the
// first file is shown after the start, or may be from before the first commit, and nothing draws the file again
// when they arrive. So Git is asked, unless they have the current branch's commit.
func headIsUnbornToDraw(c *ControllerCommon) bool {
	for _, branch := range c.Model().Branches {
		if branch.Head && (branch.CommitHash != "" || branch.DetachedHead) {
			return false
		}
	}
	return !c.Git().Commit.HeadHasCommit()
}

// comparisonLabel names a comparison by the two versions it compares, such as Committed ↔ Working.
func comparisonLabel(tr *i18n.TranslationSet, comparison git_commands.WorkingFileComparison) string {
	oldName, newName := comparisonSideNames(tr, comparison)
	return fmt.Sprintf(tr.WorkingComparisonLabel, oldName, newName)
}

// comparisonSideNames returns the names of the two versions a comparison compares, the old one first.
func comparisonSideNames(tr *i18n.TranslationSet, comparison git_commands.WorkingFileComparison) (string, string) {
	switch comparison {
	case git_commands.ComparisonCommittedStaged:
		return tr.WorkingSideCommitted, tr.WorkingSideStaged
	case git_commands.ComparisonStagedWorking:
		return tr.WorkingSideStaged, tr.WorkingSideWorking
	default:
		return tr.WorkingSideCommitted, tr.WorkingSideWorking
	}
}
