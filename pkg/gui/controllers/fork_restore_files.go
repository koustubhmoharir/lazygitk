package controllers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// restoreComparisonFiles reviews whole-file restores before changing the worktree.
func restoreComparisonFiles(c *ControllerCommon, left, right string, files []*models.CommitFile, done func()) error {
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
					Title:  "Choose restore destination",
					Prompt: fmt.Sprintf("Restore %s from %s to which path?", promptmark.Path(fmt.Sprintf("%q", src)), label),
					Items: []*types.MenuItem{
						{CommandID: "restore.destination.previous", Verb: "restore", Label: fmt.Sprintf("%q", file.PreviousPath), OnPress: func() error { return destination(file.PreviousPath) }},
						{CommandID: "restore.destination.current", Verb: "restore", Label: fmt.Sprintf("%q", file.Path), OnPress: func() error { return destination(file.Path) }},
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
		Title:  "Choose restore source",
		Prompt: "Choose which side to restore to the working tree.",
		Items: []*types.MenuItem{
			{CommandID: "restore.source.left", Verb: "restore", Keys: []gocui.Key{gocui.NewKeyRune('l')}, Label: "Left: " + leftLabel, OnPress: func() error { return chooseSource(left, leftLabel, true) }},
			{CommandID: "restore.source.right", Verb: "restore", Keys: []gocui.Key{gocui.NewKeyRune('r')}, Label: "Right: " + rightLabel, OnPress: func() error { return chooseSource(right, rightLabel, false) }},
		},
	})
}

type restorePathPair struct {
	source, destination string
}

func reviewRestore(c *ControllerCommon, source, label string, paths []restorePathPair, check func() error, done func()) error {
	tree := c.Git().WorkingTree
	if source != git_commands.ComparisonIndex {
		label = markedSummary(label)
	}
	return c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: "Checking restore destinations…"}, func(gocui.Task) error {
		plans := make([]*git_commands.FileRestore, 0, len(paths))
		descriptions := make([]string, 0, len(paths))
		destinations := make(map[string]bool)
		for _, path := range paths {
			if destinations[path.destination] {
				return fmt.Errorf("multiple sources selected for %q", path.destination)
			}
			destinations[path.destination] = true
			plan, err := tree.PrepareFileRestore(source, path.source, path.destination)
			if err != nil {
				return err
			}
			plans = append(plans, plan)
			descriptions = append(descriptions, plan.Description)
		}
		c.OnUIThread(func() error {
			if err := check(); err != nil {
				return err
			}
			c.Confirm(types.ConfirmOpts{
				Title:  "Restore files",
				Prompt: fmt.Sprintf("%s %s\n\n%s\n\n%s The index is preserved.", promptmark.Label("Source:"), label, strings.Join(descriptions, "\n"), promptmark.Warn("Local changes at these paths may be overwritten.")),
				HandleConfirm: func() error {
					if err := check(); err != nil {
						return err
					}
					return c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: "Restoring files…"}, func(gocui.Task) error {
						defer c.OnUIThread(func() error {
							if err := check(); err != nil {
								return err
							}
							done()
							return nil
						})
						for i, plan := range plans {
							if err := plan.Apply(); err != nil {
								return fmt.Errorf("completed %d of %d restores: %w", i, len(plans), err)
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
