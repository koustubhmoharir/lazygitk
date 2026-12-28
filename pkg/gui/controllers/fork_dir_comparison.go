package controllers

import (
	stdcontext "context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/jesseduffield/lazygit/pkg/commands/dirdiff"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// Fork: n d compares two directories. The workspace is that of n f (fork_file_comparison.go),
// with the list of the paths that differ beside the diff (context/fork_dir_diff.go). The paths
// are listed by commands/dirdiff on a worker, and the selected file is shown, edited and saved as
// the two files of n f are. None of it needs a repository.

// PromptForDirComparison asks for the two directories, and opens their comparison.
func PromptForDirComparison(c *ControllerCommon) error {
	return promptForComparedPaths(c, comparedPaths{
		leftTitle:   c.Tr.DirDiffLeftPrompt,
		rightTitle:  c.Tr.DirDiffRightPrompt,
		same:        c.Tr.DirDiffSameDirectory,
		directories: true,
		unusable:    unusableDirReason,
		open:        openDirComparison,
	})
}

// unusableDirReason says why the directory at path can't be compared, or "" when it can.
func unusableDirReason(c *ControllerCommon, path string) string {
	reason := func(format string) string {
		return utils.ResolvePlaceholderString(format, map[string]string{"path": path})
	}
	// The titles and the rows state the path, which a control character would break.
	if strings.ContainsFunc(path, unicode.IsControl) {
		return reason(c.Tr.FileComparisonControlCharacter)
	}
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return reason(c.Tr.DirDiffNoSuchDirectory)
	}
	if err != nil {
		return err.Error()
	}
	if !info.IsDir() {
		return reason(c.Tr.DirDiffNotDirectory)
	}
	dir, err := os.Open(path)
	if err != nil {
		return err.Error()
	}
	defer dir.Close()
	if _, err := dir.Readdirnames(1); err != nil && !errors.Is(err, io.EOF) {
		return err.Error()
	}
	return ""
}

func openDirComparison(c *ControllerCommon, left string, right string) {
	list := c.Contexts().DirDiff
	enterComparison(c, list, func() {
		c.Contexts().Files.SetEditSession(nil)
		list.Roots = [2]string{left, right}
		leftName, rightName := shortPathNames(left, right)
		list.GetView().Title = leftName + " ↔ " + rightName
		list.Note = c.Tr.DirDiffComparing
		c.PostRefreshUpdate(list)
		c.Context().Push(list, types.OnFocusOpts{})
		compareDirectories(c)
	})
}

// compareDirectories lists the paths that differ on a worker, in place of a listing that is still
// running. The list keeps what it has until the new listing is there.
func compareDirectories(c *ControllerCommon) {
	list := c.Contexts().DirDiff
	list.CancelListing()
	list.Listing++
	listing, roots := list.Listing, list.Roots
	ctx, cancel := stdcontext.WithCancel(stdcontext.Background())
	list.CancelListing = cancel
	list.Listings.Add(1)
	c.OnWorker(func(gocui.Task) error {
		result, err := dirdiff.Compare(ctx, roots[0], roots[1])
		cancel()
		list.Listings.Done()
		c.OnUIThread(func() error {
			// Left, or replaced by a later listing.
			if list.Listing == listing && c.Contexts().Status.ComparingDirectories() {
				showListing(c, result, err)
			}
			return nil
		})
		return nil
	})
}

// showListing puts the result of a listing in the list, keeping the selected path.
func showListing(c *ControllerCommon, result dirdiff.Result, err error) {
	list := c.Contexts().DirDiff
	selected := ""
	if node := list.GetSelected(); node != nil {
		selected = node.GetInternalPath()
	}

	list.Note = c.Tr.DirDiffNoDifferences
	if err != nil {
		list.Note = err.Error()
		c.ErrorToast(err.Error())
	}
	list.Entries = lo.Map(result.Entries, func(entry dirdiff.Entry, _ int) *models.CommitFile {
		return &models.CommitFile{Path: entry.Path, ChangeStatus: entry.Status}
	})
	list.SetTree()
	if index, found := list.GetIndexForPath(selected); found && index >= 0 {
		list.SetSelection(index)
	}
	c.PostRefreshUpdate(list)

	if result.Unreadable > 0 {
		c.ErrorToast(utils.ResolvePlaceholderString(c.Tr.DirDiffUnreadable, map[string]string{
			"count":  strconv.Itoa(result.Unreadable),
			"reason": result.Reason,
		}))
	}
}

// closeDirComparison drops the listing, and what was done to the list, as it is left.
func closeDirComparison(c *ControllerCommon) {
	list := c.Contexts().DirDiff
	list.CancelListing()
	list.Listing++
	list.Entries, list.ShownPath = nil, ""
	list.SetGlob(nil)
	list.SetTextFilter("", false)
	list.ExpandAll()
	list.CancelRangeSelect()
	list.SetTree()
	list.SetSelection(0)
}

// leaveDirComparisonByEscape leaves the comparison for Status, after a confirmation: a press too
// many would otherwise close it. Unsaved edits have their own question, with a Cancel, which is
// then the only one.
func leaveDirComparisonByEscape(c *ControllerCommon) {
	leave := func() {
		LeaveFileComparison(c, func() {
			c.Context().Push(c.Contexts().Status, types.OnFocusOpts{})
		})
	}
	if session := c.Contexts().Files.EditSession(); session != nil && session.AnyModified() {
		leave()
		return
	}
	roots := c.Contexts().DirDiff.Roots
	leftName, rightName := shortPathNames(roots[0], roots[1])
	c.Confirm(types.ConfirmOpts{
		Title:  c.Tr.LeaveComparisonConfirmTitle,
		Prompt: promptmark.Folder(leftName) + " ↔ " + promptmark.Folder(rightName),
		HandleConfirm: func() error {
			leave()
			return nil
		},
	})
}

// RefreshComparison reads what is compared again: the directories when their list has the focus,
// and otherwise the files that are shown.
func RefreshComparison(c *ControllerCommon) {
	status := c.Contexts().Status
	if status.ComparingDirectories() && c.Context().CurrentStatic().GetKey() == context.DIR_DIFF_CONTEXT_KEY {
		compareDirectories(c)
		return
	}
	status.ComparisonPane().HandleRenderToMain()
}

// drawDirComparison draws what is selected in the list: the comparison of a file's two sides, as
// that of n f, and otherwise a note about the folder or the list.
func drawDirComparison(c *ControllerCommon) {
	list := c.Contexts().DirDiff
	files := c.Contexts().Files
	path := ""
	if entry := list.SelectedEntry(); entry != nil {
		path = entry.Path
	}
	session := files.EditSession()

	// The unsaved edits of another entry are asked about first. An entry that a new listing has
	// dropped can't be selected again, so it stays shown.
	if session != nil && session.AnyModified() && path != list.ShownPath {
		if !list.Lists(list.ShownPath) {
			drawFileComparison(c, session, nil, nil, nil)
			return
		}
		files.GuardLeaving(func() { drawDirComparison(c) })
		return
	}

	if path == "" {
		files.SetEditSession(nil)
		list.ShownPath = ""
		c.RenderToMainViews(types.RefreshMainOpts{
			Pair:         c.MainViewPairs().Normal,
			Main:         &types.ViewUpdateOpts{Title: list.GetView().Title, Task: types.NewRenderStringTask(dirComparisonNote(c))},
			OfComparison: true,
		})
		return
	}

	if session == nil || path != list.ShownPath {
		side := func(root string) string { return filepath.Join(root, filepath.FromSlash(path)) }
		session = filediff.NewFilePairSession(side(list.Roots[0]), side(list.Roots[1]))
		files.SetEditSession(session)
		list.ShownPath = path
	}
	drawFileComparison(c, session, nil, nil, nil)
}

// dirComparisonNote is what the diff says while no file is selected: the summary of the selected
// folder, or the list's own note.
func dirComparisonNote(c *ControllerCommon) string {
	list := c.Contexts().DirDiff
	node := list.GetSelected()
	if node == nil {
		return list.EmptyNote()
	}
	counts := map[string]int{}
	_ = node.ForEachFile(func(file *models.CommitFile) error {
		counts[file.ChangeStatus]++
		return nil
	})
	name := list.GetView().Title
	if path := node.GetPath(); path != "." {
		name = utils.EscapeSpecialChars(path) + "/"
	}
	return utils.ResolvePlaceholderString(c.Tr.DirDiffSummary, map[string]string{
		"name":     name,
		"added":    strconv.Itoa(counts[dirdiff.Added]),
		"deleted":  strconv.Itoa(counts[dirdiff.Deleted]),
		"modified": strconv.Itoa(counts[dirdiff.Modified]),
	})
}

// checkDirEntryWritable refuses to save a side of the shown entry where no file of its own can
// be: below a link, which would write outside the compared directory, or over anything but a file.
func checkDirEntryWritable(c *ControllerCommon, side filediff.Side) error {
	list := c.Contexts().DirDiff
	kind, _, err := dirdiff.Lstat(list.Roots[side], list.ShownPath)
	if err != nil {
		return err
	}
	if kind != dirdiff.Missing && kind != dirdiff.Regular {
		path := c.Contexts().Files.EditSession().FilePath(side)
		return fmt.Errorf("%s", utils.ResolvePlaceholderString(c.Tr.FileComparisonNotRegular, map[string]string{"path": path}))
	}
	return nil
}

// dirEntrySaved works out the status of the shown entry again. One whose sides became equal stays
// listed until the directories are compared again, so that nothing moves.
func dirEntrySaved(c *ControllerCommon) {
	list := c.Contexts().DirDiff
	entry, ok := lo.Find(list.Entries, func(entry *models.CommitFile) bool { return entry.Path == list.ShownPath })
	if !ok {
		return
	}
	status, err := dirdiff.EntryStatus(stdcontext.Background(), list.Roots[0], list.Roots[1], entry.Path)
	if err != nil {
		c.Log.Error(err)
	}
	entry.ChangeStatus = status
	list.HandleRender()
}

// reselectComparedEntry selects the entry whose files are shown, which Cancel goes back to.
func reselectComparedEntry(c *ControllerCommon) {
	list := c.Contexts().DirDiff
	path := filetree.InternalTreePathForFilePath(list.ShownPath, c.UserConfig().Gui.ShowRootItemInFileTree)
	list.ExpandToPath(path)
	list.SetTree()
	if index, found := list.GetIndexForPath(path); found {
		list.SetSelection(index)
	}
	list.HandleRender()
}

// leavesEditedFile reports whether the focus moving from a working or compared file's diff to
// newKey leaves it, so that unsaved edits are asked about. A comparison of two files is left only
// by Escape or quitting, and that of a directory's file also by going to the list.
func leavesEditedFile(c *ControllerCommon, newKey types.ContextKey) bool {
	status := c.Contexts().Status
	return !status.Comparing() || status.ComparingDirectories() && newKey == context.DIR_DIFF_CONTEXT_KEY
}

// dirEntryDiffArgs completes git's diff of an entry of the compared directories, which shows the
// paths themselves and follows no link. A side that is not a file or a link is empty.
func dirEntryDiffArgs(args *git_commands.GitCommandBuilder, left types.FileRevision, right types.FileRevision) []string {
	sides := [2]types.FileRevision{left, right}
	paths := [2]string{os.DevNull, os.DevNull}
	linksToDirectory := false
	for i, side := range sides {
		kind, _, err := lstatDirEntry(side)
		// What can't be looked at is left for git to report.
		if err != nil || kind == dirdiff.Regular || kind == dirdiff.Symlink {
			paths[i] = side.Path
		}
		if info, err := os.Stat(side.Path); kind == dirdiff.Symlink && err == nil && info.IsDir() {
			linksToDirectory = true
		}
	}
	// git follows a link to a directory that it is given, but not one that it finds in a
	// directory, so it is then asked for the entry within the two directories. Git 2.51 can do
	// this; an earlier one says why it shows nothing.
	if linksToDirectory {
		rel, err := filepath.Rel(left.Root, left.Path)
		if err == nil {
			return args.Config("core.quotePath=false").
				Arg("--", left.Root, right.Root, "--", ":(literal)"+filepath.ToSlash(rel)).ToArgv()
		}
	}
	return args.Arg("--", paths[0], paths[1]).ToArgv()
}

// DirDiffController is the list of the paths that differ.
type DirDiffController struct {
	baseController
	c *ControllerCommon
}

var _ types.IController = &DirDiffController{}

func NewDirDiffController(c *ControllerCommon) *DirDiffController {
	return &DirDiffController{c: c}
}

func (self *DirDiffController) Context() types.Context {
	return self.context()
}

func (self *DirDiffController) context() *context.DirDiffContext {
	return self.c.Contexts().DirDiff
}

func (self *DirDiffController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	tr := self.c.Tr
	treeMode := func() *types.DisabledReason {
		if !self.context().InTreeMode() {
			return &types.DisabledReason{Text: tr.DisabledInFlatView}
		}
		return nil
	}
	bindings := []*types.Binding{
		globBinding(self.c, self.context()),
		{
			Keys:            opts.GetKeys(opts.Config.Universal.GoInto),
			CommandID:       "diff.directory.open",
			Verb:            "open",
			Handler:         self.open,
			Description:     tr.DirDiffOpen,
			DisplayOnScreen: true,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Universal.Remove),
			CommandID:         "diff.directory.file-menu",
			Verb:              "copy-or-delete",
			Handler:           self.showFileMenu,
			GetDisabledReason: self.fileMenuDisabledReason,
			Description:       tr.DirActionMenuTitle,
			OpensMenu:         true,
			DisplayOnScreen:   true,
		},
		{
			Keys:        opts.GetKeys(opts.Config.Files.ToggleTreeView),
			CommandID:   "ui.file-tree.toggle",
			Verb:        "toggle-file-tree",
			Handler:     self.withRedraw(self.context().ToggleShowTree),
			Description: tr.ToggleTreeView,
			Tooltip:     tr.ToggleTreeViewTooltip,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Files.CollapseAll),
			CommandID:         "ui.file-tree.collapse-all",
			Verb:              "collapse-all",
			Handler:           self.withRedraw(self.context().CollapseAll),
			Description:       tr.CollapseAll,
			Tooltip:           tr.CollapseAllTooltip,
			GetDisabledReason: treeMode,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Files.ExpandAll),
			CommandID:         "ui.file-tree.expand-all",
			Verb:              "expand-all",
			Handler:           self.withRedraw(self.context().ExpandAll),
			Description:       tr.ExpandAll,
			Tooltip:           tr.ExpandAllTooltip,
			GetDisabledReason: treeMode,
		},
	}
	return slices.Concat(bindings, treeNavigationBindings(
		tr.CollapseTreeNode,
		tr.ExpandTreeNode,
		self.context().CommitFileTreeViewModel,
		func() *filetree.Node[models.CommitFile] { return self.context().GetSelected().Raw() },
		self.context().SetSelection,
		func() { self.c.PostRefreshUpdate(self.context()) },
	))
}

func (self *DirDiffController) withRedraw(change func()) func() error {
	return func() error {
		change()
		self.c.PostRefreshUpdate(self.context())
		return nil
	}
}

func (self *DirDiffController) showFileMenu() error {
	showDirFileMenu(self.c)
	return nil
}

func (self *DirDiffController) fileMenuDisabledReason() *types.DisabledReason {
	if self.context().GetSelected() == nil {
		return &types.DisabledReason{Text: self.c.Tr.NoItemSelected, Inapplicable: true}
	}
	return nil
}

// open opens or closes a folder, and goes to the diff of a file.
func (self *DirDiffController) open() error {
	node := self.context().GetSelected()
	switch {
	case node == nil:
		return nil
	case node.File == nil:
		self.context().ToggleCollapsed(node.GetInternalPath())
		self.c.PostRefreshUpdate(self.context())
		return nil
	}
	return focusMainView(self.c, self.context(), -1)
}

func (self *DirDiffController) GetOnDoubleClick() func() error {
	return func() error {
		if self.context().SelectedEntry() == nil {
			return nil
		}
		return self.open()
	}
}

// GetOnClick opens or closes a folder whose arrow is clicked.
func (self *DirDiffController) GetOnClick() func(gocui.ViewMouseBindingOpts) error {
	return func(opts gocui.ViewMouseBindingOpts) error {
		index := self.context().GetSelectedLineIdx()
		node := self.context().Get(index)
		if node == nil || node.File != nil {
			return nil
		}
		// The arrow and the space after it, after two columns for each level.
		arrow := self.context().GetVisualDepth(index) * 2
		if opts.X < arrow || opts.X > arrow+1 {
			return nil
		}
		return self.open()
	}
}

func (self *DirDiffController) GetOnRenderToMain() func() {
	return func() { drawDirComparison(self.c) }
}
