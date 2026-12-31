package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// titlePathOf names the file that the title of a diff is about: both paths of a file that has another path on
// the old side, as the file lists show a rename, and otherwise its one path. A narrow title keeps the new file's
// name (see gocui's diffHeaderLayout).
func titlePathOf(oldSide types.FileRevision, newSide types.FileRevision) string {
	if oldSide.Path == newSide.Path || oldSide.Source == types.FileAbsent || newSide.Source == types.FileAbsent {
		return newSide.Path
	}
	return oldSide.Path + " → " + newSide.Path
}

// workingDiffHeader names the compared versions, retaining dirty markers on their sides.
func workingDiffHeader(c *ControllerCommon, session *filediff.EditSession) []string {
	if c != nil && c.Contexts().CommitFiles != nil && c.Contexts().CommitFiles.Comparison != nil && c.Context().CurrentSide() == c.Contexts().CommitFiles {
		return nil
	}
	committed := session.HeadHash()
	if len(committed) > 8 {
		committed = committed[:8]
	}
	if committed == "" {
		committed = "…"
	}
	staged, working := "Stgd", "Work"
	for _, side := range []filediff.Side{filediff.SideOld, filediff.SideNew} {
		if session.Modified(side) {
			if session.IsIndexSide(side) {
				staged += "*"
			}
			if session.IsWorkingSide(side) {
				working += "*"
			}
		}
	}
	return comparisonTabs(committed, staged, working)
}

// comparisonTabs names the three comparisons of a working file by their versions: Committed and Working,
// Committed and Staged, Staged and Working, in the order of the tabs.
func comparisonTabs(committed string, staged string, working string) []string {
	return []string{fmt.Sprintf("%s vs %s", committed, working), fmt.Sprintf("%s vs %s", committed, staged), fmt.Sprintf("%s vs %s", staged, working)}
}
