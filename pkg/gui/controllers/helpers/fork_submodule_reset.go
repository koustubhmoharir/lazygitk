package helpers

import (
	"errors"
	"path"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// Fork: what a hard reset and "Nuke working tree" do to submodules with changes
// (docs-master/fork/Guide.md). A hard reset asks whether to keep or to stash
// them; the nuke stashes.

// SubmoduleResetOffer is the menu that takes the place of a hard reset's
// confirmation when submodules have changes.
type SubmoduleResetOffer struct {
	Title, Prompt string
	Plan          git_commands.SubmoduleResetPlan
	// Choose runs the reset; stash says which item was chosen.
	Choose   func(stash bool) error
	OnCancel func() error
}

func OfferSubmoduleReset(c *HelperCommon, offer SubmoduleResetOffer) error {
	var blocked *types.DisabledReason
	if offer.Plan.Blocked != nil {
		blocked = &types.DisabledReason{Text: resetBlockedText(c.Tr, offer.Plan.Blocked)}
	}
	return c.Menu(types.CreateMenuOptions{
		Title:  offer.Title,
		Prompt: JoinParagraphs(offer.Prompt, submodulesWithChanges(c.Tr, offer.Plan)),
		Items: []*types.MenuItem{
			{
				Label: c.Tr.SubmoduleResetKeep, Tooltip: c.Tr.SubmoduleResetKeepTooltip,
				CommandID: "submodule.reset-keep", Verb: "keep-submodule-changes",
				OnPress: func() error { return offer.Choose(false) },
			},
			{
				Label: c.Tr.SubmoduleResetStash, Tooltip: submoduleStashTooltip(c.Tr, offer.Plan),
				CommandID: "submodule.reset-stash", Verb: "stash-submodule-changes",
				DisabledReason: blocked,
				OnPress:        func() error { return offer.Choose(true) },
			},
		},
		OnCancel: offer.OnCancel,
	})
}

// submodulesWithChanges says what holds for either item of the menu.
func submodulesWithChanges(tr *i18n.TranslationSet, plan git_commands.SubmoduleResetPlan) string {
	removed := ""
	if len(plan.Removed) > 0 {
		removed = utils.ResolvePlaceholderString(tr.SubmoduleResetKeepsRemoved,
			map[string]string{"paths": markedPaths(plan.Removed, ", ")})
	}
	return JoinParagraphs(
		utils.ResolvePlaceholderString(tr.SubmodulesWithChanges,
			map[string]string{"paths": markedPaths(plan.Changed, ", ")}),
		NewSubmodulesNote(tr, plan.New),
		removed)
}

func submoduleStashTooltip(tr *i18n.TranslationSet, plan git_commands.SubmoduleResetPlan) string {
	return JoinParagraphs(tr.SubmoduleResetStashTooltip, StashedSubmodulesWarning(tr, plan.Stash),
		StagedCommitsWarning(tr, plan.Unstage), LeftBehindWarning(tr, plan.LeftBehind))
}

// SubmoduleResetSaid is all that the menu says about the submodules, "" when
// there is no menu. A reset is refused when this no longer holds.
func SubmoduleResetSaid(tr *i18n.TranslationSet, plan git_commands.SubmoduleResetPlan) string {
	if len(plan.Changed) == 0 {
		return ""
	}
	blocked := ""
	if plan.Blocked != nil {
		blocked = resetBlockedText(tr, plan.Blocked)
	}
	return JoinParagraphs(submodulesWithChanges(tr, plan), submoduleStashTooltip(tr, plan), blocked)
}

// resetBlockedText says why a hard reset is refused for the submodules.
func resetBlockedText(tr *i18n.TranslationSet, blocked error) string {
	return InTheWayError(tr, tr.SubmoduleInTheWayReset, nil, blocked).Error()
}

// ReinspectSubmoduleReset reads the submodules again, just before the reset to
// target, and refuses when they are no longer as said. Call it from a worker.
func ReinspectSubmoduleReset(
	c *HelperCommon, git *commands.GitCommand, target, said string,
) (git_commands.SubmoduleResetPlan, error) {
	plan, err := git.Submodule.InspectSubmoduleReset(target)
	if err == nil && SubmoduleResetSaid(c.Tr, plan) != said {
		err = errors.New(c.Tr.SubmodulesChangedResetMsg)
	}
	return plan, err
}

// ResetWithSubmodules runs reset, the parent's hard reset that leaves the
// submodules alone, and takes them along. With stash their changes are stashed
// and they are checked out at the recorded commits. Without it, those that were
// in step follow, and those with changes stay as they are. report says what was
// not updated; call it after the refresh. Call this from a worker.
func ResetWithSubmodules(
	c *HelperCommon, git *commands.GitCommand, generation int, task gocui.Task,
	plan git_commands.SubmoduleResetPlan, stash bool, reset func() error,
) (report func(), err error) {
	if !stash {
		follow := CaptureSubmodules(c, git, generation)
		follow.Keep(plan.Changed)
		err = reset()
		follow.Follow(task, err)
		return follow.Report, err
	}

	report = func() {}
	if err := StashSubmoduleChanges(git, plan); err != nil {
		return report, err
	}
	if err := reset(); err != nil {
		return report, err
	}
	failures := UpdateResetSubmodules(c.Tr, git, plan, task)
	if len(failures) > 0 {
		report = func() {
			c.OnUIThread(func() error {
				AlertSubmoduleFailures(c, failures)
				return nil
			})
		}
	}
	return report, nil
}

// StashSubmoduleChanges unstages the submodule commits that are staged below,
// and stashes the uncommitted changes.
func StashSubmoduleChanges(git *commands.GitCommand, plan git_commands.SubmoduleResetPlan) error {
	if err := git.Submodule.UnstageSubmoduleCommits(plan.Unstage); err != nil {
		return err
	}
	for _, p := range plan.Stash {
		if err := git.Submodule.Stash(&models.SubmoduleConfig{Path: p}); err != nil {
			return err
		}
	}
	return nil
}

// UpdateResetSubmodules checks out, without force, the commits that the parent
// records after the reset, and returns a line for each submodule that failed.
func UpdateResetSubmodules(tr *i18n.TranslationSet, git *commands.GitCommand, plan git_commands.SubmoduleResetPlan, task gocui.Task) []string {
	var failures []string
	for _, p := range plan.Restored {
		if err := git.Submodule.UpdateToRecorded(&models.SubmoduleConfig{Path: p}, false, task); err != nil {
			failures = append(failures, SubmoduleFailure(tr, p, err))
		}
	}
	return failures
}

// AlertSubmoduleFailures is for the UI thread.
func AlertSubmoduleFailures(c *HelperCommon, failures []string) {
	c.Alert(c.Tr.SubmodulesNotUpdatedTitle, strings.Join(failures, "\n"))
}

func markedPaths(paths []string, separator string) string {
	return strings.Join(lo.Map(paths, func(p string, _ int) string { return promptmark.Folder(p) }), separator)
}

// StashedSubmodulesWarning is "" when nothing is stashed.
func StashedSubmodulesWarning(tr *i18n.TranslationSet, paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	return utils.ResolvePlaceholderString(tr.NukeStashesSubmodules,
		map[string]string{"paths": markedPaths(paths, "\n")})
}

// NewSubmodulesNote is "" without new submodules.
func NewSubmodulesNote(tr *i18n.TranslationSet, paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	return utils.ResolvePlaceholderString(tr.NukeKeepsNewSubmodules,
		map[string]string{"paths": markedPaths(paths, ", ")})
}

// StagedCommitsWarning is "" when nothing is staged below.
func StagedCommitsWarning(tr *i18n.TranslationSet, staged []git_commands.SubmoduleStagedCommits) string {
	var lines []string
	for _, entry := range staged {
		for _, child := range entry.Submodules {
			lines = append(lines, utils.ResolvePlaceholderString(tr.SubmoduleWillBeUnstaged, map[string]string{
				"path":   promptmark.Folder(path.Join(entry.Path, child)),
				"parent": promptmark.Folder(entry.Path),
			}))
		}
	}
	return strings.Join(lines, "\n")
}

// LeftBehindWarning is "" when no commits are on no branch.
func LeftBehindWarning(tr *i18n.TranslationSet, leftBehind []git_commands.SubmoduleLeftBehind) string {
	if len(leftBehind) == 0 {
		return ""
	}
	lines := lo.Map(leftBehind, func(left git_commands.SubmoduleLeftBehind, _ int) string {
		template := tr.SubmoduleLeftBehindCommits
		if left.Count == 1 {
			template = tr.SubmoduleLeftBehindOneCommit
		}
		return utils.ResolvePlaceholderString(template,
			map[string]string{"path": left.Path, "count": strconv.Itoa(left.Count)})
	})
	return strings.Join(lines, "\n")
}

// JoinParagraphs leaves out the empty ones.
func JoinParagraphs(paragraphs ...string) string {
	return strings.Join(lo.Compact(paragraphs), "\n\n")
}
