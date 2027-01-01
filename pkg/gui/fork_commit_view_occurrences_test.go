package gui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

func TestOccurrenceStops(t *testing.T) {
	long := strings.Repeat("word ", 20)
	before := "keep needle\nold needle\nchanged needle\nsame\n"
	after := "keep needle\nchanged Needle\nsame\n" + long + "needle needle\n"

	for _, c := range []struct {
		name   string
		layout config.DiffLayout
		width  int
	}{
		{"one column", config.DiffLayoutInline, 60},
		{"side by side", config.DiffLayoutSideBySide, 60},
	} {
		t.Run(c.name, func(t *testing.T) {
			options := types.FileDiffOptions{Context: 3, FoldFormat: "%d lines", WrapLines: true, TabWidth: 4, Layout: c.layout}
			_, review := renderReview("f.txt", newFilePair(before, after), options, indexedAppearance, c.width, 0, testWork)

			var found []string
			for _, stop := range review.occurrenceStops("needle") {
				row := review.rows[stop.offset]
				assert.Equal(t, 0, row.segment)
				assert.True(t, stop.match)
				assert.GreaterOrEqual(t, stop.rows, 1)
				if stop.offset+stop.rows < len(review.rows) {
					assert.Equal(t, 0, review.rows[stop.offset+stop.rows].segment, "a stop takes all the rows of its line")
				}
				found = append(found, fmt.Sprintf("%d,%d", row.Old, row.New))
			}
			assert.NotContains(t, found, "0,0", "an unchanged line doesn't count")
			assert.Contains(t, strings.Join(found, " "), ",3", "the added line counts once")
			assert.Len(t, found, 3, "two removed lines and an added one")
			assert.Empty(t, review.occurrenceStops("NEEDLE"))
			assert.Empty(t, review.occurrenceStops(""))
		})
	}
}

func TestPageOccurrences(t *testing.T) {
	source := &fakeCommitViewSource{
		header:  testHeader(),
		files:   []git_commands.ChangedFile{modified("a.txt", 1, 1), modified("b-long.txt", 5000, 0), modified("c.txt", 1, 1)},
		counted: []string{"b-long.txt", "c.txt"},
	}
	page := newTestCommitViewPage(source, 80)
	page.task.Text = "new of"
	var stops []string
	page.add = func(b *pageBlock) {
		for _, stop := range b.stops {
			stops = append(stops, fmt.Sprintf("%s %t", b.file.Path, stop.match))
		}
	}
	readPage(t, page)
	assert.Equal(t, []string{"b-long.txt false", "c.txt true"}, stops,
		"only files that Git names count, and one whose diff isn't shown has its heading")
	assert.Equal(t, "new of", source.text)
}
