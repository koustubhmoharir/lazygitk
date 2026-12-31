package gui

import (
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/alecthomas/chroma/v2"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation/authors"
	"github.com/jesseduffield/lazygit/pkg/gui/style"
	"github.com/jesseduffield/lazygit/pkg/theme"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: draws the blame of a file as text for the blame view, one screen line per line of the file.
// The text is highlighted as the diff view highlights a file (see fork_file_highlight.go). Before the
// line number come the blame columns, which show what the Commits panel shows: a short hash, the
// date and the author. They are shown on the first line of each run of consecutive lines from one
// commit, and left blank on the others, so that a run reads as one.

const (
	// blameAuthorMinWidth and blameAuthorMaxWidth bound the author's column.
	blameAuthorMinWidth = 8
	blameAuthorMaxWidth = 20
	// blameAuthorWidthDivisor makes the author's column a sixth of the view's width, within the
	// bounds above.
	blameAuthorWidthDivisor = 6
	// blameBar separates the blame columns from the line number.
	blameBar = "│"
	// blameRunEntry256Dark and blameRunEntry256Light are the entries of the 256-colour palette
	// nearest to the palette's Surface0 for each background: #303030 for Mocha's #313244 and
	// #d0d0d0 for Latte's #ccd0da.
	blameRunEntry256Dark  = 236
	blameRunEntry256Light = 252
)

// blameFormats are the settings of the blame's columns, as the user configured them: the length of
// the short hash, and the date formats that the Commits panel uses.
type blameFormats struct {
	hashLength      int
	tabWidth        int
	timeFormat      string
	shortTimeFormat string
}

// blameColumns are the widths of the blame columns, which are shown in the order: hash, date,
// author. A column with width 0 is not shown.
type blameColumns struct {
	hashWidth, dateWidth, authorWidth int
}

// blameColumnsFor returns the blame columns for a view width columns wide, which the bar and the line
// number follow. The author is dropped first, then the date, so that the text keeps at least half the
// width. The hash is kept, and is cut only when the view is too narrow for it.
func blameColumnsFor(width int, hashWidth int, dateWidth int, numberWidth int) blameColumns {
	// The text keeps at least half of the width, and the bar and the line number take the rest of
	// the room that the blame columns don't.
	budget := width - width/2 - (1 + numberWidth + 1)
	columns := blameColumns{hashWidth: hashWidth, dateWidth: dateWidth, authorWidth: blameAuthorWidth(width)}
	if columns.width() <= budget {
		return columns
	}
	columns.authorWidth = 0
	if columns.width() <= budget {
		return columns
	}
	columns.dateWidth = 0
	columns.hashWidth = max(0, min(hashWidth, budget))
	return columns
}

// blameAuthorWidth returns the width of the author's column in a view width columns wide.
func blameAuthorWidth(width int) int {
	return min(max(width/blameAuthorWidthDivisor, blameAuthorMinWidth), blameAuthorMaxWidth)
}

// width returns the width of the blame columns with their separators.
func (c blameColumns) width() int {
	total, shown := 0, 0
	for _, w := range []int{c.hashWidth, c.dateWidth, c.authorWidth} {
		if w > 0 {
			total += w
			shown++
		}
	}
	if shown > 0 {
		total += shown - 1
	}
	return total
}

// renderBlame returns the blame of the file at path, as text with one line for each line of the file.
// width is the view's width in columns, and now is the time that the dates are shown relative to.
// notCommitted is the text that a run of lines not committed yet shows in place of a commit. arrived is called
// from a goroutine as the colours of the text come.
func renderBlame(blame git_commands.BlameResult, path string, width int, appearance fileHighlightAppearance, formats blameFormats, now time.Time, notCommitted string, arrived func()) (*lazyRows, *blameReview) {
	if len(blame.Lines) == 0 {
		return newLazyRows(rowSource{}), nil
	}

	numberWidth := len(strconv.Itoa(len(blame.Lines)))
	hashWidth := max(formats.hashLength, 1)
	dateWidth := blameDateWidth(blame.Commits, formats, now)
	columns := blameColumnsFor(width, hashWidth, dateWidth, numberWidth)
	drawer := newBlameDrawer(path, blame, columns, formats, appearance, now, notCommitted)

	lines := drawer.side.lines
	// Porcelain records describe lines without their original terminators.
	// Separate them with LF without adding a fictitious final cursor row.
	lines[len(lines)-1].Ending = ""
	if formats.tabWidth < 1 {
		formats.tabWidth = 4
	}
	drawer.formats.tabWidth = filediff.DisplayTabWidth(formats.tabWidth, lines)
	review := &blameReview{
		closed:   &atomic.Bool{},
		path:     path,
		language: drawer.language,
		lines:    lines,
		tab:      drawer.formats.tabWidth,
		numbers:  gocui.ColumnRange{Start: columns.width() + 1, End: columns.width() + numberWidth + 2},
		editor:   filediff.NewTextEditor(filediff.NewBuffer(filediff.Document{Lines: lines, Exists: true}), drawer.formats.tabWidth),
	}
	// The text of a line is drawn when it is read, and what is before it here, as it takes the colours of
	// the authors and the ages, which only one goroutine may use.
	margins := make([]string, len(blame.Lines))
	run := -1
	for i, line := range blame.Lines {
		startsRun := i == 0 || blame.Lines[i-1].CommitHash != line.CommitHash
		if startsRun {
			run++
		}
		// Alternate runs are tinted, so that neighbouring runs are easy to tell apart.
		background := ""
		if run%2 == 1 {
			background = drawer.runBackground
		}
		margins[i] = drawer.margin(i, background, drawer.area(line, startsRun))
	}

	draw := func() func(i int, alone bool) string {
		escapes := newEscapeMemo()
		return func(i int, alone bool) string { return margins[i] + drawer.text(i, alone, escapes) }
	}
	syntax := drawer.side.syntax
	syntax.start(len(lines), review.closed.Load, arrived)
	return newLazyRows(rowSource{count: len(lines), draw: draw(), drawOnUI: draw(), final: syntax.has, wait: syntax.wait}), review
}

// blameDateWidth returns the width of the widest date among the commits, which is the width of the
// date column. It is 0 when there are no commits.
func blameDateWidth(commits map[string]git_commands.BlameCommit, formats blameFormats, now time.Time) int {
	widest := 0
	for _, commit := range commits {
		widest = max(widest, utils.StringWidth(blameDate(commit, formats, now)))
	}
	return widest
}

// blameDate returns the date of a commit in the form the Commits panel shows it, uncoloured.
func blameDate(commit git_commands.BlameCommit, formats blameFormats, now time.Time) string {
	return utils.UnixToDateSmart(now, commit.AuthorTime, formats.timeFormat, formats.shortTimeFormat)
}

// blameDrawer holds what the rows of a blame are drawn from.
type blameDrawer struct {
	// language is what the text is coloured as (see highlight.FileLanguage).
	language      highlight.FileLanguage
	blame         git_commands.BlameResult
	columns       blameColumns
	formats       blameFormats
	now           time.Time
	notCommitted  string
	numberWidth   int
	formatter     chroma.Formatter
	subduedStyle  *chroma.Style
	side          fileSide
	runBackground string
	appearance    fileHighlightAppearance
	ageColours    map[string]string
}

// newBlameDrawer prepares the drawing of a blame: the text of its lines, highlighted, and the colours.
func newBlameDrawer(path string, blame git_commands.BlameResult, columns blameColumns, formats blameFormats, appearance fileHighlightAppearance, now time.Time, notCommitted string) *blameDrawer {
	side, language := blameTextSide(path, blame.Lines, appearance)
	return &blameDrawer{
		language:      language,
		blame:         blame,
		columns:       columns,
		formats:       formats,
		now:           now,
		notCommitted:  notCommitted,
		numberWidth:   len(strconv.Itoa(len(blame.Lines))),
		formatter:     forkFileHighlightFormatter(appearance.trueColor),
		subduedStyle:  forkLineNumberStyle(appearance.lightBackground),
		side:          side,
		runBackground: forkBlameRunBackground(appearance),
		appearance:    appearance,
		ageColours:    make(map[string]string),
	}
}

// blameTextSide returns the text of the lines, with control characters shown and each line's
// syntax highlighted, as the diff view does.
func blameTextSide(path string, lines []git_commands.BlameLine, appearance fileHighlightAppearance) (fileSide, highlight.FileLanguage) {
	filediffLines := make([]filediff.Line, len(lines))
	for i, line := range lines {
		filediffLines[i] = filediff.Line{Text: line.Text, Ending: "\n"}
	}
	lexer, language := highlight.Language(path, firstLineOf(filediffLines), appearance.choices)
	return newFileSide(lexer, filediffLines, appearance), language
}

// area returns the blame columns of a line, exactly as wide as the columns. A line that starts a run
// shows its commit, or the text that a run not committed yet has; the others leave the columns blank.
func (d *blameDrawer) area(line git_commands.BlameLine, startsRun bool) string {
	width := d.columns.width()
	if !startsRun {
		return strings.Repeat(" ", width)
	}
	if line.Uncommitted {
		text := utils.TruncateWithEllipsis(d.notCommitted, width)
		return d.subdued(utils.WithPadding(text, width, utils.AlignLeft))
	}

	commit := d.blame.Commits[line.CommitHash]
	var cells []string
	if d.columns.hashWidth > 0 {
		hash := commit.Hash[:min(len(commit.Hash), d.columns.hashWidth)]
		cells = append(cells, utils.WithPadding(theme.DefaultTextColor.Sprint(hash), d.columns.hashWidth, utils.AlignLeft))
	}
	if d.columns.dateWidth > 0 {
		date := style.FgBlue.Sprint(blameDate(commit, d.formats, d.now))
		cells = append(cells, utils.WithPadding(date, d.columns.dateWidth, utils.AlignLeft))
	}
	if d.columns.authorWidth > 0 {
		cells = append(cells, authors.AuthorWithLength(commit.AuthorName, d.columns.authorWidth))
	}
	return strings.Join(cells, " ")
}

// margin returns what the screen line of the file line at index i has before the text: its blame columns,
// painted with the run's background, then the bar and the line number.
func (d *blameDrawer) margin(i int, background string, area string) string {
	var b strings.Builder
	paint(&b, background, area)
	b.WriteString(resetStyle)
	b.WriteString(d.subdued(blameBar))
	line := d.blame.Lines[i]
	colour, ok := d.ageColours[line.CommitHash]
	if !ok {
		colour = blameAgeStyle(d.now, d.blame.Commits[line.CommitHash].AuthorTime, line.Uncommitted, d.appearance)
		d.ageColours[line.CommitHash] = colour
	}
	b.WriteString(colour)
	fmt.Fprintf(&b, "%*d", d.numberWidth, i+1)
	b.WriteString(resetStyle)
	b.WriteString(" ")
	return b.String()
}

// text returns the highlighted text of the file line at index i. The text is formatted line by line and
// every line ends its colours, so that none carries over to the next.
func (d *blameDrawer) text(i int, alone bool, escapes *escapeMemo) string {
	var b strings.Builder
	src := lineSource{text: d.side.lines[i].Text, tabWidth: d.formats.tabWidth}
	tokens := d.side.syntax.tokensOf(i, showControlCharacters(src.text), alone)
	for _, r := range joinRuns(src.runs(tokens, nil, -1)) {
		b.WriteString(escapes.format(d.formatter, d.side.style, r.token))
	}
	b.WriteString(resetStyle)
	return b.String()
}

// subdued returns text in the subdued colour the fork uses for line numbers.
func (d *blameDrawer) subdued(text string) string {
	return formatToken(d.formatter, d.subduedStyle, chroma.Token{Type: chroma.LineNumbers, Value: text})
}

// forkBlameRunBackground returns the escape sequence that tints the alternate runs of a blame, in the
// colour depth of the appearance.
func forkBlameRunBackground(appearance fileHighlightAppearance) string {
	if appearance.trueColor {
		return trueColourBackground(config.ForkPaletteRunBackground(appearance.lightBackground))
	}
	if appearance.lightBackground {
		return indexedBackground(blameRunEntry256Light)
	}
	return indexedBackground(blameRunEntry256Dark)
}
