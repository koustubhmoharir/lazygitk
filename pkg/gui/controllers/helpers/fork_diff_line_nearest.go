package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the diff editor hands the focused diff the line its caret is on, and the diff selects the row that shows
// that line, or the nearest row when the line is folded away (see controllers/fork_diff_editor_return.go).

// NearestDiffLineBufferLine returns the buffer line of the content row of the diff in view whose new-side line is
// nearest to newLine (zero-based), with a row that shows the line exactly preferred. ok is false when the diff has no
// content rows. Headers are not rows that can be nearest.
func (self *DiffLineHelper) NearestDiffLineBufferLine(view *gocui.View, newLine int) (bufferLine int, ok bool) {
	identities := self.resolveDiffLineIdentities(diffLineContents(view))
	bestDistance := -1
	for line, infos := range identities {
		for _, info := range infos {
			switch info.Type {
			case types.DiffLineAdded, types.DiffLineContext, types.DiffLineDeleted:
			case types.DiffLineFileHeader, types.DiffLineHunkHeader, types.DiffLineOther:
				continue
			}
			distance := info.NewLine - 1 - newLine
			if distance < 0 {
				distance = -distance
			}
			if bestDistance == -1 || distance < bestDistance {
				bestDistance, bufferLine, ok = distance, line, true
			}
		}
	}
	return bufferLine, ok
}
