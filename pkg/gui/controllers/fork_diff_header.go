package controllers

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

// workingDiffHeader names the compared versions, retaining dirty markers on their sides.
func workingDiffHeader(_ *ControllerCommon, session *filediff.EditSession) []string {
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
	return []string{fmt.Sprintf("%s vs %s", committed, working), fmt.Sprintf("%s vs %s", committed, staged), fmt.Sprintf("%s vs %s", staged, working)}
}
