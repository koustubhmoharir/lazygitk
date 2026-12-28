package controllers

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: n f compares two files on disk, n s two typed texts and n d two directories, in a
// workspace of their own (see context/fork_file_comparison.go, and fork_dir_comparison.go for
// the directories). The sides are edited, saved and left as a working file's
// sides are, by the same editor and questions; a typed side gets a file when it is first saved.
// None of it needs a repository, so nothing here may use c.Git() without checking it.

// AttachFileComparison gives the Status panel what the focused diff of a comparison acts on, and
// sets the question about unsaved edits, which the Files panel's controller sets in a repository.
func AttachFileComparison(c *ControllerCommon) {
	c.Contexts().Status.SetComparisonSource(&fileComparisonActions{c: c})
	c.Contexts().Files.SetLeaveGuard(newWorkingFileLeave(c).guard)
}

// DrawFileComparison draws the open comparison's diff, for the Status panel, which owns that of
// two files. That of two directories draws its own.
func DrawFileComparison(c *ControllerCommon) {
	if session := c.Contexts().Files.EditSession(); session != nil && !c.Contexts().Status.ComparingDirectories() {
		drawFileComparison(c, session, nil, nil, nil)
	}
}

// PromptForFileComparison asks for the two files, and opens their comparison.
func PromptForFileComparison(c *ControllerCommon) error {
	return promptForComparedPaths(c, comparedPaths{
		leftTitle:  c.Tr.FileComparisonLeftPrompt,
		rightTitle: c.Tr.FileComparisonRightPrompt,
		same:       c.Tr.FileComparisonSameFile,
		unusable:   unusableFileReason,
		open:       openFileComparison,
	})
}

// comparedPaths is how the two paths of a comparison are asked for.
type comparedPaths struct {
	leftTitle, rightTitle string
	// same says that the two paths are one.
	same        string
	directories bool
	// unusable says why a path can't be compared, or "" when it can.
	unusable func(c *ControllerCommon, path string) string
	open     func(c *ControllerCommon, left string, right string)
}

// promptForComparedPaths asks for the left and the right path, and opens their comparison.
func promptForComparedPaths(c *ControllerCommon, asked comparedPaths) error {
	root, err := pathPromptRoot(c)
	if err != nil {
		return err
	}

	var askLeft func(input string)
	var askRight func(leftInput string, left string, input string)
	askLeft = func(input string) {
		c.Helpers().Repos.PromptForFilePath(helpers.FilePathPrompt{
			Title:           asked.leftTitle,
			Input:           input,
			Root:            root,
			DirectoriesOnly: asked.directories,
			Confirm: func(input string) error {
				path := helpers.ResolvePromptPath(input, root)
				if reason := asked.unusable(c, path); reason != "" {
					c.ErrorToast(reason)
					askLeft(input)
					return nil
				}
				parent := strings.TrimSuffix(filepath.Dir(path), string(filepath.Separator))
				askRight(input, path, parent+string(filepath.Separator))
				return nil
			},
		})
	}
	askRight = func(leftInput string, left string, input string) {
		c.Helpers().Repos.PromptForFilePath(helpers.FilePathPrompt{
			Title:           asked.rightTitle,
			Input:           input,
			Root:            root,
			DirectoriesOnly: asked.directories,
			Cancel: func() error {
				askLeft(leftInput)
				return nil
			},
			Confirm: func(input string) error {
				path := helpers.ResolvePromptPath(input, root)
				reason := asked.unusable(c, path)
				if reason == "" && sameFile(left, path) {
					reason = asked.same
				}
				if reason != "" {
					c.ErrorToast(reason)
					askRight(leftInput, left, input)
					return nil
				}
				asked.open(c, left, path)
				return nil
			},
		})
	}
	askLeft("")
	return nil
}

// OpenScratchComparison opens the comparison of two empty sides, which have no files yet.
func OpenScratchComparison(c *ControllerCommon) {
	openFileComparison(c, "", "")
}

// pathPromptRoot is what a relative path typed for a comparison is relative to: the worktree, or
// the launch directory without a repository.
func pathPromptRoot(c *ControllerCommon) (string, error) {
	if git := c.Git(); git != nil {
		return git.RepoPaths.WorktreePath(), nil
	}
	return os.Getwd()
}

// saveSideAs asks for the file of a side that has none, saves the side to it, and calls done. The
// prompt opens again, with input, for as long as the typed path can't be saved to. Escape calls
// keep.
func (e workingFileEditor) saveSideAs(session *filediff.EditSession, side filediff.Side, input string, done func(), keep func()) {
	c := e.c
	root, err := pathPromptRoot(c)
	if err != nil {
		c.ErrorToast(err.Error())
		keep()
		return
	}
	again := func(input string) { e.saveSideAs(session, side, input, done, keep) }
	c.Helpers().Repos.PromptForFilePath(helpers.FilePathPrompt{
		Title: fmt.Sprintf(c.Tr.ScratchSaveAsPrompt, fileSideName(c.Tr, session, side)),
		Input: input,
		Root:  root,
		Cancel: func() error {
			keep()
			return nil
		},
		Confirm: func(input string) error {
			path := helpers.ResolvePromptPath(input, root)
			reason := unsavableFileReason(c, input, path)
			if other := session.FilePath(1 - side); reason == "" && other != "" && (other == path || sameFile(other, path)) {
				reason = c.Tr.ScratchOtherSidesFile
			}
			if reason != "" {
				c.ErrorToast(reason)
				again(input)
				return nil
			}
			write := func(overwrite bool) {
				doc := session.Document(side)
				content := git_commands.SideContent{Exists: true, Text: doc.Content()}
				state, err := git_commands.SaveDiskFile(path, content, git_commands.SideContent{}, "100644", overwrite)
				if err != nil {
					c.ErrorToast(err.Error())
					again(input)
					return
				}
				session.SavedAs(side, path, state)
				done()
			}
			if _, err := os.Stat(path); err != nil {
				write(false)
				return nil
			}
			c.Confirm(types.ConfirmOpts{
				Title:  c.Tr.ScratchOverwriteTitle,
				Prompt: utils.ResolvePlaceholderString(c.Tr.ScratchOverwritePrompt, map[string]string{"path": path}),
				HandleConfirm: func() error {
					write(true)
					return nil
				},
				HandleClose: func() error {
					again(input)
					return nil
				},
			})
			return nil
		},
	})
}

// unsavableFileReason says why the path, typed as input, can't name the file a side is saved to,
// or "" when it can.
func unsavableFileReason(c *ControllerCommon, input string, path string) string {
	reason := func(format string, path string) string {
		return utils.ResolvePlaceholderString(format, map[string]string{"path": path})
	}
	// The rows of the diff state the path, which a control character would break.
	if strings.ContainsFunc(path, unicode.IsControl) {
		return reason(c.Tr.FileComparisonControlCharacter, path)
	}
	// A path that ends in a separator names a directory.
	dir := filepath.Dir(path)
	if os.IsPathSeparator(input[len(input)-1]) {
		dir = path
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return reason(c.Tr.ScratchNoSuchDirectory, dir)
	}
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		// A link to nothing exists, and is not written through.
		if _, err := os.Lstat(path); err == nil {
			return reason(c.Tr.FileComparisonNotRegular, path)
		}
		return ""
	}
	if err != nil {
		return err.Error()
	}
	if info.IsDir() {
		return reason(c.Tr.ScratchIsDirectory, path)
	}
	if !info.Mode().IsRegular() {
		return reason(c.Tr.FileComparisonNotRegular, path)
	}
	return ""
}

// unusableFileReason says why the file at path can't be compared, or "" when it can.
func unusableFileReason(c *ControllerCommon, path string) string {
	reason := func(format string) string {
		return utils.ResolvePlaceholderString(format, map[string]string{"path": path})
	}
	// The rows of the diff state the path, which a control character would break.
	if strings.ContainsFunc(path, unicode.IsControl) {
		return reason(c.Tr.FileComparisonControlCharacter)
	}
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return reason(c.Tr.FileComparisonNoSuchFile)
	}
	if err != nil {
		return err.Error()
	}
	// Opening a pipe would wait for a writer, so the kind is checked first.
	if !info.Mode().IsRegular() {
		return reason(c.Tr.FileComparisonNotRegular)
	}
	file, err := os.Open(path)
	if err != nil {
		return err.Error()
	}
	_ = file.Close()
	return ""
}

func sameFile(a string, b string) bool {
	aInfo, aErr := os.Stat(a)
	bInfo, bErr := os.Stat(b)
	return aErr == nil && bErr == nil && os.SameFile(aInfo, bInfo)
}

// openFileComparison shows the workspace of the two files, with the diff editor on them when they
// can be edited. An empty path is a side with no file.
func openFileComparison(c *ControllerCommon, left string, right string) {
	files := c.Contexts().Files
	enterComparison(c, nil, func() {
		session := filediff.NewFilePairSession(left, right)
		files.SetEditSession(session)
		c.Context().Push(c.Contexts().Normal, types.OnFocusOpts{})
		// The editor opens once the files are on screen. The change of layout draws them again, so
		// it is whichever render reads them first that opens it.
		c.Contexts().Status.AwaitEditor()
		drawFileComparison(c, session, nil, nil, nil)
	})
}

// enterComparison takes the screen for a comparison that pane owns, or Status when pane is nil,
// after the question about unsaved edits, and calls open to show it.
func enterComparison(c *ControllerCommon, pane types.Context, open func()) {
	c.Contexts().Files.GuardLeaving(func() {
		state := c.State().GetRepoState()
		c.Contexts().Status.StartComparing(context.ScreenBeforeComparison{
			ScreenMode:       state.GetScreenMode(),
			ScreenModeArea:   state.GetScreenModeArea(),
			ShowExtrasWindow: c.State().GetShowExtrasWindow(),
		}, pane)
		state.SetScreenModeInArea(types.SCREEN_NORMAL, types.SCREEN_AREA_MAIN)
		c.State().SetShowExtrasWindow(false)
		open()
	})
}

// openEditorOnComparison opens the diff editor at the start of the right side, unless the files
// can't be typed into.
func openEditorOnComparison(c *ControllerCommon, session *filediff.EditSession) {
	if !session.CanEdit() {
		return
	}
	session.SetTabWidth(filediff.DisplayTabWidth(c.UserConfig().Gui.TabWidth, session.Document(filediff.SideOld).Lines, session.Document(filediff.SideNew).Lines))
	c.Contexts().DiffEditor.SetOpenRow(0)
	c.Context().Push(c.Contexts().DiffEditor, types.OnFocusOpts{})
	c.Contexts().DiffEditor.Redraw()
}

// LeaveFileComparison closes the comparison, after the question about unsaved sides, and then
// calls then, which moves the focus. Cancel keeps the comparison and calls nothing.
func LeaveFileComparison(c *ControllerCommon, then func()) {
	files := c.Contexts().Files
	files.GuardLeaving(func() {
		if c.Contexts().Status.ComparingDirectories() {
			closeDirComparison(c)
		}
		before := c.Contexts().Status.StopComparing()
		files.SetEditSession(nil)
		c.State().GetRepoState().SetScreenModeInArea(before.ScreenMode, before.ScreenModeArea)
		c.State().SetShowExtrasWindow(before.ShowExtrasWindow)
		then()
	})
}

// drawFileComparison draws the diff of the session's two sides, as drawWorkingFileThen draws a
// working file's. git's diff of the two is shown for files that have no rows.
func drawFileComparison(c *ControllerCommon, session *filediff.EditSession, done func(), place *viewPlace, afterPaint func(view *gocui.View)) {
	oldSide, newSide := comparisonRevision(c, session, filediff.SideOld), comparisonRevision(c, session, filediff.SideNew)
	options := builtinDiffOptions(c)
	options.NoChangesNote = c.Tr.FileComparisonNoDifferences
	if oldSide.Source == types.FileUntitled || newSide.Source == types.FileUntitled {
		options.NoChangesNote = c.Tr.ScratchNoDifferences
	}
	options.Subtitle = newWorkingFileEditor(c).subtitle(session, options.Subtitle)
	active := session.Active()
	options.ActiveSide = &active

	matcher := filediff.LineMatcher{IgnoreWhitespace: options.IgnoreWhitespace}
	version := session.Version()
	var load *types.FileDiffLoad
	task := &types.FileDiffTask{
		// Saving a side as a file renames it, and the view keeps its place.
		Key:      fmt.Sprintf("files\x00%p\x00%d\x00%t", session, options.Context, options.IgnoreWhitespace),
		Path:     comparisonRowsPath(session),
		Old:      oldSide,
		New:      newSide,
		Reader:   newFileSideReader(c),
		Fallback: fileComparisonCmd(c, oldSide, newSide, options).GetCmd(),
		Options:  options,
		Working:  true,
		Edits:    editedSides(session),
		Loaded: func(read types.FileDiffLoad) {
			c.OnUIThreadBackground(func() error {
				load = &read
				return nil
			})
		},
	}
	renderSession(c, sessionRender{
		task:  task,
		title: fileComparisonTitle(c.Tr, session),
		shown: func(*gocui.View) {
			showWorkingFile(c, session, version, matcher, load)
			// A render that was replaced before it read anything has its hook run at the paint of
			// the one that replaced it, and says nothing.
			if load != nil && c.Contexts().Status.TakeAwaitedEditor() {
				openEditorOnComparison(c, session)
			}
		},
	}, done, place, afterPaint)
}

// comparisonRevision is what the render reads for a side.
func comparisonRevision(c *ControllerCommon, session *filediff.EditSession, side filediff.Side) types.FileRevision {
	if path := session.FilePath(side); path != "" {
		revision := types.FileRevision{Source: types.FileOnDisk, Path: path}
		if c.Contexts().Status.ComparingDirectories() {
			revision.Root = c.Contexts().DirDiff.Roots[side]
		}
		return revision
	}
	return types.FileRevision{Source: types.FileUntitled}
}

// comparisonRowsPath is the path that the rows state, which they need even while neither side has
// a file.
func comparisonRowsPath(session *filediff.EditSession) string {
	return cmp.Or(session.Path(), string(filepath.Separator)+"untitled")
}

// fileComparisonCmd is git's own diff of the two files, which needs no repository. Its exit code
// of 1 for files that differ is not looked at, as for any diff that is shown.
func fileComparisonCmd(c *ControllerCommon, left types.FileRevision, right types.FileRevision, options types.FileDiffOptions) *oscommands.CmdObj {
	args := git_commands.NewGitCmd("diff").
		Arg("--no-index", "--no-ext-diff", "--no-textconv", "--color=always").
		ArgIf(options.Context >= 0, fmt.Sprintf("--unified=%d", options.Context)).
		ArgIf(options.IgnoreWhitespace, "--ignore-all-space")
	if left.Root != "" {
		return c.OS().Cmd.New(dirEntryDiffArgs(args, left, right)).DontLog()
	}
	// git compares links rather than what they point at. A side with no file is empty.
	resolve := func(side types.FileRevision) string {
		if side.Source == types.FileUntitled {
			return os.DevNull
		}
		if target, err := filepath.EvalSymlinks(side.Path); err == nil {
			return target
		}
		return side.Path
	}
	return c.OS().Cmd.New(args.Arg("--", resolve(left), resolve(right)).ToArgv()).DontLog()
}

// fileComparisonTitle names both sides, each marked when it has unsaved edits.
func fileComparisonTitle(tr *i18n.TranslationSet, session *filediff.EditSession) string {
	name := func(side filediff.Side) string {
		if session.Modified(side) {
			return fileSideName(tr, session, side) + "*"
		}
		return fileSideName(tr, session, side)
	}
	return name(filediff.SideOld) + " ↔ " + name(filediff.SideNew)
}

// fileSideName names one side of the comparison apart from the other.
func fileSideName(tr *i18n.TranslationSet, session *filediff.EditSession, side filediff.Side) string {
	if session.FilePath(side) == "" {
		if side == filediff.SideOld {
			return tr.ScratchUntitledLeft
		}
		return tr.ScratchUntitledRight
	}
	left, right := shortPathNames(session.FilePath(filediff.SideOld), session.FilePath(filediff.SideNew))
	if side == filediff.SideOld {
		return left
	}
	return right
}

// shortPathNames returns the shortest ends of two different paths that tell them apart: their file
// names, or those with as many directories as it takes.
func shortPathNames(a string, b string) (string, string) {
	aParts := strings.Split(filepath.ToSlash(a), "/")
	bParts := strings.Split(filepath.ToSlash(b), "/")
	for n := 1; ; n++ {
		aName := strings.Join(aParts[max(len(aParts)-n, 0):], "/")
		bName := strings.Join(bParts[max(len(bParts)-n, 0):], "/")
		if aName != bName || n >= max(len(aParts), len(bParts)) {
			return aName, bName
		}
	}
}

// fileComparisonActions is what the focused diff of a comparison does with its rows.
type fileComparisonActions struct {
	c *ControllerCommon
}

var _ types.FocusedMainViewActions = &fileComparisonActions{}

// PlainDiff is made from the sides as they are shown, edits and all: git has no diff of those.
func (self *fileComparisonActions) PlainDiff(types.DiffPaneContext, []string) string {
	session := self.c.Contexts().Files.EditSession()
	path := comparisonRowsPath(session)
	// Named from the filesystem's root, as DiffLineHelper.worktreePath reads it.
	name := filepath.ToSlash(strings.TrimPrefix(path, string(filepath.Separator)))
	return filediff.UnifiedDiff(name, session.Document(filediff.SideOld), session.Document(filediff.SideNew), session.Blocks())
}

// PrimaryAction has nothing to stage.
func (self *fileComparisonActions) PrimaryAction(types.DiffPaneContext, int, int) error {
	return nil
}

func (self *fileComparisonActions) DiscardSelection(pane types.DiffPaneContext, first int, last int) error {
	return newWorkingFileEditor(self.c).takeLines(pane, first, last)
}

func (self *fileComparisonActions) DiscardSelectionDisabledReason(pane types.DiffPaneContext) *types.DisabledReason {
	if newWorkingFileEditor(self.c).unavailableIn(pane) {
		return &types.DisabledReason{Text: self.c.Tr.WorkingEditUnavailable}
	}
	return nil
}

func (self *fileComparisonActions) PatchInclusion() func(types.DiffLineInfo) bool {
	return nil
}
