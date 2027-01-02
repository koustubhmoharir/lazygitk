package controllers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// restoreComparisonFiles reviews whole-file restores before changing the worktree.
func restoreComparisonFiles(c *ControllerCommon, left, right string, files []*models.CommitFile, done func()) error {
	tr := c.Tr
	git, generation := c.Git(), c.State().GetRepoGeneration()
	check := func() error { return checkHistoricalRepository(c, git, generation) }
	if len(files) == 0 {
		return nil
	}
	summary := func(ref string) (string, error) {
		if ref == git_commands.ComparisonIndex {
			return "Staged", nil
		}
		return git.Diff.ComparisonSummary(ref)
	}
	leftLabel, err := summary(left)
	if err != nil {
		return err
	}
	chooseSource := func(source, label string, useLeft bool) error {
		if err := check(); err != nil {
			return err
		}
		// Resolve rename destinations before reading any file. A folder can
		// contain many ordinary entries, so only suspend for actual choices.
		paths := make([]restorePathPair, 0, len(files))
		var next func() error
		next = func() error {
			if err := check(); err != nil {
				return err
			}
			for len(paths) < len(files) {
				file := files[len(paths)]
				if file.PreviousPath == "" || file.PreviousPath == file.Path || left == right {
					paths = append(paths, restorePathPair{file.Path, file.Path})
					continue
				}
				src := file.Path
				if useLeft {
					src = file.PreviousPath
				}
				destination := func(path string) error {
					paths = append(paths, restorePathPair{src, path})
					return next()
				}
				return c.Menu(types.CreateMenuOptions{
					Title:  tr.RestorePathTitle,
					Prompt: fmt.Sprintf(tr.RestorePathPrompt, promptmark.Path(file.Path), promptmark.Path(file.PreviousPath)),
					Items: []*types.MenuItem{
						{CommandID: "restore.destination.previous", Verb: "restore", Label: promptmark.Path(file.PreviousPath), OnPress: func() error { return destination(file.PreviousPath) }},
						{CommandID: "restore.destination.current", Verb: "restore", Label: promptmark.Path(file.Path), OnPress: func() error { return destination(file.Path) }},
					},
				})
			}
			return reviewRestore(c, source, label, paths, check, done)
		}
		return next()
	}
	if right == "" || left == right {
		return chooseSource(left, leftLabel, true)
	}
	rightLabel, err := summary(right)
	if err != nil {
		return err
	}
	return c.Menu(types.CreateMenuOptions{
		Title: tr.RestoreSideTitle,
		Items: []*types.MenuItem{
			{CommandID: "restore.source.left", Verb: "restore", Keys: []gocui.Key{gocui.NewKeyRune('l')}, Label: fmt.Sprintf(tr.RestoreLeftItem, leftLabel), OnPress: func() error { return chooseSource(left, leftLabel, true) }},
			{CommandID: "restore.source.right", Verb: "restore", Keys: []gocui.Key{gocui.NewKeyRune('r')}, Label: fmt.Sprintf(tr.RestoreRightItem, rightLabel), OnPress: func() error { return chooseSource(right, rightLabel, false) }},
		},
	})
}

type restorePathPair struct {
	source, destination string
}

func reviewRestore(c *ControllerCommon, source, label string, paths []restorePathPair, check func() error, done func()) error {
	tr := c.Tr
	tree := c.Git().WorkingTree
	if source != git_commands.ComparisonIndex {
		label = markedSummary(label)
	}
	return c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: tr.RestoreChecking}, func(gocui.Task) error {
		plans := make([]*git_commands.FileRestore, 0, len(paths))
		destinations := make(map[string]bool)
		for _, path := range paths {
			if destinations[path.destination] {
				return fmt.Errorf(tr.RestoreSameDestination, path.destination)
			}
			destinations[path.destination] = true
			plan, err := tree.PrepareFileRestore(source, path.source, path.destination)
			if err != nil {
				return err
			}
			plans = append(plans, plan)
		}
		c.OnUIThread(func() error {
			if err := check(); err != nil {
				return err
			}
			staged := make(map[string]bool)
			for _, file := range c.Model().Files {
				if file.HasStagedChanges {
					staged[file.Path] = true
				}
			}
			title, prompt := restoreQuestion(tr, label, plans, func(path string) bool { return staged[path] })
			c.Confirm(types.ConfirmOpts{
				Title:  title,
				Prompt: prompt,
				HandleConfirm: func() error {
					if err := check(); err != nil {
						return err
					}
					return c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: restoringMessage(tr, plans)}, func(gocui.Task) error {
						defer c.OnUIThread(func() error {
							if err := check(); err != nil {
								return err
							}
							done()
							return nil
						})
						for i, plan := range plans {
							if err := plan.Apply(); err != nil {
								if len(plans) == 1 {
									return err
								}
								return fmt.Errorf(tr.RestoreStopped, i, len(plans), err)
							}
						}
						return nil
					})
				},
			})
			return nil
		})
		return nil
	})
}

// restoreQuestion builds the title and the prompt of the question that asks before files are
// restored. The prompt says what happens to each file, then the losses and the staged changes that
// apply. staged reports whether a path has staged changes.
func restoreQuestion(tr *i18n.TranslationSet, label string, plans []*git_commands.FileRestore, staged func(path string) bool) (string, string) {
	title := tr.RestoreFilesQuestion
	if len(plans) == 1 {
		title = tr.RestoreFileQuestion
	}
	lines := make([]string, 0, len(plans))
	lost, keptStaged := false, false
	for _, plan := range plans {
		lines = append(lines, restoreLine(tr, plan))
		lost = lost || plan.UnstagedLost
		keptStaged = keptStaged || staged(plan.Destination)
	}
	parts := []string{promptmark.Label(tr.RestoreFrom) + " " + label, strings.Join(lines, "\n")}
	var sentences []string
	if lost {
		if len(plans) == 1 {
			sentences = append(sentences, promptmark.Warn(tr.RestoreUnstagedLostOne))
		} else {
			sentences = append(sentences, promptmark.Warn(tr.RestoreUnstagedLostMany))
		}
	}
	if keptStaged {
		sentences = append(sentences, tr.RestoreStagedKept)
	}
	if len(sentences) > 0 {
		parts = append(parts, strings.Join(sentences, " "))
	}
	return title, strings.Join(parts, "\n\n")
}

// restoreLine says what a restore does to one file, and where the file's source is if it is not
// the same path.
func restoreLine(tr *i18n.TranslationSet, plan *git_commands.FileRestore) string {
	path := promptmark.Path(plan.Destination)
	var line string
	switch plan.Action {
	case git_commands.RestoreReplace:
		line = fmt.Sprintf(tr.RestoreReplaceLine, path)
	case git_commands.RestoreDelete:
		line = fmt.Sprintf(tr.RestoreDeleteLine, path)
	case git_commands.RestoreCreate:
		line = fmt.Sprintf(tr.RestoreCreateLine, path)
	case git_commands.RestoreAbsent:
		line = fmt.Sprintf(tr.RestoreAbsentLine, path)
	}
	if plan.SourcePath != plan.Destination {
		line += fmt.Sprintf(tr.RestoreFromLine, promptmark.Path(plan.SourcePath))
	}
	return line
}

// restoringMessage is the progress text of the restore of the files.
func restoringMessage(tr *i18n.TranslationSet, plans []*git_commands.FileRestore) string {
	if len(plans) == 1 {
		return fmt.Sprintf(tr.RestoringFile, plans[0].Destination)
	}
	return fmt.Sprintf(tr.RestoringFiles, len(plans))
}
