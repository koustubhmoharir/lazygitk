package gui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/alecthomas/chroma/v2"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: renders the inline diff of one file as text for the diff view. The rows are laid out
// by filediff; this file colours and draws them, one line of text per row. Every row starts
// with an OSC 1717 record that states its line, in the form parseDiffLineMetadata reads, so
// that the view can tell which line of the file a row shows. What a row needs is found when the row is
// drawn, as most rows of a large file never are.

// resetStyle ends every colour and style the text has set.
const resetStyle = "\x1b[0m"

// clearToLineEnd fills the rest of a row with the background that is set, so that a changed
// line's tint runs the full width of the view (see gocui's trailing fill).
const clearToLineEnd = "\x1b[K"

// plainStyle colours nothing: text in it is written as it is.
var plainStyle = chroma.MustNewStyle("fork-plain", chroma.StyleEntries{})

// diffNotes are the notes the built-in view shows at the end of a row, as the interface's text
// gives them.
type diffNotes struct {
	// noFinalNewline marks the last line of a file that has no newline at its end.
	noFinalNewline string
	// carriageReturn marks a line that ends in a carriage return before its newline, where the
	// line it is paired with doesn't. The carriage return is otherwise invisible.
	carriageReturn string
}

// filePair is the lines of the two sides of a diff, and what matches them. The matching of a large file is
// kept for the editor, which matches the same lines (see types.FileDiffLoad).
type filePair struct {
	old, new []filediff.Line
	differ   *filediff.Differ
}

func newFilePair(oldContent, newContent string) filePair {
	return filePair{old: filediff.SplitLines(oldContent), new: filediff.SplitLines(newContent), differ: &filediff.Differ{}}
}

// newFileDiff prepares the diff of two files for either layout: the blocks that differ between them,
// and what the rows are drawn from.
func newFileDiff(path string, pair filePair, opts types.FileDiffOptions, appearance fileHighlightAppearance) (*inlineDiff, []filediff.Block) {
	var matcher filediff.Matcher = filediff.LineMatcher{IgnoreWhitespace: opts.IgnoreWhitespace}
	blocks := pair.differ.Match(matcher, pair.old, pair.new)
	return newInlineDiff(path, pair.old, pair.new, blocks, opts, appearance), blocks
}

// inlineDiff holds what the rows of one file's diff are drawn from. Its methods don't change it, but for
// escapes, so a copy with other escapes can draw at the same time.
type inlineDiff struct {
	path      string
	old, new  fileSide
	blocks    []filediff.Block
	notes     diffNotes
	formatter chroma.Formatter
	// subduedStyle colours the text that is not the file's: line numbers, folds and notes.
	subduedStyle *chroma.Style
	// faintStyle colours the hatching of a side-by-side column that has no line.
	faintStyle *chroma.Style
	bgs        diffBackgrounds
	foldFormat string
	// oldWidth and newWidth are the widths of the line-number columns: the digits of the
	// largest number on each side.
	oldWidth, newWidth int
	// escapes formats the tokens of the drawing from the escapes of their styles (see formatText).
	// It belongs to one goroutine. With none, each token is formatted directly.
	escapes *escapeMemo
	// columnWidth is the width of each column of a side-by-side row, and tabWidth the width a tab
	// stops at. wrapLines says whether a line too long for its column wraps, rather than being cut.
	scroll      int
	columnWidth int
	tabWidth    int
	wrapLines   bool
	// activeSide is the side the editing keys act on, when a side is shown as active (see
	// types.FileDiffOptions.ActiveSide).
	activeSide *filediff.Side
	// alone colours the lines whose tokens haven't come yet by themselves (see fileSyntax.tokensOf).
	alone bool
}

// newInlineDiff prepares the diff of the two sides, which are split into lines, and of the
// blocks that differ between them.
func newInlineDiff(path string, oldLines, newLines []filediff.Line, blocks []filediff.Block, opts types.FileDiffOptions, appearance fileHighlightAppearance) *inlineDiff {
	notes := diffNotes{noFinalNewline: opts.NoFinalNewlineNote, carriageReturn: opts.CarriageReturnNote}
	// Finding the lexer of a name takes milliseconds, so it is done once for the two sides.
	lexer := highlight.ForPath(path)
	return &inlineDiff{
		path:         path,
		old:          newFileSide(lexer, oldLines, appearance),
		new:          newFileSide(lexer, newLines, appearance),
		blocks:       blocks,
		notes:        notes,
		formatter:    forkFileHighlightFormatter(appearance.trueColor),
		subduedStyle: forkLineNumberStyle(appearance.lightBackground),
		faintStyle:   forkFaintStyle(appearance.lightBackground),
		bgs:          forkDiffBackgrounds(appearance),
		foldFormat:   opts.FoldFormat,
		oldWidth:     len(strconv.Itoa(len(oldLines))),
		newWidth:     len(strconv.Itoa(len(newLines))),
		tabWidth:     filediff.DisplayTabWidth(opts.TabWidth, oldLines, newLines),
		wrapLines:    opts.WrapLines,
		activeSide:   opts.ActiveSide,
	}
}

// blockOf returns the block that line i of a side is in.
func (d *inlineDiff) blockOf(s filediff.Side, i int) (filediff.Block, bool) {
	return blockWithLine(d.blocks, s, i)
}

// blockWithLine returns the one of the blocks, which are in order, that line i of a side is in.
func blockWithLine(blocks []filediff.Block, s filediff.Side, i int) (filediff.Block, bool) {
	k := sort.Search(len(blocks), func(k int) bool {
		_, end := blockLines(blocks[k], s)
		return end > i
	})
	if k == len(blocks) {
		return filediff.Block{}, false
	}
	start, _ := blockLines(blocks[k], s)
	return blocks[k], start <= i
}

// blockLines returns the range of a side's lines that the block covers.
func blockLines(blk filediff.Block, s filediff.Side) (start, end int) {
	if s == filediff.SideOld {
		return blk.OldStart, blk.OldEnd
	}
	return blk.NewStart, blk.NewEnd
}

// pairedLine returns the line of the other side that line i of a side is paired with, or -1: the k-th old
// line of a block is paired with its k-th new line, as a side-by-side diff pairs them. Both the read views
// and the editor mark their paired lines with it.
func pairedLine(blocks []filediff.Block, s filediff.Side, i int) int {
	blk, ok := blockWithLine(blocks, s, i)
	if !ok {
		return -1
	}
	start, _ := blockLines(blk, s)
	otherStart, otherEnd := blockLines(blk, 1-s)
	if other := otherStart + i - start; other < otherEnd {
		return other
	}
	return -1
}

// deletionNewLine returns the new-file line that a deletion in blk is stated at: the line that
// follows the deletion, as git numbers it in a diff with context lines (see parseFileSection).
// A new side without lines has no such line, and git states 0 there.
func deletionNewLine(blk filediff.Block, newLineCount int) int {
	if newLineCount == 0 {
		return 0
	}
	return blk.NewStart + 1
}

// drawRow returns the text of one inline row, which starts with its records.
func (d *inlineDiff) drawRow(row filediff.Row) string {
	switch row.Kind {
	case filediff.RowFold:
		return d.drawFold(row)
	case filediff.RowContext:
		return d.drawLine(d.rowRecords(row), row.Old+1, row.New+1, lineShown{side: &d.new, index: row.New, marker: " "})
	case filediff.RowChange:
		// Drawn below: a removed or an added line, as an inline row never holds both.
	}
	if row.New < 0 {
		return d.drawLine(d.rowRecords(row), row.Old+1, 0, lineShown{side: &d.old, index: row.Old, marker: "-", lineBg: d.bgs.removed, wordBg: d.bgs.removedWord})
	}
	return d.drawLine(d.rowRecords(row), 0, row.New+1, lineShown{side: &d.new, index: row.New, marker: "+", lineBg: d.bgs.added, wordBg: d.bgs.addedWord})
}

// rowRecords returns the records that state a row's lines, which are the lines' own identities: a
// context row's line, or a changed row's deletion first and then its addition, so that acting on the
// row acts on both.
func (d *inlineDiff) rowRecords(row filediff.Row) string {
	if row.Kind == filediff.RowContext {
		return d.record("c", row.New+1, 0)
	}
	records := ""
	if row.Old >= 0 {
		blk, _ := d.blockOf(filediff.SideOld, row.Old)
		records += d.record("d", deletionNewLine(blk, len(d.new.lines)), row.Old+1)
	}
	if row.New >= 0 {
		records += d.record("a", row.New+1, 0)
	}
	return records
}

// drawFold returns the row that stands for the lines a fold hides. Its record is a hunk
// header for the first line after the hidden lines, as a unified diff states the start of a
// hunk. A fold at the end of the file has no line after it, and states the last line.
func (d *inlineDiff) drawFold(row filediff.Row) string {
	hidden := row.Hidden.OldEnd - row.Hidden.OldStart
	line := min(row.Hidden.NewEnd+1, len(d.new.lines))
	return d.record("h", line, 0) + d.subdued(fmt.Sprintf(d.foldFormat, hidden))
}

// lineShown is the line a row draws, and how it is drawn: its marker, and the backgrounds
// of the whole line and of its changed words. An unchanged line has no backgrounds.
type lineShown struct {
	side   *fileSide
	index  int
	marker string
	lineBg string
	wordBg string
}

// drawLine returns the row for one line, after its record. oldNumber and newNumber are the
// 1-based line numbers on each side, or 0 where the side has no line on the row.
func (d *inlineDiff) drawLine(record string, oldNumber, newNumber int, shown lineShown) string {
	var b strings.Builder
	b.WriteString(record)
	paint(&b, shown.lineBg, d.subdued(d.numbers(oldNumber, newNumber))+" "+shown.marker+" ")

	text := showControlCharacters(shown.side.lines[shown.index].Text)
	mark := d.marksOf(shown.side, shown.index, text)
	for _, r := range expandTabs(splitRuns(d.tokensOf(shown.side, shown.index, text), emphasised(mark.spans, len(text))), d.tabWidth) {
		bg := shown.lineBg
		if r.emph {
			bg = shown.wordBg
		}
		paint(&b, bg, d.formatText(shown.side.style, r.token))
	}
	if mark.note != "" {
		paint(&b, shown.lineBg, " "+d.subdued(mark.note))
	}
	b.WriteString(clearToLineEnd + resetStyle)
	return b.String()
}

// numbers returns the two line-number columns, each right-aligned to its side's width and
// blank where the side has no line.
func (d *inlineDiff) numbers(oldNumber, newNumber int) string {
	oldText, newText := "", ""
	if oldNumber > 0 {
		oldText = strconv.Itoa(oldNumber)
	}
	if newNumber > 0 {
		newText = strconv.Itoa(newNumber)
	}
	return fmt.Sprintf("%*s %*s", d.oldWidth, oldText, d.newWidth, newText)
}

// subdued returns text in the subdued colour the fork uses for line numbers.
func (d *inlineDiff) subdued(text string) string {
	return d.formatText(d.subduedStyle, chroma.Token{Type: chroma.LineNumbers, Value: text})
}

// record returns the OSC 1717 record that states a row's line: the version, the type of
// line, its new-file line, its old-file line (only for a deletion) and the path.
func (d *inlineDiff) record(kind string, newLine int, oldLine int) string {
	oldField := ""
	if oldLine > 0 {
		oldField = strconv.Itoa(oldLine)
	}
	return fmt.Sprintf("\x1b]1717;1;%s;%d;%s;%s\x07", kind, newLine, oldField, d.path)
}

// fileSide is one version of the file.
type fileSide struct {
	lines  []filediff.Line
	syntax *fileSyntax
	style  *chroma.Style
}

// lineMarks is what the diff shows about one line beyond its text.
type lineMarks struct {
	// spans are the byte ranges of the words that changed within the line, or nil for the
	// whole line (see filediff.ChangedSpans).
	spans []filediff.Span
	// note is text shown at the end of the line's row, or "" for none.
	note string
}

// newFileSide prepares one version of the file. The lexer is the one for the file's path, or nil for none,
// and then the text has no colours at all.
func newFileSide(lexer *highlight.Lexer, lines []filediff.Line, appearance fileHighlightAppearance) fileSide {
	side := fileSide{lines: lines, syntax: newFileSyntax(lexer, lines), style: plainStyle}
	if lexer != nil {
		side.style = forkFileHighlightStyle(appearance.lightBackground)
	}
	return side
}

// tokensOf returns the syntax tokens of a line, which spell out the text it is shown as.
func (d *inlineDiff) tokensOf(side *fileSide, index int, shown string) []chroma.Token {
	return side.syntax.tokensOf(index, shown, d.alone)
}

// startSyntax has the sides tokenised as far as the rows show them, and returns the wait of lazyRows. Side
// by side, a row shows the line of each side; inline, a context row shows the new side's line alone.
func (d *inlineDiff) startSyntax(rows []reviewRow, split bool, stopped func() bool, arrived func()) func(upTo int, late <-chan struct{}) {
	shownUpTo := func(rows []reviewRow) (upTo [2]int) {
		for _, row := range rows {
			oldLine, newLine := linesDrawn(row.Row, split)
			upTo[0], upTo[1] = max(upTo[0], oldLine+1), max(upTo[1], newLine+1)
		}
		return upTo
	}
	upTo := shownUpTo(rows)
	// The sides are independent, so the two are tokenised at once.
	d.old.syntax.start(upTo[0], stopped, arrived)
	d.new.syntax.start(upTo[1], stopped, arrived)
	return func(n int, late <-chan struct{}) {
		upTo := shownUpTo(rows[:n])
		d.old.syntax.wait(upTo[0], late)
		d.new.syntax.wait(upTo[1], late)
	}
}

// linesDrawn returns the line of each side whose text the row draws, or -1.
func linesDrawn(row filediff.Row, split bool) (oldLine, newLine int) {
	if !split && row.Kind == filediff.RowContext {
		return -1, row.New
	}
	return row.Old, row.New
}

// hasSyntax reports whether the lines that the row draws have the tokens they will keep.
func (d *inlineDiff) hasSyntax(row filediff.Row, split bool) bool {
	oldLine, newLine := linesDrawn(row, split)
	return (oldLine < 0 || d.old.syntax.has(oldLine)) && (newLine < 0 || d.new.syntax.has(newLine))
}

// marksOf returns what the diff shows about a line, whose shown text is given. The changed words of a pair of
// lines are found, and a pair whose lines differ only in their line ending is noted, so that the change is
// not invisible.
func (d *inlineDiff) marksOf(side *fileSide, index int, shown string) lineMarks {
	s, other := filediff.SideOld, &d.new
	if side == &d.new {
		s, other = filediff.SideNew, &d.old
	}
	mark := lineMarks{note: d.noteOf(s, index)}
	paired := pairedLine(d.blocks, s, index)
	if paired < 0 {
		return mark
	}
	otherShown := showControlCharacters(other.lines[paired].Text)
	if s == filediff.SideOld {
		mark.spans, _ = filediff.ChangedSpans(shown, otherShown)
	} else {
		_, mark.spans = filediff.ChangedSpans(otherShown, shown)
	}
	return mark
}

// noteOf returns the note at the end of a line's row.
func (d *inlineDiff) noteOf(s filediff.Side, index int) string {
	return lineNote(d.blocks, d.old.lines, d.new.lines, s, index, d.notes)
}

// lineNote returns the note that a diff shows at the end of a line, or "".
func lineNote(blocks []filediff.Block, oldLines, newLines []filediff.Line, s filediff.Side, index int, notes diffNotes) string {
	lines, others := oldLines, newLines
	if s == filediff.SideNew {
		lines, others = newLines, oldLines
	}
	line := lines[index]
	note := ""
	if line.Ending == "" {
		note = notes.noFinalNewline
	}
	// Of a pair whose endings differ, only the line with a CRLF says so.
	if line.Ending != "\r\n" {
		return note
	}
	if other := pairedLine(blocks, s, index); other >= 0 && line.Text == others[other].Text && line.Ending != others[other].Ending {
		return notes.carriageReturn
	}
	return note
}

// showControlCharacters returns line with each control character, ESC included, in caret
// notation, so that it shows as text and not as a control sequence to the view. A tab is kept,
// since the view draws it.
func showControlCharacters(line string) string {
	if !hasControlCharacters(line) {
		return line
	}
	var b strings.Builder
	for _, r := range line {
		switch {
		case r == '\t' || !unicode.IsControl(r):
			b.WriteRune(r)
		case r == 0x7f:
			b.WriteString("^?")
		case r < 0x20:
			b.WriteString("^" + string(r+'@'))
		default:
			fmt.Fprintf(&b, "<U+%04X>", r)
		}
	}
	return b.String()
}

// run is a part of a line's text: a token's text, or a piece of it, and whether it lies
// in a changed word.
type run struct {
	token chroma.Token
	emph  bool
	// subdued is set for text drawn in the subdued colour, such as a note, whatever its token.
	subdued bool
	// selected is set for text the editor has selected. It is drawn on the selection's background,
	// over any tint. The read views never select text.
	selected bool
}

// splitRuns cuts a line's tokens where the emphasis changes, so that each run is wholly in or
// wholly out of the changed words. emph has one flag for each byte of the line, or is nil for none.
func splitRuns(tokens []chroma.Token, emph []bool) []run {
	runs := make([]run, 0, len(tokens))
	pos := 0
	for _, token := range tokens {
		if emph == nil {
			runs = append(runs, run{token: token})
			continue
		}
		for start := 0; start < len(token.Value); {
			end := start + 1
			for end < len(token.Value) && emph[pos+end] == emph[pos+start] {
				end++
			}
			runs = append(runs, run{token: chroma.Token{Type: token.Type, Value: token.Value[start:end]}, emph: emph[pos+start]})
			start = end
		}
		pos += len(token.Value)
	}
	return runs
}

// emphasised returns a flag for each byte of a line of n bytes, which is set in the spans, or nil when there are
// none.
func emphasised(spans []filediff.Span, n int) []bool {
	if len(spans) == 0 {
		return nil
	}
	flags := make([]bool, n)
	for _, span := range spans {
		for i := span.Start; i < span.End; i++ {
			flags[i] = true
		}
	}
	return flags
}

// formatToken returns token as terminal text in style, with the reset that ends its colour.
func formatToken(formatter chroma.Formatter, style *chroma.Style, token chroma.Token) string {
	var buf strings.Builder
	// The formatter writes text that it can't colour as it is, so the only error it can give
	// is a failure of the writer, which a builder never has. The text is kept if it does.
	if err := formatter.Format(&buf, style, chroma.Literator(token)); err != nil {
		return token.Value
	}
	return buf.String()
}

// paint writes formatted text with the background bg behind it. Each reset in the text ends
// the background as well as the colours, so bg is set again after it: a background then
// survives the colour changes that chroma makes between tokens.
func paint(b *strings.Builder, bg string, formatted string) {
	b.WriteString(bg)
	b.WriteString(strings.ReplaceAll(formatted, resetStyle, resetStyle+bg))
}

// diffBackgrounds are the escape sequences that set the backgrounds of a diff's rows.
type diffBackgrounds struct {
	removed, removedWord string
	added, addedWord     string
}

// diffEntries256 are the entries of the 256-colour palette that stand for the tints. The
// palette has no entries like delta's dark greens and reds, so these are the nearest ones:
// dark entries on a dark background, pale ones on a light background.
type diffEntries256 struct {
	removed, removedWord int
	added, addedWord     int
}

var (
	// Dark: 52 is #5f0000, 88 is #870000, 22 is #005f00, 28 is #008700.
	darkDiffEntries256 = diffEntries256{removed: 52, removedWord: 88, added: 22, addedWord: 28}
	// Pale: 224 is #ffd7d7, 217 is #ffafaf, 194 is #d7ffd7, 157 is #afffaf.
	lightDiffEntries256 = diffEntries256{removed: 224, removedWord: 217, added: 194, addedWord: 157}
)

// forkDiffBackgrounds returns the backgrounds of the diff for an appearance: the palette's
// tints in true colour, and the nearest 256-colour entries otherwise.
func forkDiffBackgrounds(appearance fileHighlightAppearance) diffBackgrounds {
	if appearance.trueColor {
		tints := config.ForkPaletteDiffTints(appearance.lightBackground)
		return diffBackgrounds{
			removed:     trueColourBackground(tints.RemovedLine),
			removedWord: trueColourBackground(tints.RemovedWord),
			added:       trueColourBackground(tints.AddedLine),
			addedWord:   trueColourBackground(tints.AddedWord),
		}
	}
	entries := darkDiffEntries256
	if appearance.lightBackground {
		entries = lightDiffEntries256
	}
	return diffBackgrounds{
		removed:     indexedBackground(entries.removed),
		removedWord: indexedBackground(entries.removedWord),
		added:       indexedBackground(entries.added),
		addedWord:   indexedBackground(entries.addedWord),
	}
}

// trueColourBackground returns the escape sequence that sets a background to the colour hex.
func trueColourBackground(hex string) string {
	c := chroma.MustParseColour(hex)
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", c.Red(), c.Green(), c.Blue())
}

// indexedBackground returns the escape sequence that sets a background to an entry of the
// 256-colour palette.
func indexedBackground(entry int) string {
	return fmt.Sprintf("\x1b[48;5;%dm", entry)
}
