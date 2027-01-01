package controllers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// These actions have their own pinned endpoints. Neither the sticky diff
// reference is changed to open a comparison.
func openComparison(c *ControllerCommon, left, right string, paths []string, directory bool) error {
	return openRevisionComparison(c, git_commands.RevisionComparison{Left: left, Right: right, Paths: paths, Single: !directory})
}

func openRevisionComparison(c *ControllerCommon, rc git_commands.RevisionComparison) error {
	if len(rc.Paths) == 0 {
		return errors.New(c.Tr.WorkingFileNoPathsMatchFilter)
	}
	ctx := c.Contexts().CommitFiles
	if ctx.Comparison != nil {
		return errors.New(c.Tr.ComparisonLeaveFirst)
	}
	r := &context.Comparison{RevisionComparison: rc, Origin: c.Context().CurrentSide()}
	return loadComparison(c, r, func(files []*models.CommitFile) error {
		showComparison(c, r, files)
		return nil
	})
}

// OpenMergeListing borrows the same historical tree and navigation state
// as a two-revision comparison. Queue input until the tree is installed.
func OpenMergeListing(c *ControllerCommon, set *mergegit.ReviewSet) error {
	if c.Contexts().CommitFiles.Comparison != nil {
		return errors.New(c.Tr.ComparisonLeaveFirst)
	}
	r := &context.Comparison{Merge: set, Origin: c.Context().CurrentSide()}
	git, generation := c.Git(), c.State().GetRepoGeneration()
	return c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: c.Tr.ComparisonComparingMerge}, func(gocui.Task) error {
		if err := set.ListFiles(); err != nil {
			return err
		}
		files := mergeReviewFiles(set, context.MergeAll)
		c.OnUIThread(func() error {
			if err := checkHistoricalRepository(c, git, generation); err != nil {
				return err
			}
			showComparison(c, r, files)
			return nil
		})
		return nil
	})
}

func showComparison(c *ControllerCommon, r *context.Comparison, files []*models.CommitFile) {
	ctx := c.Contexts().CommitFiles
	c.Contexts().Files.GuardLeaving(func() {
		if ctx.HasCommit() {
			saved := ctx.State()
			r.Saved = &saved
			r.OriginY = ctx.GetView().OriginY()
		}
		r.Files = c.Model().CommitFiles
		// When Commit files was the source it cannot also be its own parent.
		parent := r.Origin
		if parent == ctx {
			parent = ctx.GetParentContext()
		}
		// A single file explicitly selected in Files must remain visible
		// even if the historical list has a different filter.
		if r.Single {
			r.SavedGlob = ctx.Glob()
			ctx.SetGlob(nil)
		}
		ctx.Comparison = r
		ctx.Enter(context.CommitFilesEntry{Ref: r, Parent: parent, WindowName: r.Origin.GetWindowName()})
		c.Contexts().Files.SetEditSession(nil)
		setComparisonFiles(c, files, "")
		// PostRefreshUpdate paints the selected file. Triggering another
		// render on Push would race its paint hook for the same session.
		c.Context().Push(ctx, types.OnFocusOpts{SkipMainViewUpdate: true})
		c.PostRefreshUpdate(ctx)
		if r.Single {
			if err := focusMainView(c, ctx, -1); err != nil {
				c.ErrorToast(err.Error())
			}
		}
	})
}

// A whole-tree rename scan may be expensive. Queue input until the list
// has been installed so the next keystroke acts on the requested comparison.
func loadComparison(c *ControllerCommon, r *context.Comparison, show func([]*models.CommitFile) error) error {
	git, generation := c.Git(), c.State().GetRepoGeneration()
	return c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: c.Tr.ComparisonComparingRevisions}, func(gocui.Task) error {
		files, err := git.Loaders.CommitFileLoader.ComparisonFiles(r.RevisionComparison)
		if err != nil {
			return err
		}
		c.OnUIThread(func() error {
			if err := checkHistoricalRepository(c, git, generation); err != nil {
				return err
			}
			return show(files)
		})
		return nil
	})
}

func setComparisonFiles(c *ControllerCommon, files []*models.CommitFile, path string) {
	ctx := c.Contexts().CommitFiles
	c.Model().CommitFiles = files
	ctx.SetTree()
	if ctx.Comparison.Single && len(files) > 0 {
		path = files[0].Path
	}
	if ctx.Comparison.Merge != nil {
		selectMergeFile(ctx, path, c.UserConfig().Gui.ShowRootItemInFileTree)
	} else if path != "" {
		ctx.SelectPath(path, c.UserConfig().Gui.ShowRootItemInFileTree)
	}
	ctx.GetView().Title = ctx.Title()
}

func leaveComparison(c *ControllerCommon, back bool) {
	ctx := c.Contexts().CommitFiles
	r := ctx.Comparison
	if r == nil {
		return
	}
	ctx.Comparison = nil
	if r.Single {
		ctx.SetGlob(r.SavedGlob)
	}
	if back || c.Context().CurrentSide() != c.Contexts().Files {
		c.Contexts().Files.SetEditSession(nil)
	}
	c.Model().CommitFiles = r.Files
	if r.Saved != nil {
		ctx.Restore(*r.Saved)
	} else {
		ctx.ClearFilter()
		ctx.SetRef(nil)
		ctx.SetRefRange(nil)
		ctx.SetParentContext(nil)
	}
	ctx.SetTree()
	if r.Saved != nil {
		ctx.SetSelection(r.Saved.Selection)
		ctx.GetView().SetOriginY(r.OriginY)
	}
	if back {
		c.Context().Push(r.Origin, types.OnFocusOpts{SkipMainViewUpdate: r.Origin == ctx})
		if r.Origin == ctx {
			c.PostRefreshUpdate(ctx)
		}
	}
}

func (self *CommitFilesController) GetOnFocusLost() func(types.OnFocusLostOpts) {
	return func(_ types.OnFocusLostOpts) {
		if self.context().Comparison == nil {
			return
		}
		// Switching side panes replaces the whole stack. Allow Cancel at the
		// existing unsaved-edits prompt to put this comparison back.
		self.c.OnUIThread(func() error {
			self.c.Contexts().Files.GuardLeaving(func() {
				if self.c.Context().CurrentSide() != self.context() {
					leaveComparison(self.c, false)
				}
			})
			return nil
		})
	}
}

func reverseComparisonBinding(c *ControllerCommon) *types.Binding {
	return &types.Binding{
		CommandID: "diff.comparison.reverse", Verb: "reverse-comparison", Description: "Reverse comparison",
		GetDisabledReason: func() *types.DisabledReason {
			if r := c.Contexts().CommitFiles.Comparison; r == nil || r.Merge != nil || r.Right == "" {
				return &types.DisabledReason{Inapplicable: true}
			}
			return nil
		}, Handler: func() error {
			ctx := c.Contexts().CommitFiles
			r := ctx.Comparison
			if r == nil || r.Merge != nil || r.Right == "" {
				return nil
			}
			next := *r
			next.Left, next.Right = r.Right, r.Left
			next.LeftRef, next.RightRef = r.RightRef, r.LeftRef
			next.Caption = ""
			path := ctx.GetSelectedPath()
			if file := ctx.GetSelectedFile(); file != nil && file.PreviousPath != "" {
				path = file.PreviousPath
			}
			if r.Single {
				next.Paths = []string{path}
			}
			return loadComparison(c, &next, func(files []*models.CommitFile) error {
				ctx.Comparison = &next
				ctx.SetRef(&next)
				setComparisonFiles(c, files, path)
				if c.Context().CurrentStatic() == c.Contexts().Normal {
					c.Helpers().DiffLine.PreserveDiffPositionOnRerender(c.Views().Main)
				}
				c.PostRefreshUpdate(ctx)
				return nil
			})
		},
	}
}

func (self *CommitFilesController) restoreFiles() error {
	self.c.Contexts().Files.GuardLeaving(func() {
		if err := self.restoreSelectedFiles(); err != nil {
			self.c.ErrorToast(err.Error())
		}
	})
	return nil
}

func (self *CommitFilesController) restoreSelectedFiles() error {
	ctx := self.context()
	nodes, _, _ := ctx.GetSelectedItems()
	var files []*models.CommitFile
	for _, node := range normalisedSelectedCommitFileNodes(nodes) {
		if err := node.Raw().ForEachFile(func(file *models.CommitFile) error { files = append(files, file); return nil }); err != nil {
			return err
		}
	}
	left, right := ctx.GetFromAndToForDiff()
	if ctx.Comparison == nil {
		hash, err := self.c.Git().Commit.ResolveRefCommitHash(right)
		if err != nil {
			return err
		}
		left, right = hash, hash
	}
	return restoreComparisonFiles(self.c, left, right, files, func() {
		self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES, types.COMMIT_FILES}})
	})
}

func (self *CommitFilesController) comparisonBindings(bindings []*types.Binding) []*types.Binding {
	for _, b := range bindings {
		oldMerge := b.GetDisabledReason
		switch b.CommandID {
		case "ui.file-tree.toggle", "ui.file-tree.collapse-all", "ui.file-tree.expand-all", "navigation.open-history-file-diff", "file.filter-glob", "navigation.tree.collapse", "navigation.tree.expand":
		default:
			b.GetDisabledReason = func() *types.DisabledReason {
				if r := self.context().Comparison; r != nil && r.Merge != nil {
					return &types.DisabledReason{Inapplicable: true}
				}
				if oldMerge != nil {
					return oldMerge()
				}
				return nil
			}
		}
		switch b.CommandID {
		case "patch.toggle-file-selection", "patch.toggle-all-file-selection", "commit.discard-file-changes":
			old := b.GetDisabledReason
			b.GetDisabledReason = func() *types.DisabledReason {
				if self.context().Comparison != nil {
					return &types.DisabledReason{Text: self.c.Tr.ComparisonUnavailable}
				}
				if old != nil {
					return old()
				}
				return nil
			}
		}
	}
	return append(bindings, self.mergeFilterBinding(), reverseComparisonBinding(self.c), &types.Binding{
		CommandID: "diff.comparison.take-files", Verb: "take-files", Description: "Take whole files into Working", DisplayOnScreen: true,
		Handler: self.restoreFiles, GetDisabledReason: func() *types.DisabledReason {
			r := self.context().Comparison
			if r == nil || r.Merge != nil || r.Right != "" || self.context().GetSelected() == nil {
				return &types.DisabledReason{Inapplicable: true}
			}
			return nil
		},
	})
}

func comparisonSides(r *context.Comparison, file *models.CommitFile) (types.FileRevision, types.FileRevision) {
	left, right := fileDiffRevisions(file, r.Left, r.Right, false)
	if r.Left == git_commands.ComparisonIndex {
		left.Source = types.FileInIndex
		left.Rev = ""
	}
	if r.Right == "" {
		right.Source = types.FileInWorkingTree
	}
	return left, right
}

func (self *CommitFilesController) renderComparison(r *context.Comparison) {
	c := self.c
	ctx := self.context()
	node := ctx.GetSelected()
	if r.Merge != nil {
		path := ""
		if node != nil && node.File != nil {
			path = node.File.Path
		}
		c.IGetHelpers.(interface {
			PreviewMerge(*mergegit.ReviewSet, string)
		}).PreviewMerge(r.Merge, path)
		return
	}
	// Fork: a folder of a comparison shows its files as a page (fork_commit_files_folder.go).
	if self.renderCommitFilesFolderPage() {
		return
	}
	opts := &types.ViewUpdateOpts{Title: r.Label(), Task: types.NewRenderStringTask(filetree.EmptyListMessage(ctx, c.Tr.ComparisonNoDifferences))}
	if node != nil {
		paths := self.pathsForDiff(node)
		if len(paths) > 0 {
			cmd := c.Git().WorkingTree.RevisionDiff(r.RevisionComparison, paths, git_commands.DiffModeRaw)
			opts.Task = types.NewMainViewDiffTask(cmd.GetCmd())
			if ctx.ShowsBuiltinDiff() {
				file := node.File
				if r.Right == "" && file.ChangeStatus != "U" {
					comparison := git_commands.ComparisonCommittedWorking
					if r.Left == git_commands.ComparisonIndex {
						comparison = git_commands.ComparisonStagedWorking
					}
					session := c.Contexts().Files.EditSession()
					if session == nil || session.Path() != file.Path || session.Comparison() != comparison {
						if session != nil && session.AnyModified() {
							c.Contexts().Files.GuardLeaving(ctx.HandleRenderToMain)
							return
						}
						session = filediff.NewEditSession(file.Path, comparison)
						c.Contexts().Files.SetEditSession(session)
					}
					drawWorkingFile(c, session, &models.File{Path: file.Path, PreviousPath: file.PreviousPath}, paths, nil, nil)
					return
				}
				old, newSide := comparisonSides(r, file)
				options := builtinDiffOptions(c)
				options.NoChangesNote = c.Tr.ComparisonNoDifferences
				opts.Task = &types.FileDiffTask{
					Key:  fmt.Sprintf("comparison\x00%s\x00%s\x00%d\x00%t", old.Key(), newSide.Key(), options.Context, options.IgnoreWhitespace),
					Path: file.Path, HeaderPath: titlePathOf(old, newSide), Old: old, New: newSide, Reader: newFileSideReader(c), Fallback: cmd.GetCmd(), Options: options,
				}
			}
		}
	}
	c.RenderToMainViews(types.RefreshMainOpts{Pair: c.MainViewPairs().Normal, Main: opts})
}

func (self *CommitFilesController) mergeFilterBinding() *types.Binding {
	return &types.Binding{
		CommandID: "merge.review.filter", Verb: "filter", Description: "Filter merge files", OpensMenu: true,
		GetDisabledReason: func() *types.DisabledReason {
			if r := self.context().Comparison; r == nil || r.Merge == nil {
				return &types.DisabledReason{Inapplicable: true}
			}
			return nil
		},
		Handler: func() error {
			r := self.context().Comparison
			last := context.MergeRemerge
			if r.Merge.Versions[3].Hash != r.Merge.Merge.Hash {
				last = context.MergeSince
			}
			counts := make([]int, last+1)
			glob := self.context().Glob()
			for _, e := range r.Merge.Files {
				if !glob.Matches(e.Path) {
					continue
				}
				for f := context.MergeAll; f <= last; f++ {
					if f.Matches(e) {
						counts[f]++
					}
				}
			}
			items := make([]*types.MenuItem, 0, len(counts))
			for i, count := range counts {
				f := context.MergeFilter(i)
				item := &types.MenuItem{
					LabelColumns: []string{f.String(), fmt.Sprintf("%5d", count)},
					Widget:       types.MakeMenuRadioButton(f == r.MergeFilter),
					OnPress:      func() error { applyMergeFilter(self.c, f); return nil },
				}
				if count == 0 {
					item.DisabledReason = &types.DisabledReason{Text: "No matching files"}
				}
				items = append(items, item)
			}
			return self.c.Menu(types.CreateMenuOptions{
				Title: "Filter merge files", InitialIndex: int(r.MergeFilter), Items: items,
				PromptForWidth: func(width int) string {
					return presentation.MergePromptRow("J  ", r.Merge.Versions[1], width) + "\n" +
						presentation.MergePromptRow("K  ", r.Merge.Versions[2], width)
				},
			})
		},
	}
}

func applyMergeFilter(c *ControllerCommon, f context.MergeFilter) {
	ctx := c.Contexts().CommitFiles
	r := ctx.Comparison
	r.SetMergeFilter(f)
	RefreshMergeListing(c, r.Merge, ctx.GetSelectedPath())
}

// RefreshMergeListing keeps the selected path and status filter after a Work save.
func RefreshMergeListing(c *ControllerCommon, set *mergegit.ReviewSet, path string) {
	ctx := c.Contexts().CommitFiles
	if r := ctx.Comparison; r != nil && r.Merge == set {
		setComparisonFiles(c, mergeReviewFiles(set, r.MergeFilter), path)
		c.PostRefreshUpdate(ctx)
	}
}

// mergeReviewFiles applies the independent status filter without changing the review set.
func mergeReviewFiles(set *mergegit.ReviewSet, filter context.MergeFilter) []*models.CommitFile {
	var files []*models.CommitFile
	for _, e := range set.Files {
		if filter.Matches(e) {
			files = append(files, &models.CommitFile{Path: e.Path, ChangeStatus: e.Status, MergeReview: true})
		}
	}
	return files
}

// Keep the current file when possible. Starting on the root or a folder
// would leave the preview blank after changing the comparison.
func selectMergeFile(ctx *context.CommitFilesContext, path string, root bool) {
	if path != "" {
		if idx, ok := ctx.GetIndexForPath(filetree.InternalTreePathForFilePath(path, root)); ok && idx >= 0 && ctx.Get(idx).File != nil {
			ctx.SetSelection(idx)
			return
		}
	}
	for i := range ctx.Len() {
		if ctx.Get(i).File != nil {
			ctx.SetSelection(i)
			return
		}
	}
	ctx.SetSelection(0)
}
