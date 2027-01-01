package gui

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

// Fork: the occurrences of the text filter in the changed lines of a commit's files. A stop is a row
// of a file's diff that is a changed line with the text, on either side, and which is counted only when
// Git names the file for the text (see CommitCommands.FilesWithTextChange). The stops are found from
// the rows of the review, so that an unchanged line never counts. They are shown by the view (see
// gocui/fork_occurrences.go), on the page of a commit, and on the diff of a file.

// occurrenceLinesAbove is how many lines above its first occurrence a page or a file is shown when it
// lands on it.
const occurrenceLinesAbove = 3

// reviewStop is a stop of a review: the offset of its first row in the review's rows, how many rows
// it takes, which is more than one for a line that is wrapped side by side, and whether the text is
// highlighted there. A heading is a stop that is not highlighted.
type reviewStop struct {
	offset, rows int
	match        bool
}

// counts reports whether Git names the file for the text filter.
func (p *commitViewPage) counts(path string) bool {
	return p.counted != nil && p.counted.Includes(path)
}

// occurrenceStops returns the stops of a file's diff for the text: each changed row (a removed line,
// an added line or a pair of them) that has the text in a line. The text is literal and
// case-sensitive. A plain text has none.
func (r *diffReview) occurrenceStops(text string) []reviewStop {
	if text == "" || r.plain {
		return nil
	}
	var stops []reviewStop
	for i := 0; i < len(r.rows); {
		first, row := i, r.rows[i]
		for i++; i < len(r.rows) && r.rows[i].segment > 0; i++ {
		}
		if row.Kind == filediff.RowChange &&
			(row.Old >= 0 && strings.Contains(r.lines[filediff.SideOld][row.Old].Text, text) ||
				row.New >= 0 && strings.Contains(r.lines[filediff.SideNew][row.New].Text, text)) {
			stops = append(stops, reviewStop{offset: first, rows: i - first, match: true})
		}
	}
	return stops
}

// occurrenceView returns what the view shows for stops of a review whose first row is at the buffer
// line first.
func occurrenceView(first int, stops []reviewStop) []gocui.OccurrenceStop {
	lines := make([]gocui.OccurrenceStop, len(stops))
	for i, stop := range stops {
		lines[i] = gocui.OccurrenceStop{Line: first + stop.offset, Lines: stop.rows, Match: stop.match}
	}
	return lines
}

// landOnOccurrence puts the view on its first occurrence once the content has been read to it, when a
// landing is planned for what the view shows (see MainContext.PlanLanding). The view shows the top
// until then, and a view that was scrolled or focused meanwhile stays where it is. It starts once the
// paint that showed the content has finished, since that paint settles the view's place.
func (gui *Gui) landOnOccurrence(view *gocui.View, pane *context.MainContext, identity string) {
	gui.c.OnUIThread(func() error {
		if !pane.Landing(identity) {
			return nil
		}
		gui.helpers.DiffLine.ReadOnToFind(view,
			func() (int, bool) { return view.OccurrenceViewLine(0) },
			func(int) {
				if pane.Landing(identity) {
					view.SelectOccurrence(0, occurrenceLinesAbove)
				}
				pane.EndLanding()
			})
		return nil
	})
}

// showOccurrences shows the stops of the page that its blocks have given so far, on the view
// that shows the page.
func (p *pageReview) showOccurrences() {
	var lines []gocui.OccurrenceStop
	for _, s := range p.stops {
		lines = append(lines, occurrenceView(s.block.review.first, []reviewStop{s.stop})...)
	}
	p.view.SetOccurrences(p.text, lines)
}
