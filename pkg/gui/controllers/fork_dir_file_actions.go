package controllers

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/dirdiff"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// Fork: x in the list of n d copies or deletes the selected files (see fork_dir_comparison.go).
// commands/dirdiff does the work, in two steps with the confirmation between them.

// dirSelection is what the selected rows stand for: the listed files that the filters show, those
// below a folder included.
type dirSelection struct {
	paths  []string
	folder bool
	// onSide says whether the list has any of them on the left, and on the right. One whose sides
	// were saved equal has no letter and counts for neither.
	onSide [2]bool
}

func selectedForChange(c *ControllerCommon) dirSelection {
	selection := dirSelection{}
	seen := map[string]bool{}
	nodes, _, _ := c.Contexts().DirDiff.GetSelectedItems()
	for _, node := range nodes {
		selection.folder = selection.folder || node.File == nil
		_ = node.ForEachFile(func(file *models.CommitFile) error {
			if seen[file.Path] {
				return nil
			}
			seen[file.Path] = true
			selection.paths = append(selection.paths, file.Path)
			status := file.ChangeStatus
			selection.onSide[0] = selection.onSide[0] || status == dirdiff.Deleted || status == dirdiff.Modified
			selection.onSide[1] = selection.onSide[1] || status == dirdiff.Added || status == dirdiff.Modified
			return nil
		})
	}
	return selection
}

// showDirFileMenu offers what can be done with the selected files. A file with unsaved edits that
// a new listing has dropped is still shown, and is asked about first.
func showDirFileMenu(c *ControllerCommon) {
	c.Contexts().Files.GuardLeaving(func() {
		if err := createDirFileMenu(c); err != nil {
			c.ErrorToast(err.Error())
		}
	})
}

func createDirFileMenu(c *ControllerCommon) error {
	list := c.Contexts().DirDiff
	roots := list.Roots
	selection := selectedForChange(c)
	leftName, rightName := shortPathNames(roots[0], roots[1])
	names := [2]string{leftName, rightName}

	item := func(id string, verb string, key rune, label string, change dirdiff.Change) *types.MenuItem {
		// The side that the change takes the files from.
		from := change.Side
		if !change.Delete {
			from = 1 - change.Side
		}
		var disabled *types.DisabledReason
		switch {
		case selection.onSide[from]:
		case !selection.onSide[1-from]:
			disabled = &types.DisabledReason{Text: c.Tr.DirActionAllSame}
		case from == 0:
			disabled = &types.DisabledReason{Text: c.Tr.DirActionNoneOnLeft}
		default:
			disabled = &types.DisabledReason{Text: c.Tr.DirActionNoneOnRight}
		}
		label = fill(label, "left", promptmark.Folder(leftName), "right", promptmark.Folder(rightName),
			"name", promptmark.Folder(names[change.Side]))
		return &types.MenuItem{
			Label:          label,
			CommandID:      id,
			Verb:           verb,
			Keys:           menuKey(key),
			DisabledReason: disabled,
			OnPress: func() error {
				// Titles and the command log show no styles.
				prepareDirChange(c, roots, selection, change, promptmark.Strip(label))
				return nil
			},
		}
	}

	return c.Menu(types.CreateMenuOptions{
		Title: c.Tr.DirActionMenuTitle,
		Prompt: fmt.Sprintf("%s %s\n%s %s",
			promptmark.Label(c.Tr.DirActionLeftLabel), promptmark.Folder(roots[0]),
			promptmark.Label(c.Tr.DirActionRightLabel), promptmark.Folder(roots[1])),
		Items: []*types.MenuItem{
			item("diff.directory.copy-to-right", "copy", 'r', c.Tr.DirActionCopyToRight, dirdiff.Change{Side: 1}),
			item("diff.directory.copy-to-left", "copy", 'l', c.Tr.DirActionCopyToLeft, dirdiff.Change{Side: 0}),
			item("diff.directory.delete-left", "delete", 'L', c.Tr.DirActionDeleteLeft, dirdiff.Change{Side: 0, Delete: true}),
			item("diff.directory.delete-right", "delete", 'R', c.Tr.DirActionDeleteRight, dirdiff.Change{Side: 1, Delete: true}),
		},
	})
}

// fill replaces the {{.name}} placeholders of the pairs in one pass, so that a path that looks
// like a placeholder is left as it is.
func fill(format string, pairs ...string) string {
	for i := 0; i < len(pairs); i += 2 {
		pairs[i] = "{{." + pairs[i] + "}}"
	}
	return strings.NewReplacer(pairs...).Replace(format)
}

// duringDirChange runs work on a worker, holding input until what it returns has run on the UI
// thread. Keys pressed meanwhile are dropped, so that none of them answers what comes next unread.
func duringDirChange(c *ControllerCommon, message string, work func() func() error) {
	c.Helpers().AppStatus.WithWaitingStatusBlockingInput(
		types.WaitingStatusOpts{Message: message, DiscardBufferedInput: true},
		func(gocui.Task) error {
			then := work()
			c.OnUIThread(then)
			return nil
		})
}

// prepareDirChange looks at the files as they are now, and asks for the confirmation of what the
// change would do to them.
func prepareDirChange(c *ControllerCommon, roots [2]string, selection dirSelection, change dirdiff.Change, title string) {
	duringDirChange(c, c.Tr.DirActionChecking, func() func() error {
		plan := dirdiff.Prepare(roots, selection.paths, change)
		return func() error {
			if len(plan.Files) == 0 {
				c.Alert(title, strings.Join(dirChangeLeftAlone(c.Tr, plan), "\n"))
				return nil
			}
			c.Confirm(types.ConfirmOpts{
				Title:  title,
				Prompt: dirChangePrompt(c.Tr, plan, selection.folder),
				HandleConfirm: func() error {
					applyDirChange(c, plan, title)
					return nil
				},
			})
			return nil
		}
	})
}

// namedInConfirmation is how many files a confirmation names.
const namedInConfirmation = 5

// dirChangePrompt is what the user confirms.
func dirChangePrompt(tr *i18n.TranslationSet, plan dirdiff.Plan, folder bool) string {
	side := plan.Change.Side
	name := func(file dirdiff.File) string {
		// Characters that don't show, or that reorder the text, would name another file.
		if strings.ContainsFunc(file.Path, func(r rune) bool { return !strconv.IsPrint(r) }) {
			return promptmark.QuotedPath(file.Path)
		}
		return promptmark.Path(file.Path)
	}
	what := name(plan.Files[0])
	if len(plan.Files) > 1 {
		what = fill(tr.DirActionFileCount, "count", promptmark.Count(strconv.Itoa(len(plan.Files))))
	}
	question := tr.DirActionConfirmCopy
	if plan.Change.Delete {
		question = tr.DirActionConfirmDelete
	}
	lines := []string{fill(question, "what", what,
		"target", promptmark.Folder(plan.Roots[side]), "source", promptmark.Folder(plan.Roots[1-side]))}

	if len(plan.Files) > 1 {
		lines = append(lines, "")
		lines = append(lines, lo.Map(plan.Files[:min(len(plan.Files), namedInConfirmation)],
			func(file dirdiff.File, _ int) string { return name(file) })...)
		if more := len(plan.Files) - namedInConfirmation; more > 0 {
			lines = append(lines, fill(tr.DirActionAndMore, "count", promptmark.Count(strconv.Itoa(more))))
		}
	}

	lines = append(lines, "")
	switch {
	case plan.Change.Delete:
		lines = append(lines, tr.DirActionEmptiedFolders)
	case plan.Overwritten == 0:
		lines = append(lines, tr.DirActionOverwritesNone)
	default:
		lines = append(lines, promptmark.Warn(fill(tr.DirActionOverwrites, "count", strconv.Itoa(plan.Overwritten))))
	}
	lines = append(lines, dirChangeLeftAlone(tr, plan)...)
	if folder {
		lines = append(lines, tr.DirActionFolderNote)
	}
	return strings.Join(append(lines, promptmark.Warn(tr.DirActionCannotBeUndone)), "\n")
}

// dirChangeLeftAlone says which of the selected files the plan does not change, and why.
func dirChangeLeftAlone(tr *i18n.TranslationSet, plan dirdiff.Plan) []string {
	var lines []string
	add := func(format string, count int, pairs ...string) {
		if count > 0 {
			lines = append(lines, fill(format, append(pairs, "count", promptmark.Count(strconv.Itoa(count)))...))
		}
	}
	// The side that the change takes the files from has none of the absent ones.
	absent := tr.DirActionAbsentOnLeft
	if (plan.Change.Delete && plan.Change.Side == 1) || (!plan.Change.Delete && plan.Change.Side == 0) {
		absent = tr.DirActionAbsentOnRight
	}
	add(absent, plan.Absent)
	add(tr.DirActionEqual, plan.Equal)
	if len(plan.Refused) > 0 {
		add(tr.DirActionRefused, len(plan.Refused), "reason", dirChangeReason(tr, plan.Refused[0]))
	}
	return lines
}

// dirChangeReason says why a file was left alone.
func dirChangeReason(tr *i18n.TranslationSet, err error) string {
	var refusal *dirdiff.Refusal
	if !errors.As(err, &refusal) {
		return err.Error()
	}
	for reason, format := range map[error]string{
		dirdiff.ErrChanged:   tr.DirActionChanged,
		dirdiff.ErrBlocked:   tr.DirActionBlocked,
		dirdiff.ErrDirectory: tr.DirActionIsDirectory,
		dirdiff.ErrSpecial:   tr.DirActionSpecial,
	} {
		if errors.Is(err, reason) {
			mark := promptmark.Path
			if reason == dirdiff.ErrDirectory {
				mark = promptmark.Folder
			}
			return fill(format, "path", mark(filepath.Clean(refusal.Path)))
		}
	}
	return err.Error()
}

// applyDirChange carries out a confirmed plan, says how it went, and compares the directories
// again.
func applyDirChange(c *ControllerCommon, plan dirdiff.Plan, title string) {
	list := c.Contexts().DirDiff
	list.CancelRangeSelect()
	c.PostRefreshUpdate(list)
	c.LogAction(title)

	message, done := c.Tr.DirActionCopying, c.Tr.DirActionCopied
	if plan.Change.Delete {
		message, done = c.Tr.DirActionDeleting, c.Tr.DirActionDeleted
	}
	duringDirChange(c, message, func() func() error {
		report := plan.Apply()
		return func() error {
			count := strconv.Itoa(report.Done)
			if report.Failed == 0 {
				c.Toast(fill(done, "count", count))
			} else {
				c.Alert(title, fmt.Sprintf("%s\n%s",
					fill(done, "count", promptmark.Count(count)),
					fill(c.Tr.DirActionFailed, "count", promptmark.Count(strconv.Itoa(report.Failed)),
						"reason", dirChangeReason(c.Tr, report.First))))
			}
			// The files that are shown are read again. There are no unsaved edits: they were asked
			// about before the menu, and input has been held or in popups since.
			c.Contexts().Files.SetEditSession(nil)
			list.ShownPath = ""
			c.PostRefreshUpdate(list)
			compareDirectories(c)
			return nil
		}
	})
}
