package controllers

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// Fork: x, Enter and Space on conflicted files take whole files from one side, as x j and x k
// do for the conflicts of the merge editor (docs-master/fork/Tracker.md, "The built-in views
// replace the older ones"). This menu replaces upstream's keep-or-delete menu of a conflict
// that has no markers, and the merge-file menu of g h c, which is removed. The sides are
// named by mergegit.SideName, which the merge editor's titles use too.

// conflictedFiles returns the files under the nodes, and the conflicted ones among them.
func conflictedFiles(nodes []*filetree.FileNode) (all, conflicted []*models.File) {
	for _, node := range nodes {
		_ = node.ForEachFile(func(file *models.File) error {
			all = append(all, file)
			if file.HasMergeConflicts {
				conflicted = append(conflicted, file)
			}
			return nil
		})
	}
	return all, conflicted
}

// onlyConflictedFiles reports whether the nodes hold conflicted files and nothing else. Then x
// resolves them, and does not discard them.
func onlyConflictedFiles(nodes []*filetree.FileNode) ([]*models.File, bool) {
	all, conflicted := conflictedFiles(normalisedSelectedNodes(nodes))
	return conflicted, len(conflicted) > 0 && len(conflicted) == len(all)
}

// filesToResolve returns the files that x resolves: a selection of only conflicted files. A
// submodule has a menu of its own for x (fork_submodule_update.go), which offers more.
func (self *FilesController) filesToResolve(nodes []*filetree.FileNode) ([]*models.File, bool) {
	files, ok := onlyConflictedFiles(nodes)
	if !ok {
		return nil, false
	}
	submodules := self.c.Model().Submodules
	if lo.SomeBy(files, func(file *models.File) bool { return file.IsSubmodule(submodules) }) {
		return nil, false
	}
	return files, true
}

// conflictSelectionDisabledReason refuses a selection with a conflicted submodule when it holds
// more than that one file: the submodule's menu works on its own, and the others have no such menu.
func (self *FilesController) conflictSelectionDisabledReason(nodes []*filetree.FileNode) *types.DisabledReason {
	all, conflicted := conflictedFiles(normalisedSelectedNodes(nodes))
	if len(all) < 2 {
		return nil
	}
	submodules := self.c.Model().Submodules
	if lo.SomeBy(conflicted, func(file *models.File) bool { return file.IsSubmodule(submodules) }) {
		return &types.DisabledReason{Text: self.c.Tr.ConflictedSubmoduleNotAlone}
	}
	return nil
}

// openFileConflictMenu is the menu of Enter, Space and v r on a conflict that has no markers.
func (self *FilesController) openFileConflictMenu(file *models.File) error {
	return self.openConflictMenu([]*models.File{file})
}

// openConflictMenu reads the sides of the files on a worker, then shows the menu that takes one of them.
func (self *FilesController) openConflictMenu(files []*models.File) error {
	paths := filePaths(files)
	// Input is held until the menu is open, so that the j of a quick x j reaches it.
	return self.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: self.c.Tr.CheckingConflictedFiles}, func(gocui.Task) error {
		sides, err := mergegit.ConflictSides(paths)
		if err != nil {
			return err
		}
		self.c.OnUIThread(func() error {
			aligned, ok := alignSides(paths, sides)
			if !ok {
				return errors.New(self.c.Tr.ConflictChanged)
			}
			return self.c.Menu(types.CreateMenuOptions{
				Title: conflictMenuTitle(self.c.Tr, files),
				Items: self.conflictMenuItems(files, aligned),
			})
		})
		return nil
	})
}

func conflictMenuTitle(tr *i18n.TranslationSet, files []*models.File) string {
	if len(files) == 1 {
		return fmt.Sprintf(tr.ConflictMenuTitle, files[0].GetPath())
	}
	return fmt.Sprintf(tr.ConflictMenuTitleMany, len(files))
}

// conflictMenuItems are the items for taking the current side (j) or the incoming side (k),
// and the merge editor (m) for one file with text conflicts.
func (self *FilesController) conflictMenuItems(files []*models.File, sides []mergegit.FileSides) []*types.MenuItem {
	var items []*types.MenuItem
	for _, incoming := range []bool{false, true} {
		if item := self.conflictTakeItem(files, sides, incoming); item != nil {
			items = append(items, item)
		}
	}
	if len(files) == 1 && files[0].HasInlineMergeConflicts {
		file := files[0]
		items = append(items, &types.MenuItem{
			Label:     self.c.Tr.ConflictOpenMergeEditor,
			CommandID: "file.inspect.resolve",
			Verb:      "resolve",
			OnPress:   func() error { return self.resolveConflictedFile(file) },
			Keys:      menuKey('m'),
		})
	}
	return items
}

// conflictTakeItem is the item that takes one side, or nil when there is none for it. For one
// file that both sides deleted, the only item is to delete it, which the current side's item does.
func (self *FilesController) conflictTakeItem(files []*models.File, sides []mergegit.FileSides, incoming bool) *types.MenuItem {
	if incoming && len(files) == 1 && sides[0].Current.Blob == "" && sides[0].Incoming.Blob == "" {
		return nil
	}
	item := &types.MenuItem{
		Label:     conflictTakeLabel(self.c.Tr, files, sides, incoming),
		CommandID: lo.Ternary(incoming, "conflict.file.take-incoming", "conflict.file.take-current"),
		Verb:      lo.Ternary(incoming, "take-incoming", "take-current"),
		OnPress: func() error {
			return self.takeConflictSide(files, sides, incoming)
		},
		Keys: menuKey(lo.Ternary(incoming, 'k', 'j')),
	}
	if deleted := absentSides(sides, incoming); len(files) > 1 && len(deleted) > 0 {
		item.Tooltip = countText(len(deleted), self.c.Tr.ConflictOneFileDeletedTooltip, self.c.Tr.ConflictFilesDeletedTooltip)
	}
	return item
}

// conflictTakeLabel is the label of the item that takes a side: the version of the side's name,
// or, for a file that the side does not have, the deletion, and whether the side deleted it or never had it.
func conflictTakeLabel(tr *i18n.TranslationSet, files []*models.File, sides []mergegit.FileSides, incoming bool) string {
	name, known := conflictSideName(tr, sides, incoming)
	if len(files) == 1 && sideAbsent(sides[0], incoming) {
		switch {
		case !known || sideAbsent(sides[0], !incoming):
			return tr.ConflictDeleteFile
		case lacksSide(files[0], incoming):
			return fmt.Sprintf(tr.ConflictDeleteFileAsLacks, name)
		default:
			return fmt.Sprintf(tr.ConflictDeleteFileAsDid, name)
		}
	}
	if !known {
		return lo.Ternary(incoming, tr.ConflictUseIncomingVersion, tr.ConflictUseCurrentVersion)
	}
	return fmt.Sprintf(tr.ConflictUseVersion, name)
}

// takeConflictSide takes one side of the files. It checks that the conflicts are
// still the ones the menu showed, and whether the working files were edited since; it asks
// first only when they were.
func (self *FilesController) takeConflictSide(files []*models.File, shown []mergegit.FileSides, incoming bool) error {
	paths := filePaths(files)
	blocking := types.WaitingStatusOpts{Message: self.c.Tr.ResolvingConflictedFiles}
	return self.c.WithWaitingStatusBlockingInput(blocking, func(gocui.Task) error {
		current, err := mergegit.ConflictSides(paths)
		if err != nil {
			return err
		}
		sides, ok := alignSides(paths, current)
		if !ok || !sameVersions(shown, sides) {
			return errors.New(self.c.Tr.ConflictChanged)
		}
		working, err := mergegit.WorkingBlobs(paths)
		if err != nil {
			return err
		}
		edited := lo.Filter(editedFiles(files, sides, working), func(file *models.File, _ int) bool {
			return !mergegit.IsUneditedMerge(sides[slices.Index(files, file)])
		})
		if len(edited) == 0 {
			return self.runTakeConflictSide(files, sides, incoming)
		}
		self.c.OnUIThread(func() error {
			self.c.Confirm(types.ConfirmOpts{
				Title:  conflictMenuTitle(self.c.Tr, files),
				Prompt: conflictEditedPrompt(self.c.Tr, files, sides, incoming, edited),
				HandleConfirm: func() error {
					return self.c.WithWaitingStatusBlockingInput(blocking, func(gocui.Task) error {
						return self.runTakeConflictSide(files, sides, incoming)
					})
				},
			})
			return nil
		})
		return nil
	})
}

// runTakeConflictSide makes the files the version of one side, and stages them. The files that
// the side does not have are removed. A failed step stops the rest, and the files are refreshed
// either way. It runs on a worker.
func (self *FilesController) runTakeConflictSide(files []*models.File, sides []mergegit.FileSides, incoming bool) error {
	name, _ := conflictSideName(self.c.Tr, sides, incoming)
	self.c.LogAction(fmt.Sprintf(self.c.Tr.ConflictLogTake, promptmark.Strip(name), conflictTargetPlain(self.c.Tr, files)))

	err := self.applyConflictSide(sides, incoming)
	self.c.OnUIThread(func() error {
		if self.context().IsSelectingRange() {
			self.context().CancelRangeSelect()
		}
		return nil
	})
	self.c.RefreshFromWorker(types.RefreshOptions{Scope: []types.RefreshableView{types.FILES, types.WORKTREES}})
	return err
}

func (self *FilesController) applyConflictSide(sides []mergegit.FileSides, incoming bool) error {
	var files, submodules, absent []string
	for _, s := range sides {
		side := lo.Ternary(incoming, s.Incoming, s.Current)
		switch {
		case side.Blob == "":
			absent = append(absent, s.Path)
		case side.Submodule:
			// git checkout --ours and --theirs do nothing for a submodule.
			if err := self.c.Git().Submodule.CheckoutConflictCommit(s.Path, side.Blob); err != nil {
				return err
			}
			submodules = append(submodules, s.Path)
		default:
			files = append(files, s.Path)
		}
	}
	if len(files) > 0 {
		if err := self.c.Git().WorkingTree.TakeConflictSide(!incoming, files); err != nil {
			return err
		}
	}
	if present := append(files, submodules...); len(present) > 0 {
		if err := self.c.Git().WorkingTree.StageConflictFiles(present); err != nil {
			return err
		}
	}
	if len(absent) > 0 {
		return self.c.Git().WorkingTree.RemoveConflictedFiles(absent)
	}
	return nil
}

// conflictEditedPrompt asks before the edits of the files are overwritten. It states the
// question of the item, how many files were edited, and lists those.
func conflictEditedPrompt(tr *i18n.TranslationSet, files []*models.File, sides []mergegit.FileSides, incoming bool, edited []*models.File) string {
	question := conflictQuestion(tr, files, sides, incoming)
	if len(files) == 1 {
		return question + " " + fmt.Sprintf(tr.ConflictEditedOne, tr.ConflictEditsLost)
	}
	names := lo.Map(edited, func(file *models.File, _ int) string { return "- " + promptmark.Path(file.GetPath()) })
	return question + " " + fmt.Sprintf(tr.ConflictEditedMany, len(edited), tr.ConflictEditsLost) +
		"\n\n" + strings.Join(names, "\n")
}

// conflictQuestion is the question that an item asks, worded for its target.
func conflictQuestion(tr *i18n.TranslationSet, files []*models.File, sides []mergegit.FileSides, incoming bool) string {
	name, _ := conflictSideName(tr, sides, incoming)
	if len(files) == 1 {
		target := promptmark.Path(files[0].GetPath())
		if sideAbsent(sides[0], incoming) {
			switch {
			case sideAbsent(sides[0], !incoming):
				return fmt.Sprintf(tr.ConflictDeletePrompt, target)
			case lacksSide(files[0], incoming):
				return fmt.Sprintf(tr.ConflictDeleteAsLacksPrompt, target, name)
			default:
				return fmt.Sprintf(tr.ConflictDeleteAsDidPrompt, target, name)
			}
		}
		return fmt.Sprintf(tr.ConflictUsePrompt, name, target)
	}
	return fmt.Sprintf(tr.ConflictUsePrompt, name, promptmark.Count(conflictTargetPlain(tr, files)))
}

// conflictTargetPlain names the files of an item in a sentence: the path of one, or their number.
func conflictTargetPlain(tr *i18n.TranslationSet, files []*models.File) string {
	if len(files) == 1 {
		return files[0].GetPath()
	}
	return fmt.Sprintf(tr.ConflictManyFiles, len(files))
}

// conflictSideName names a side the way the merge editor does, when all the files agree on it.
// The name is marked as a branch or a hash. When the side is not known, the name is what the
// side is called in general, and known is false.
func conflictSideName(tr *i18n.TranslationSet, sides []mergegit.FileSides, incoming bool) (name string, known bool) {
	unknown := lo.Ternary(incoming, tr.ConflictIncomingSide, tr.ConflictCurrentSide)
	var first *mergegit.Version
	for _, s := range sides {
		side := s.Current
		if incoming {
			side = s.Incoming
		}
		if side.Commit == nil || (first != nil && mergegit.SideName(*first) != mergegit.SideName(*side.Commit)) {
			return unknown, false
		}
		first = side.Commit
	}
	if first == nil {
		return unknown, false
	}
	if first.Branch != "" {
		return promptmark.Branch(mergegit.SideName(*first)), true
	}
	return promptmark.Hash(mergegit.SideName(*first)), true
}

// sideAbsent reports whether a side has no version of the file.
func sideAbsent(s mergegit.FileSides, incoming bool) bool {
	if incoming {
		return s.Incoming.Blob == ""
	}
	return s.Current.Blob == ""
}

// absentSides returns the sides' entries for which the side has no version of the file.
func absentSides(sides []mergegit.FileSides, incoming bool) []mergegit.FileSides {
	return lo.Filter(sides, func(s mergegit.FileSides, _ int) bool { return sideAbsent(s, incoming) })
}

// lacksSide reports whether a side never had the file: only one side added it (AU, UA), so
// there is no base version for the other side to have deleted.
func lacksSide(file *models.File, incoming bool) bool {
	if incoming {
		return file.ShortStatus == "AU"
	}
	return file.ShortStatus == "UA"
}

// editedFiles returns the files whose working copies are none of the versions the conflict has:
// the blob of each side, and the file that Git's merge wrote (AUTO_MERGE). An absent file is
// unedited when a side or AUTO_MERGE lacks it. A file that differs from
// all of them counts as edited here; mergegit.IsUneditedMerge then looks closer. working holds the blobs of the working files, aligned with files.
func editedFiles(files []*models.File, sides []mergegit.FileSides, working []string) []*models.File {
	var edited []*models.File
	for i, file := range files {
		known := []string{sides[i].Current.Blob, sides[i].Incoming.Blob}
		if sides[i].HasAutoMerge {
			known = append(known, sides[i].AutoMerge)
		}
		if !slices.Contains(known, working[i]) {
			edited = append(edited, file)
		}
	}
	return edited
}

// alignSides returns the sides of the paths, in their order. ok is false when one of them is no
// longer conflicted.
func alignSides(paths []string, sides []mergegit.FileSides) ([]mergegit.FileSides, bool) {
	byPath := make(map[string]mergegit.FileSides, len(sides))
	for _, s := range sides {
		byPath[s.Path] = s
	}
	aligned := make([]mergegit.FileSides, 0, len(paths))
	for _, p := range paths {
		s, ok := byPath[p]
		if !ok {
			return nil, false
		}
		aligned = append(aligned, s)
	}
	return aligned, true
}

// sameVersions reports whether two readings of the conflicts have the same blobs on both sides.
func sameVersions(a, b []mergegit.FileSides) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Current.Blob != b[i].Current.Blob || a[i].Incoming.Blob != b[i].Incoming.Blob {
			return false
		}
	}
	return true
}

func filePaths(files []*models.File) []string {
	return lo.Map(files, func(file *models.File, _ int) string { return file.GetPath() })
}
